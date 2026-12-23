// Helpers of the emulator job (#35): adb, a dependency-free Chrome DevTools Protocol client over Node's global
// WebSocket, and a step recorder that prints a machine-readable summary. No Playwright, no `ws`.
import { jsLiteral } from './jsLiteral.mjs';
import { execFileSync, spawn } from 'node:child_process';
import { writeFileSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { AppGone, RelaunchCounter, SHELL_RETRY, goneWatch, pickTarget, withRecovery } from './recover.mjs';
import { PAGE_STATE, diagnose, killReasons, relevantLogcat } from './diagnose.mjs';
import { parsePidof, pidofCommand, sleep, waitFor } from './waits.mjs';

export const PKG = process.env.E2E_PACKAGE || 'io.github.elaktrato.qinqin';
export const OUT = process.env.E2E_OUT || join(process.cwd(), 'e2e-out');
mkdirSync(OUT, { recursive: true });
const ADB = process.env.ADB || 'adb';

export { sleep, waitFor };

/** adb: runs `adb <args>`; returns trimmed stdout. A failing command throws unless `soft`. */
export function adb(args, { soft = false, timeout = 120_000 } = {}) {
	try {
		return execFileSync(ADB, args, {
			encoding: 'utf8',
			timeout,
			maxBuffer: 256 * 1024 * 1024,
			stdio: ['ignore', 'pipe', 'pipe']
		}).trim();
	} catch (err) {
		if (soft) return `ERROR: ${(err.stderr || err.message || '').toString().trim()}`;
		throw new Error(`adb ${args.join(' ')}: ${(err.stderr || err.message || '').toString().trim()}`, {
			cause: err
		});
	}
}

/**
 * dismissAnr: a busy software emulator shows "<app> isn't responding" even with hide_error_dialogs; it swallows adb
 * touches and sits in screenshots. When one is on screen, taps its "Wait" button (the app keeps running). Returns
 * true when one was dismissed.
 */
export function dismissAnr() {
	try {
		if (
			!/Application Not Responding|isn't responding/.test(
				adb(['shell', 'dumpsys', 'window', 'windows'], { soft: true, timeout: 20_000 })
			)
		)
			return false;
		adb(['shell', 'uiautomator', 'dump', '/sdcard/anr.xml'], { soft: true, timeout: 30_000 });
		const xml = adb(['shell', 'cat', '/sdcard/anr.xml'], { soft: true });
		const m = /text="Wait"[^>]*bounds="\[(\d+),(\d+)\]\[(\d+),(\d+)\]"/.exec(xml);
		if (!m) return false;
		adb(
			['shell', 'input', 'tap', String(Math.round((+m[1] + +m[3]) / 2)), String(Math.round((+m[2] + +m[4]) / 2))],
			{ soft: true }
		);
		return true;
	} catch {
		return false;
	}
}

export function screenshot(name) {
	dismissAnr();
	try {
		const png = execFileSync(ADB, ['exec-out', 'screencap', '-p'], {
			maxBuffer: 64 * 1024 * 1024,
			timeout: 30_000
		});
		writeFileSync(join(OUT, `${name}.png`), png);
	} catch {
		// A missing screenshot never fails a step.
	}
}

/** The pid of Google Play services' persistent process ("" or an adb error when it is not running). */
export const gmsPid = () =>
	adb(['shell', 'pidof', 'com.google.android.gms.persistent'], { soft: true }).split(/\s+/)[0];

/**
 * gmsSettled: waits until Google Play services (the google_apis image) stopped restarting: its persistent process
 * keeps one pid for `quietMs`. A restart of it kills apps bound to its fonts provider, ours included, so the driver
 * starts only after it has settled (or after `max` ms, whichever comes first).
 */
export async function gmsSettled({ quietMs = 20_000, max = 120_000 } = {}) {
	const pidOf = gmsPid;
	const t0 = Date.now();
	let pid = pidOf();
	let since = Date.now();
	let restarts = 0;
	while (Date.now() - t0 < max) {
		await sleep(2500);
		const now = pidOf();
		if (now !== pid) {
			pid = now;
			since = Date.now();
			restarts++;
		} else if (/^\d+$/.test(pid) && Date.now() - since >= quietMs) break;
	}
	return { settled: Date.now() - since >= quietMs, waitedMs: Date.now() - t0, restarts, pid };
}

/** pidofProbe: `{ ran, pid }` of a process on the device (waits.mjs parsePidof): tells "no process" from an adb error. */
export const pidofProbe = (name) => parsePidof(adb(['shell', pidofCommand(name)], { soft: true }));

export function appPid() {
	const out = adb(['shell', 'pidof', PKG], { soft: true });
	return /^\d+/.test(out) ? out.split(/\s+/)[0] : null;
}

/** Counts the activity relaunches that `startRelaunchWatch` sees (see recover.mjs). */
export const relaunches = new RelaunchCounter();
/** Counts the shell's retries of the server's first page (tag qinqin-shell) that `startRelaunchWatch` sees. */
export const shellRetries = new RelaunchCounter(SHELL_RETRY);
const liveCdps = new Set();

