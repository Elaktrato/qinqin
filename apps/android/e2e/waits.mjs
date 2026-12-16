// The driver's waits (#594): every pause waits for a condition with a deadline (record 0007: no fixed sleeps). No
// test is retried; only a device action may be tried again, and the comment at that action names why. Pure: no adb and no DevTools here, so waits.test.mjs runs them without an emulator; the conditions are
// passed in. lib.mjs re-exports waitFor and sleep for the suites.

/** sleep: the poll interval of the waits below. Not a wait on its own: a step that sleeps says why next to it. */
export const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

/** waitFor: polls `fn` until it answers something truthy, which it returns; a timeout names `what` and the last error. */
export async function waitFor(what, fn, { timeout = 30_000, interval = 500 } = {}) {
	const until = Date.now() + timeout;
	let last;
	for (;;) {
		try {
			const v = await fn();
			if (v) return v;
			last = undefined;
		} catch (err) {
			last = err;
		}
		if (Date.now() > until)
			throw new Error(`timeout (${timeout} ms) waiting for ${what}${last ? `: ${last.message}` : ''}`);
		await sleep(interval);
	}
}

/**
 * steady: polls `read` until it gave the same answer (`same`, default deep JSON equality) `times` times in a row,
 * and returns that answer: a box that stopped moving, a process id that stopped changing. A null or undefined
 * answer never counts.
 */
export async function steady(
	what,
	read,
	{ timeout = 10_000, interval = 200, times = 2, same = (a, b) => JSON.stringify(a) === JSON.stringify(b) } = {}
) {
	let last;
	let count = 0;
	return waitFor(
		what,
		async () => {
			const now = await read();
			if (now === null || now === undefined) {
				count = 0;
				return null;
			}
			count = count > 0 && same(last, now) ? count + 1 : 1;
			last = now;
			return count >= times ? { value: now } : null;
		},
		{ timeout, interval }
	).then((r) => r.value);
}

/**
 * withDeadline: `promise`'s value, or `onTimeout()`'s after `ms` when it has not settled by then. For waits that
 * have an event to wait on and only need a cap (a process's exit).
 */
export function withDeadline(promise, ms, onTimeout = () => undefined) {
	let timer;
	const cap = new Promise((resolve) => {
		timer = setTimeout(() => resolve(onTimeout()), ms);
	});
	return Promise.race([promise, cap]).finally(() => clearTimeout(timer));
}

/**
 * phases: waits for each `[what, fn, opts]` in turn; a phase that times out ends the wait (no later phase runs) and
 * is named in the answer, which is never a throw: `{ reached: [names...], missed: name | null, ms }`. For an
 * outside event that may or may not come (Google Play services restarting after airplane mode, then killing the app).
 */
export async function phases(list, { now = Date.now } = {}) {
	const t0 = now();
	const reached = [];
	for (const [what, fn, opts] of list) {
		try {
			await waitFor(what, fn, opts);
			reached.push(what);
		} catch {
			return { reached, missed: what, ms: now() - t0 };
		}
	}
	return { reached, missed: null, ms: now() - t0 };
}

/** The command that `parsePidof` reads: pidof, then its exit status, so "no such process" is told from an adb error. */
export const pidofCommand = (name) => `pidof ${name}; echo pidof-rc=$?`;

/**
 * parsePidof: the output of `pidofCommand` (or an `adb(..., { soft: true })` error) as `{ ran, pid }`. `ran` is true
 * only when pidof itself ran and answered (exit 0 with a pid, or exit 1: no such process); `pid` is the first
 * numeric pid, or null. An adb hiccup ("ERROR: ...", no exit status, anything else) is `{ ran: false, pid: null }`.
 */
