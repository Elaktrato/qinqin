// The one request of the add-on's update notice (#754): GitHub's newest release, from the background, at most once a
// day, only while "Check for add-on updates" is on, the browser is online and the build does not update itself
// (Firefox). Nothing is sent but the request: no credentials, cookie, referrer, version or id. The answer is read up
// to MAX_ANSWER_BYTES and parsed as untrusted input (update.ts). Every request sent counts for the day, answered or
// not (ruling 8 of docs/superpowers/plans/2026-12-20-754-addon-updates.md).

import {
	MAX_ANSWER_BYTES,
	RELEASES_LATEST,
	checkDue,
	parseLatestRelease,
	readUpdateCheck,
	readUpdateStatus,
	updatesItself,
	type UpdateStatus
} from './update';
import type { StorageArea } from './workerProtocol';

/** The switch (written by the options page). */
export const UPDATE_CHECK = 'updateCheck';
/** The background's last request: `{checkedAt, latest}` (written by the background only). */
export const UPDATE_STATUS = 'updateStatus';
/** Later: the version it was pressed for (written by the toolbar panel and the options page). */
export const UPDATE_DISMISSED = 'updateDismissed';
/** The request gives up after this long. */
const TIMEOUT_MS = 30_000;

export interface UpdateCheckDeps {
	/** storage.local. */
	store: StorageArea;
	fetchFn: typeof fetch;
	now(): number;
	/** `navigator.onLine`: false only when the browser knows it is offline. */
	online(): boolean;
	/** `runtime.getManifest()`. */
	manifest(): unknown;
}

/** What a run did: nothing (and why), or a request that was answered (`checked`) or not (`failed`). */
export type CheckOutcome = 'off' | 'offline' | 'selfUpdating' | 'notDue' | 'checked' | 'failed';

/** readBounded: the body as text, or null when it is (or says it is) longer than `max` bytes. */
export async function readBounded(response: Response, max: number): Promise<string | null> {
	const declared = Number(response.headers.get('content-length') ?? '');
	if (Number.isFinite(declared) && declared > max) {
		await response.body?.cancel().catch(() => undefined);
		return null;
	}
	if (response.body === null) return '';
	const reader = response.body.getReader();
	const chunks: Uint8Array[] = [];
	let size = 0;
	for (;;) {
		const { done, value } = await reader.read();
		if (done) break;
		size += value.byteLength;
		if (size > max) {
			await reader.cancel().catch(() => undefined);
			return null;
		}
		chunks.push(value);
	}
	const all = new Uint8Array(size);
	let at = 0;
	for (const c of chunks) {
		all.set(c, at);
		at += c.byteLength;
	}
	return new TextDecoder().decode(all);
}

/** UpdateChecker: the background's daily check for a newer add-on release; one check runs at a time. */
export class UpdateChecker {
	readonly #deps: UpdateCheckDeps;
	#running: Promise<CheckOutcome> | null = null;

	constructor(deps: UpdateCheckDeps) {
		this.#deps = deps;
	}

	/** run checks when a check is due; a run while one is under way waits for that one. */
	run(): Promise<CheckOutcome> {
		this.#running ??= this.#run().finally(() => (this.#running = null));
		return this.#running;
	}

	async #run(): Promise<CheckOutcome> {
		const { store, now, online, manifest } = this.#deps;
		if (updatesItself(manifest())) return 'selfUpdating';
		const stored = await store.get(null);
		if (!readUpdateCheck(stored[UPDATE_CHECK])) return 'off';
		if (!online()) return 'offline';
		const status = readUpdateStatus(stored[UPDATE_STATUS]);
		const at = now();
		if (!checkDue(status, at)) return 'notDue';
		// The request counts before it is sent: a crash or a closed browser mid-request still waits a day.
		await store.set({ [UPDATE_STATUS]: { ...status, checkedAt: at } satisfies UpdateStatus });
		const latest = await this.#ask();
		// No answer: the time stored above is the whole of it, so nothing is written again. A second write would be a
		// read and then a write, and a status stored between the two would be lost (#785).
		if (latest === null) return 'failed';
		// A status written while the request was under way (another start's check) is newer: it stays.
		const current = readUpdateStatus((await store.get(UPDATE_STATUS))[UPDATE_STATUS]);
		if (current.checkedAt === at) await store.set({ [UPDATE_STATUS]: { checkedAt: at, latest } });
		return 'checked';
	}

	/** The newest release's version, or null when there is no usable answer. */
	async #ask(): Promise<string | null> {
		try {
			const response = await this.#deps.fetchFn(RELEASES_LATEST, {
				method: 'GET',
				headers: { accept: 'application/vnd.github+json' },
				credentials: 'omit',
				referrerPolicy: 'no-referrer',
				cache: 'no-store',
				redirect: 'error',
				signal: AbortSignal.timeout(TIMEOUT_MS)
			});
			if (!response.ok) {
				await response.body?.cancel().catch(() => undefined);
				return null;
			}
			const text = await readBounded(response, MAX_ANSWER_BYTES);
			return text === null ? null : (parseLatestRelease(text)?.version ?? null);
		} catch {
			return null;
		}
	}
}