/**
 * startRelaunchWatch: follows the shell's own log tags (`Capacitor`, `qinqin-shell`) from now on and counts "App
 * destroyed" and the first-page retries. A DevTools connection made before a relaunch is to a destroyed WebView: its
 * pending calls fail at once instead of after 60 s.
 */
export function startRelaunchWatch() {
	const child = spawn(ADB, ['logcat', '-v', 'time', '-T', '1', 'Capacitor:D', 'qinqin-shell:I', '*:S'], {
		stdio: ['ignore', 'pipe', 'ignore']
	});
	child.stdout.setEncoding('utf8');
	child.stdout.on('data', (chunk) => {
		relaunches.feed(chunk);
		shellRetries.feed(chunk);
	});
	child.on('error', () => {
		// No logcat, no early abort: the step timeouts still end every wait.
	});
	relaunches.onRelaunch((n) => {
		console.log(`the shell's activity was destroyed (#${n})`);
		for (const c of [...liveCdps]) c.abortPending('DevTools socket closed (the activity was relaunched)');
	});
	return () => child.kill();
}

export class Cdp {
	constructor(ws) {
		this.ws = ws;
		this.next = 1;
		this.pending = new Map();
		this.listeners = new Map();
		this.prefix = '';
		/** The relaunch count when this page was attached: a relaunch after it means the page is gone (#352). */
		this.attachedAt = relaunches.count;
		/** The shell's first-page retries when this page was attached: a later one belongs to a relaunch after it (#771). */
		this.retriesAt = shellRetries.count;
		liveCdps.add(this);
		ws.addEventListener('message', (ev) => {
			const msg = JSON.parse(ev.data);
			if (msg.method) for (const fn of this.listeners.get(msg.method) || []) fn(msg.params);
			const p = msg.id !== undefined ? this.pending.get(msg.id) : undefined;
			if (!p) return;
			this.pending.delete(msg.id);
			if (msg.error) p.reject(new Error(`${p.method}: ${msg.error.message}`));
			else p.resolve(msg.result);
		});
		ws.addEventListener('close', () => {
			liveCdps.delete(this);
			this.abortPending('DevTools socket closed');
		});
	}

	/** abortPending: rejects every call that waits for an answer. */
	abortPending(message) {
		for (const p of this.pending.values()) p.reject(new Error(message));
		this.pending.clear();
	}

	send(method, params = {}, timeoutMs = 60_000) {
		const id = this.next++;
		return new Promise((resolve, reject) => {
			this.pending.set(id, { resolve, reject, method });
			this.ws.send(JSON.stringify({ id, method, params }));
			setTimeout(() => {
				if (this.pending.delete(id)) reject(new Error(`${method}: no answer in ${timeoutMs / 1000} s`));
			}, timeoutMs);
		});
	}

	/** on: calls fn(params) for every DevTools event `method` (Runtime.exceptionThrown, ...). */
	on(method, fn) {
		this.listeners.set(method, [...(this.listeners.get(method) || []), fn]);
	}

