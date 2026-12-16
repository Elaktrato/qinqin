// The driver's waits (#594): every pause waits for a condition with a deadline (record 0007: no fixed sleeps, no
// retries). Pure: no adb and no DevTools here, so waits.test.mjs runs them without an emulator; the conditions are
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

// ---- page expressions (evaluated through DevTools) ---------------------------------------------------------------

/** Two animation frames: what the page changed before this is laid out and painted. */
export const FRAMES = 'new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))';

/** Marks the document the driver sees now; NEW_DOCUMENT is true once another document replaced it. */
export const MARK_DOCUMENT = '(window.__e2eOldDocument = true)';
export const NEW_DOCUMENT = "!window.__e2eOldDocument && document.readyState !== 'loading'";

/**
 * The review outbox's records (lib/studycore/outboxStore.ts: IndexedDB `qinqin-outbox`, store `items`, committed with
 * strict durability when `put` resolves), or -1 when the database does not exist. Never creates it.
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
			const c = db.transaction('items', 'readonly').objectStore('items').count();
			c.onsuccess = () => { db.close(); resolve(c.result); };
			c.onerror = () => { db.close(); reject(c.error); };
		};
	});
})()`;