export function parsePidof(out) {
	const rc = /(?:^|\n)pidof-rc=(\d+)\s*$/.exec(String(out ?? ''));
	if (!rc) return { ran: false, pid: null };
	const pid = /^(\d+)(?:\s|$)/.exec(String(out).trim())?.[1] ?? null;
	if (rc[1] === '0' && pid) return { ran: true, pid };
	if (rc[1] === '1' && String(out).trim() === rc[0].trim()) return { ran: true, pid: null };
	return { ran: false, pid: null };
}

/** restarted: a process answered with a numeric pid that is not `before` (a hiccup or no process is not a restart). */
export const restarted = (probe, before) => probe.ran && probe.pid !== null && probe.pid !== before;

/**
 * ended: pidof really ran, there is a pid from before to compare with, and the process is gone or has a new numeric
 * pid (a hiccup is neither; without a baseline nothing can be told from a pid, see gone).
 */
export const ended = (probe, before) =>
	probe.ran && before !== null && before !== undefined && (probe.pid === null || probe.pid !== before);

/** gone: pidof really ran and found no such process. */
export const gone = (probe) => probe.ran && probe.pid === null;

/**
 * baseline: the first answer of `probe` (a pidofProbe) in which pidof really ran, polled every `interval` ms for
 * `timeout` ms at most; null when every try was an adb hiccup. A hiccup is never a baseline: a null pid from one
 * would make any later answer look like a restart or an end.
 */
export async function baseline(probe, { timeout = 3000, interval = 250 } = {}) {
	return waitFor(
		'an answer of pidof',
		() => {
			const p = probe();
			return p.ran ? p : null;
		},
		{ timeout, interval }
	).catch(() => null);
}

/**
 * rideOutPhases: the phases (see phases) that ride out airplane mode, from the baselines taken before the toggle
 * (baseline: `{ ran, pid }` or null). Without a baseline for Google Play services its restart cannot be told, so
 * that phase is left out and named in `skipped`. The app's phase waits for `ended` when its baseline has a pid, and
 * for `gone` (no process) otherwise. Answers `{ list, skipped }`.
 */
export function rideOutPhases(
	{ gms, app },
	{ probeGms, probeApp, gmsWait = { timeout: 45_000, interval: 1000 }, appWait = { timeout: 40_000, interval: 1000 } }
) {
	const list = [];
	const skipped = [];
	const GMS = 'Google Play services to restart';
	if (gms) list.push([GMS, () => restarted(probeGms(), gms.pid), gmsWait]);
	else skipped.push(`${GMS} (no baseline: pidof never answered)`);
	const appPid = app?.pid ?? null;
	list.push([
		'the app to be killed',
		appPid === null ? () => gone(probeApp()) : () => ended(probeApp(), appPid),
		appWait
	]);
	return { list, skipped };
}

// ---- page expressions (evaluated through DevTools) ---------------------------------------------------------------

/** Two animation frames: what the page changed before this is laid out and painted. */
export const FRAMES = 'new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))';

/** Marks the document the driver sees now; NEW_DOCUMENT is true once another document replaced it. */
export const MARK_DOCUMENT = '(window.__e2eOldDocument = true)';
export const NEW_DOCUMENT = "!window.__e2eOldDocument && document.readyState !== 'loading'";

/**
 * The reviews in the outbox (lib/studycore/outboxStore.ts: IndexedDB `qinqin-outbox`, store `items`, committed with
 * strict durability when `put` resolves), or -1 when the database does not exist. Never creates it. Only the records
 * with an `event` field count (the v3 event items, here the reviews): the store also queues card writes (v4 `row`
 * items), which a review count must not include.
 */
export const OUTBOX_COUNT = `(async () => {
	const dbs = (await indexedDB.databases?.()) || [];
	if (!dbs.some((d) => d.name === 'qinqin-outbox')) return -1;
	return await new Promise((resolve, reject) => {
		const req = indexedDB.open('qinqin-outbox');
		req.onerror = () => reject(req.error);
		req.onsuccess = () => {
			const db = req.result;
			if (!db.objectStoreNames.contains('items')) { db.close(); resolve(-1); return; }
			const all = db.transaction('items', 'readonly').objectStore('items').getAll();
			all.onsuccess = () => {
				db.close();
				resolve(all.result.filter((v) => v !== null && typeof v === 'object' && 'event' in v).length);
			};
			all.onerror = () => { db.close(); reject(all.error); };
		};
	});
})()`;