	/** eval: the value of a JS expression in the page (promises awaited, result by value). */
	async eval(expression) {
		const r = await this.send('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true });
		if (r.exceptionDetails)
			throw new Error(`page exception: ${r.exceptionDetails.exception?.description || r.exceptionDetails.text}`);
		return r.result.value;
	}

	close() {
		liveCdps.delete(this);
		try {
			this.ws.close();
		} catch {
			// Already closed.
		}
	}
}

/**
 * connectPage: attaches to the app's WebView page whose URL starts with `prefix` (adb forward + /json + WebSocket).
 * With `alive: true` the app's process must stay: once pidof finds none three times in a row (recover.mjs goneWatch)
 * it throws AppGone with the logcat lines that say how the process went, instead of waiting out `timeout` (#767).
 */
export async function connectPage(prefix, { timeout = 60_000, alive = false } = {}) {
	// One prefix, or several in order of preference (pickTarget): the first that has a page is attached.
	const prefixes = Array.isArray(prefix) ? prefix : [prefix];
	const gone = alive ? goneWatch() : () => false;
	const GONE = Symbol('gone');
	const found = await waitFor(
		`a WebView page at ${prefixes.join(' or ')}`,
		async () => {
			const probe = pidofProbe(PKG);
			if (gone(probe)) return GONE;
			const pid = probe.pid;
			if (!pid) return null;
			adb(['forward', 'tcp:9222', `localabstract:webview_devtools_remote_${pid}`]);
			const res = await fetch('http://127.0.0.1:9222/json');
			const target = pickTarget(await res.json(), prefixes);
			if (!target) return null;
			const pages = [target];
			const ws = new WebSocket(pages[0].webSocketDebuggerUrl);
			await new Promise((resolve, reject) => {
				ws.addEventListener('open', resolve, { once: true });
				ws.addEventListener('error', () => reject(new Error('DevTools socket error')), { once: true });
			});
			const cdp = new Cdp(ws);
			try {
				await cdp.send('Runtime.evaluate', { expression: '1+1', returnByValue: true }, 8_000);
			} catch (err) {
				console.log(
					`target ${pages[0].url} did not answer (${err.message}); targets: ${jsLiteral(pages.map((p) => p.url))}`
				);
				cdp.close();
				return null;
			}
			cdp.prefix = prefixes.find((p) => target.url.startsWith(p));
			return cdp;
		},
		{ timeout, interval: 1000 }
	);
	if (found === GONE) {
		const reasons = appKills();
		throw Object.assign(
			new AppGone(
				`the app's process is gone while waiting for a page at ${prefixes.join(' or ')}${reasons.length ? `: ${reasons.join(' | ')}` : ' (no reason in logcat)'}`
			),
			{ reasons }
		);
	}
	return found;
}

/** appKills: the logcat lines that tell how the app's process went away (diagnose.mjs killReasons). */
export const appKills = () => killReasons(adb(['logcat', '-d', '-v', 'time'], { soft: true, timeout: 60_000 }), PKG);

/**
 * pageState: what the page is doing (diagnose.mjs PAGE_STATE) plus the DevTools page targets on `origin`, and a
 * one-line reading. Never throws: a dead page gives `{ error }`.
 */
export async function pageState(cdp, origin) {
	let state;
	try {
		const r = await cdp.send(
			'Runtime.evaluate',
			{ expression: PAGE_STATE, awaitPromise: true, returnByValue: true },
			20_000
		);
		state = r.result?.value ?? { error: r.exceptionDetails?.text ?? 'no value' };
	} catch (err) {
		state = { error: String(err.message || err) };
	}
	try {
		const pages = (await (await fetch('http://127.0.0.1:9222/json')).json()).filter((t) => t.type === 'page');
		state.targets = pages.filter((t) => t.url.startsWith(origin)).map((t) => t.url);
		state.otherTargets = pages.filter((t) => !t.url.startsWith(origin)).map((t) => t.url);
	} catch (err) {
		state.targets = null;
		state.targetsError = String(err.message || err);
	}
	return { reading: state.error ? `no answer from the page (${state.error})` : diagnose(state), ...state };
}

/**
 * waitForPage: waitFor for a page change (a navigation, a line the page shows); when it times out, the error
 * carries the page state (#352), and `record(state)` keeps it for the summary.
 */
export async function waitForPage(cdp, origin, what, fn, opts, record = () => {}) {
	try {
		return await waitFor(what, fn, opts);
	} catch (err) {
		const state = await pageState(cdp, origin);
		record(state);
		throw new Error(`${err.message}; page: ${state.reading}; ${jsLiteral({ ...state, reading: undefined })}`, {
			cause: err
		});
	}
}

/** A step recorder: every step is timed; a failure is recorded and the next steps that depend on it are skipped by the caller. */
export class Recorder {
	constructor() {
		this.steps = [];
		this.numbers = {};
		this.failed = false;
		/** recover: set by the driver; attaches to the current page after an unplanned relaunch (recover.mjs). */
		this.recover = null;
		/** since: set by the driver; the relaunch count when the page in use was attached (recover.mjs, #352). */
		this.since = null;
	}

	async step(name, fn) {
		const t0 = Date.now();
		const entry = { name, ok: false, ms: 0 };
		this.steps.push(entry);
		console.log(`--- ${name}`);
		try {
			const {
				value: data,
				retried,
				reattached
			} = await withRecovery(fn, {
				counter: relaunches,
				recover: () => this.recover(),
				enabled: typeof this.recover === 'function',
				since: typeof this.since === 'function' ? this.since : undefined
			});
			entry.ok = true;
			if (retried) entry.retried = true;
			if (reattached) entry.reattached = true;
			if (data !== undefined) entry.data = data;
		} catch (err) {
			entry.error = String(err.message || err);
			this.failed = true;
			console.log(`FAILED ${name}: ${entry.error}`);
			screenshot(`failed-${this.steps.length}`);
		}
		entry.ms = Date.now() - t0;
		if (entry.data !== undefined) console.log(JSON.stringify(entry.data));
		return entry.ok;
	}

	/** Marks the start of a suite: suiteFailed() looks only at the steps since. */
	startSuite() {
		this.from = this.steps.length;
	}

	suiteFailed() {
		return this.steps.slice(this.from || 0).some((x) => !x.ok);
	}

	summary() {
		return { ok: !this.failed && this.steps.every((s) => s.ok), steps: this.steps, numbers: this.numbers };
	}

	write() {
		const text = JSON.stringify(this.summary());
		writeFileSync(join(OUT, 'summary.json'), JSON.stringify(this.summary(), null, 2));
		console.log(`SUMMARY ${text}`);
	}
}

/** Prints the log lines that matter when something fails (the whole log goes to e2e-out/logcat.txt). */
export function logcatTail(lines = 120) {
	const all = adb(['logcat', '-d', '-v', 'time'], { soft: true, timeout: 60_000 });
	const keep = relevantLogcat(all);
	console.log(`--- logcat (last ${lines} relevant lines of ${keep.length})\n${keep.slice(-lines).join('\n')}`);
	return all;
}
