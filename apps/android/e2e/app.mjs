// The app on the emulator (#35, #594): start, stop and cold-start it, attach to its page again after an unplanned
// relaunch, airplane mode, the title-bar check, and the waits that stand where fixed pauses used to.
import { jsLiteral } from './jsLiteral.mjs';
import { writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { OUT, PKG, adb, appKills, appPid, connectPage, pidofProbe, shellRetries } from './lib.mjs';
import { MARK_FAILED_LOAD, firstPage, pageRead } from './firstPage.mjs';
import { showsApp, statusBarBottom, windowChrome } from './chrome.mjs';
import { WHERE, errorPage } from './diagnose.mjs';
import {
	MARK_DOCUMENT,
	NEW_DOCUMENT,
	OUTBOX_COUNT,
	baseline,
	phases,
	rideOutPhases,
	COMMIT_MARK,
	LOCAL_STORAGE_DIR,
	resumedPackage,
	sleep,
	commitNeedle,
	commitProbe,
	commitWindowLeft,
	committed,
	steady,
	waitFor
} from './waits.mjs';

/** The shell's first-run screen (served from the APK at http://localhost; a bundled web app gets a name of its own). */
export const FIRST_RUN = 'http://localhost/first-run/index.html';

export const bodyText = (cdp) => cdp.eval('document.body ? document.body.innerText : ""');

/** launch: `am start -W` (returns once the activity is drawn); the start's own timings. */
export function launch() {
	const t0 = Date.now();
	const out = adb(['shell', 'am', 'start', '-W', '-n', `${PKG}/qinqin.shell.MainActivity`]);
	const m = (k) => Number((out.match(new RegExp(`${k}: (\\d+)`)) || [])[1] ?? NaN);
	return { t0, totalTimeMs: m('TotalTime'), waitTimeMs: m('WaitTime') };
}

export const forceStop = () => adb(['shell', 'am', 'force-stop', PKG]);

/** stopped: force-stops the app and waits until its process is gone (was a fixed 1.5 to 5 s pause). */
export async function stopped() {
	forceStop();
	await waitFor('the app process to end', () => !appPid(), { timeout: 15_000, interval: 200 });
}

export function airplane(on) {
	let out = adb(['shell', 'cmd', 'connectivity', 'airplane-mode', on ? 'enable' : 'disable'], { soft: true });
	if (out.startsWith('ERROR')) {
		adb(['shell', 'settings', 'put', 'global', 'airplane_mode_on', on ? '1' : '0'], { soft: true });
		out +=
			' | ' +
			adb(
				[
					'shell',
					'am',
					'broadcast',
					'-a',
					'android.intent.action.AIRPLANE_MODE',
					'--ez',
					'state',
					on ? 'true' : 'false'
				],
				{ soft: true }
			);
	}
	return out;
}

/** radiosOn: airplane mode off and the radios that the fallback of the offline step may have turned off back on. */
export function radiosOn() {
	airplane(false);
	adb(['shell', 'svc', 'wifi', 'enable'], { soft: true });
	adb(['shell', 'svc', 'data', 'enable'], { soft: true });
}

/**
 * airplaneOn: turns airplane mode on and answers { command, rideOut }. On the google_apis image Google Play services
 * restarts after the toggle, and the system kills every process bound to its fonts provider, the app too, about 20 s
 * later (the run of 2026-11-25). rideOut() waits for that restart (45 s at most: none may come) and then for the
 * app's process to end (40 s at most), where a fixed 45 s pause used to be; it compares with the pids from before
 * the toggle, so what happened before it is called counts. Call it once the checks that need the page are done.
 * The pids from before come only from answers of pidof (waits.mjs baseline): with none for Google Play services its
 * phase is skipped, with none for the app only "no process" counts (waits.mjs rideOutPhases); both go in the answer.
 */
export async function airplaneOn() {
	const GMS = 'com.google.android.gms.persistent';
	const probeGms = () => pidofProbe(GMS);
	const probeApp = () => pidofProbe(PKG);
	const gms = await baseline(probeGms);
	const app = await baseline(probeApp);
	const command = airplane(true);
	// Only an answer of pidof counts (waits.mjs restarted, ended, gone): an adb hiccup is neither a restart nor a death.
	const { list, skipped } = rideOutPhases({ gms, app }, { probeGms, probeApp });
	const rideOut = async () => ({
		...(await phases(list)),
		skipped,
		baseline: { gms: gms?.pid ?? null, app: app?.pid ?? null }
	});
	return { command, rideOut };
}

/**
 * rendered: waits until the attached page has text, then fails at once if that page is Chromium's error page
 * (chrome-error://, diagnose.mjs errorPage): its "Webpage not available" text is not the app, and a load the worker
 * did not answer is one clear failure here instead of confusing failures in the steps after it.
 */
export async function rendered(cdp, what, minText, timeout) {
	await waitFor(what, async () => (await bodyText(cdp)).trim().length > minText, { timeout });
	const error = errorPage(await cdp.eval(WHERE));
	if (error) throw new Error(error);
}

/**
 * newDocument: runs `action` (a reload, a location.assign) and waits until another document replaced the one shown
 * before it. A check right after a navigation must not read the old page.
 */
export async function newDocument(cdp, action, what = 'the new page', { timeout = 30_000 } = {}) {
	await cdp.eval(MARK_DOCUMENT);
	await action();
	await waitFor(what, () => cdp.eval(NEW_DOCUMENT), { timeout, interval: 200 });
}

/** The reviews in the outbox on the device (-1: no outbox database yet). */
export const outboxCount = (cdp) => cdp.eval(OUTBOX_COUNT);

/**
 * RESEND_WINDOW_MS: how long after a cold start the driver watches for a review sent a second time. The app flushes
 * its outbox on open, but when the outbox is already empty that flush sends nothing and leaves no trace the driver
 * can wait for (the server keeps no request log or counter it could read), and a resend would come from a record
 * that reappeared on open (the v2 localStorage migration, a store that kept a sent record). A negative has no end
 * signal: this is its observation window (the old fixed 10 s pause), like the IME windows of suites/ime.mjs.
 */
export const RESEND_WINDOW_MS = 10_000;

/**
 * resendWindow: after a cold start, the observation window for a second send, then waits until the outbox is empty
 * (sent, or nothing to send), so that any review the open-time flush sent is on the server when the caller counts.
 */
export async function resendWindow(cdp) {
	await sleep(RESEND_WINDOW_MS); // observation window: a second send that must not come
	await waitFor('an empty outbox', async () => (await outboxCount(cdp)) <= 0, { timeout: 30_000, interval: 500 });
}

/**
 * writeLocalStorage: runs `write` (an eval that sets localStorage in the page) and records it for storageCommitted:
 * it touches COMMIT_MARK first, so that a LevelDB log newer than the mark shows a commit after the write. `value` is
 * what was written when the probe can also look for it (a token: waits.mjs commitNeedle).
 */
export async function writeLocalStorage(ctx, write, value) {
	adb(['shell', `run-as ${PKG} touch ${COMMIT_MARK}`], { soft: true });
	const out = await write();
	// A write without a needle keeps the needle of an earlier one: the token may not be on disk yet either.
	ctx.localStorageWrite = { at: Date.now(), needle: commitNeedle(value) ?? ctx.localStorageWrite?.needle ?? null };
	return out;
}

/**
 * storageCommitted: before a planned force-stop, waits until the last localStorage write of the driver is on disk
 * (waits.mjs STORAGE_COMMIT_MS says why). A probe that finds nothing in two minutes (the file layout of another
 * WebView) falls back to the window; every wait is recorded under numbers.localStorageCommit, and a cold start never
 * fails here.
 */
export async function storageCommitted(ctx) {
	const w = ctx.localStorageWrite;
	if (!w) return null;
	ctx.localStorageWrite = null;
	const started = Date.now();
	{
		try {
			await waitFor(
				'the localStorage write on disk',
				() => committed(adb(['shell', commitProbe(PKG, w.needle)], { soft: true })),
				{
					timeout: 120_000,
					interval: 1_000
				}
			);
			(ctx.num.localStorageCommit ||= []).push({
				onDisk: true,
				waitedMs: Date.now() - started,
				sinceWriteMs: Date.now() - w.at
			});
		} catch (err) {
			const dir = adb(['shell', `run-as ${PKG} ls -la '${LOCAL_STORAGE_DIR}'`], { soft: true });
			(ctx.num.localStorageCommit ||= []).push({ onDisk: false, error: err.message, dir: dir.slice(0, 2000) });
		}
	}
	// A probe that found nothing (another WebView's layout): the rest of the write's window.
	const left = commitWindowLeft(w.at, Date.now());
	if (left > 0) await sleep(left); // commit window: Chromium gives the page no signal when it has written to disk
	return { waitedMs: Date.now() - started };
}

/**
 * leftFront: sends the app home and waits until another package is resumed, so that its onPause has written the
 * session cookie to disk (waits.mjs resumedPackage). An app not in front (or not running) needs nothing.
 */
export async function leftFront() {
	const resumed = () =>
		resumedPackage(adb(['shell', 'dumpsys', 'activity', 'activities'], { soft: true, timeout: 30_000 }));
	if (resumed() !== PKG) return false;
	adb(['shell', 'input', 'keyevent', 'KEYCODE_HOME'], { soft: true });
	await waitFor('the app to leave the front (its onPause)', () => resumed() !== PKG, {
		timeout: 20_000,
		interval: 300
	});
	return true;
}

/**
 * shellSettled: like rendered(), for the first page of a launch of the shell (firstPage.mjs): a first load that ended on
 * Chromium's error page is judged on the page the shell's retry brings, which the shell logs (`retriesAtLaunch`: the
 * count of those lines before the launch). Answers firstPage's verdict; a retry is printed and recorded by the caller.
 */
export function shellSettled(cdp, what, minText, timeout, retriesAtLaunch) {
	return firstPage(
		{
			read: () => cdp.eval(pageRead(WHERE)),
			retried: () => shellRetries.count > retriesAtLaunch,
			mark: () => cdp.eval(MARK_FAILED_LOAD)
		},
		{ what, minText, timeout }
	);
}

/**
 * Relaunches the app (cold) and returns { cdp, totalTimeMs, renderMs }: renderMs = until the server's page has text.
 * A first page the shell retried (firstPage.mjs) is recorded as `shellRetry` (the net error of the failed load) in the
 * cold start's numbers.
 */
export async function coldStart(ctx, label) {
	await storageCommitted(ctx);
	await leftFront();
	await stopped();
	const retriesAtLaunch = shellRetries.count;
	const l = launch();
	const cdp = await connectPage(ctx.ORIGIN + '/', { timeout: 90_000 });
	const first = await shellSettled(cdp, 'the app to render', 40, 60_000, retriesAtLaunch);
	const renderMs = Date.now() - l.t0;
	ctx.num[`coldStart_${label}`] = {
		amStartTotalMs: l.totalTimeMs,
		amStartWaitMs: l.waitTimeMs,
		toRenderedPageMs: renderMs,
		...(first.retried ? { shellRetry: first.error ?? 'unknown' } : {})
	};
	if (first.retried)
		console.log(
			`cold start ${label}: the first load did not reach the service worker (${first.error ?? 'no net error named'}); the shell's retry was served`
		);
	return { cdp, ...l, renderMs };
}

/** After an unplanned relaunch of the shell's activity: attach to the page that is on screen now (recover.mjs). */
export async function reattach(ctx) {
	const was = ctx.cdp?.prefix || ctx.ORIGIN + '/';
	// The relaunch came before this call: a retry of its first page counts from when the old page was attached.
	const retriesAtLaunch = ctx.cdp?.retriesAt ?? shellRetries.count;
	ctx.cdp?.close();
	// Let the relaunch finish before deciding: the app's process (or its absence) holds for three readings in a row.
	const pid = await steady('the app process to settle', () => appPid() ?? 'none', {
		times: 3,
		interval: 500,
		timeout: 15_000
	}).catch(() => appPid() ?? 'none');
	// A Google Play services restart can kill the app outright instead of relaunching its activity (logcat of the
	// failed run at f7cb99b1: "Killing <pid>:io.github.elaktrato.qinqin: depends on provider ...FontsProvider in dying
	// proc", then "app died, no saved state"): no page ever comes back by itself, so the driver starts the app again.
	if (pid === 'none') {
		const reasons = appKills();
		console.log(
			`the app is not running (killed, not relaunched${reasons.length ? `: ${reasons.join(' | ')}` : ''}); starting it again`
		);
		ctx.num.appStartsAfterKill = (ctx.num.appStartsAfterKill || 0) + 1;
		(ctx.num.appKills ||= []).push(...reasons);
		launch();
	}
	// The relaunch may have changed the page (the first-run screen instead of the server, or the other way round):
	// whichever of the two appears first is attached, the page in use preferred.
	ctx.cdp = await connectPage([was, ...[ctx.ORIGIN + '/', FIRST_RUN].filter((p) => p !== was)], { timeout: 60_000 });
	const first = await shellSettled(ctx.cdp, 'the page to render', 20, 45_000, retriesAtLaunch);
	if (first.retried) (ctx.num.reattachShellRetries ||= []).push(first.error ?? 'unknown');
	ctx.num.recoveries = (ctx.num.recoveries || 0) + 1;
}

/**
 * noTitleBar: the window's view hierarchy (uiautomator) has no title or action bar, and the WebView starts at or
 * above the status bar's bottom (`dumpsys window`): at 0 edge to edge, right under the bar when Capacitor pads for
 * an older WebView (chrome.mjs). The WebView version goes into the result, for the record. Only a dump that shows
 * the app counts: when the app died meanwhile (the emulator's Google Play services restart kills it), `relaunch`
 * brings its screen back and the dump is taken again.
 */
export async function noTitleBar(ctx, where, relaunch) {
	let relaunched = 0;
	// A busy emulator answers "could not get idle state" now and then: try the dump again.
	const xml = await waitFor(
		'a uiautomator dump that shows the app',
		async () => {
			if (!appPid()) {
				if (relaunched >= 2)
					throw new Error(`the app died ${relaunched + 1} times during the title bar check (${where})`);
				relaunched++;
				console.log(`the app died before the title bar check (${where}); relaunching it`);
				await relaunch();
				return false;
			}
			const out = adb(['shell', 'uiautomator', 'dump', '/sdcard/chrome.xml'], { soft: true, timeout: 60_000 });
			if (!/dumped to/i.test(out)) return false;
			const x = adb(['shell', 'cat', '/sdcard/chrome.xml'], { soft: true });
			return x.includes('<hierarchy') && showsApp(x, PKG) ? x : false;
		},
		{ timeout: 240_000, interval: 3000 }
	);
	if (relaunched) ctx.num[`titleBarRelaunches_${where}`] = relaunched;
	writeFileSync(join(OUT, `chrome-${where}.xml`), xml);
	const windows = adb(['shell', 'dumpsys', 'window'], { soft: true, timeout: 60_000 });
	writeFileSync(join(OUT, `chrome-${where}-dumpsys-window.txt`), windows);
	const webview =
		/Current WebView package \(name, version\): \(([^)]*)\)/.exec(
			adb(['shell', 'dumpsys', 'webviewupdate'], { soft: true })
		)?.[1] ?? 'unknown';
	const r = { ...windowChrome(xml, PKG, statusBarBottom(windows, xml)), webview };
	if (!r.ok) throw new Error(`title bar check (${where}): ${jsLiteral(r)}`);
	return r;
}

/** E2E_DIAG=1: logs every change of the device configuration (`am get-config`) with the time: which bit relaunches the activity. */
export function startConfigWatch() {
	const lines = [];
	let last = '';
	const t0 = Date.now();
	const timer = setInterval(() => {
		const now =
			adb(['shell', 'am', 'get-config'], { soft: true, timeout: 10_000 })
				.split('\n')
				.find((l) => /^config:/.test(l)) || '';
		if (now && now !== last) {
			lines.push(`${((Date.now() - t0) / 1000).toFixed(1)}s ${now}`);
			if (last) console.log(`device configuration changed: ${last} -> ${now}`);
			last = now;
			writeFileSync(join(OUT, 'config-watch.log'), lines.join('\n') + '\n');
		}
	}, 1000);
	return () => clearInterval(timer);
}