/**
 * STORAGE_COMMIT_MS: how long Chromium holds a localStorage write in memory at least before it commits it to disk (its
 * commit delay is 5 s, and a rate limit of about one commit a minute per origin stretches it in a process that has
 * written a lot, as the pages crawl does). A force-stop before the commit loses the write. A write the driver makes is
 * waited for on disk (LOCAL_STORAGE_DIR, commitProbe); the window is the fallback when the probe sees nothing in two
 * minutes. The session itself is a cookie too (lib/api/client.ts moves a token to it), which only onPause writes to
 * disk: see resumedPackage.
 */
export const STORAGE_COMMIT_MS = 6_000;

/** commitWindowLeft: the ms left of the commit window of a localStorage write at `writtenAt` (none: 0). */
export const commitWindowLeft = (writtenAt, now, windowMs = STORAGE_COMMIT_MS) =>
	writtenAt == null ? 0 : Math.max(0, writtenAt + windowMs - now);

/** The WebView's localStorage (LevelDB) in the app's data directory, where `run-as` starts. */
export const LOCAL_STORAGE_DIR = 'app_webview/Default/Local Storage/leveldb';

/**
 * commitNeedle: the part of a written value that the disk probe looks for, or null when the value cannot be one
 * (too short, or characters a shell or Chromium's Latin-1 storage format would change). Chromium stores a value of
 * Latin-1 characters as its bytes, so an ASCII token appears verbatim in the LevelDB log once committed.
 */
export const commitNeedle = (value) => {
	const v = String(value ?? '');
	return /^[A-Za-z0-9_.-]{16,}$/.test(v) ? v.slice(-24) : null;
};

/** COMMIT_MARK: a file in the app's cache directory, touched just before the driver writes localStorage. */
export const COMMIT_MARK = 'cache/e2e-localstorage-mark';

/**
 * commitProbe: the `adb shell` command (debug build: run-as) that lists the LevelDB files holding `needle`, and the
 * LevelDB logs written after COMMIT_MARK. Chromium commits every pending change at once, so a log newer than the
 * mark means the write is on disk whatever its value; the needle also finds it once a compaction moved it out of the
 * log (the first extended run with the probe found the token once and missed it after a compaction).
 */
export const commitProbe = (pkg, needle) =>
	`run-as ${pkg} sh -c "${needle ? `grep -rlF ${needle} '${LOCAL_STORAGE_DIR}'; ` : ''}find '${LOCAL_STORAGE_DIR}' -name '*.log' -newer ${COMMIT_MARK}"`;

/** committed: whether an answer of commitProbe names a file (an adb error or no match is not a commit). */
export const committed = (out) => !String(out).startsWith('ERROR') && String(out).includes('leveldb');

/**
 * resumedPackage: the package of the resumed activity in `dumpsys activity activities`, or null. A force-stop of the
 * app in front loses what only its onPause writes: the session cookie (MainActivity.onPause flushes the WebView's
 * cookies). The app moves a token the driver wrote to that cookie at once (lib/api/client.ts, Auth.loadMe), so the
 * extended runs that cold-started within seconds of the perf learner's sign-in came back signed out. Before a
 * deliberate force-stop the driver sends the app home and waits until another package is resumed: the system resumes
 * the next activity only after the app reported its pause.
 */
export const resumedPackage = (dumpsys) =>
	String(dumpsys).match(/(?:topResumedActivity|mResumedActivity)[=:]\s*ActivityRecord\{\S+ \S+ ([^/\s}]+)\//)?.[1] ??
	null;
