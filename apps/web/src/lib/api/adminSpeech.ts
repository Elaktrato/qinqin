// Server admin → Packs → Available to install and Server admin → Natural voice (docs/contracts/speech/fetch.json): the packs
// this server can fetch from its pinned recipes (one fetch at a time, its progress kept in memory on the server) and
// the natural voice's switch, engine state and clip cache. Every route is an administrator's own session.
import { api } from './client';

/** A fetch's state (fetch.json progress.states). */
export type FetchState = 'idle' | 'fetching' | 'verifying' | 'installing' | 'done' | 'failed';

/** One pack of Available to install (fetch.json available.packKeys). */
export interface AvailablePack {
	id: string;
	type: string;
	language: string;
	name: string;
	version: string;
	/** The download size in bytes (files plus archives). */
	bytes: number;
	license: string;
	attribution: string;
	installed: boolean;
	/** Installed, but its files are gone (a restored backup): reinstall. */
	filesMissing: boolean;
	state: FetchState;
}

/** GET /api/admin/packs/available: enabled false is QINQIN_PACK_FETCH=off, and then nothing is listed. */
export interface AvailablePacks {
	enabled: boolean;
	packs: AvailablePack[];
}

/** A fetch's progress (fetch.json progress): bytes downloaded of the total; error is a code when failed. */
export interface FetchProgress {
	state: FetchState;
	done: number;
	total: number;
	error?: string;
}

/** The engine found at start (fetch.json speech): reason is a code (missing, failed, protocol) when not available. */
export interface SpeechEngineInfo {
	available: boolean;
	reason: string;
	protocol: number;
	ortVersion: string;
	jpreprocess: string;
	/** The espeak-ng version the engine loaded, "" when it cannot (then the Piper voices are not offered). */
	espeak: string;
}

/** One language that has a recipe: its pack installed, the engine usable for it, its process running or idle. */
export interface SpeechAdminLanguage {
	lang: string;
	installed: boolean;
	engine: boolean;
	process: 'running' | 'idle';
}

/** GET/PUT /api/admin/speech: Server admin → Natural voice. */
export interface SpeechAdmin {
	/** The switch "Offer the natural voice". */
	enabled: boolean;
	engine: SpeechEngineInfo;
	secret: 'ok' | 'missing' | 'invalid';
	languages: SpeechAdminLanguage[];
	cacheBytes: number;
}

const FETCH_STATES: readonly FetchState[] = ['idle', 'fetching', 'verifying', 'installing', 'done', 'failed'];

/** isFetchState: a state of fetch.json progress.states. */
export function isFetchState(v: unknown): v is FetchState {
	return typeof v === 'string' && (FETCH_STATES as readonly string[]).includes(v);
}

/** running: the fetch is under way (downloading, checking or installing). */
export function fetchRunning(state: FetchState): boolean {
	return state === 'fetching' || state === 'verifying' || state === 'installing';
}

/** listAvailable reads Available to install; an answer that is not one lists nothing (fetching off). */
export async function listAvailable(): Promise<AvailablePacks> {
	const out = await api<AvailablePacks, 'GET /api/admin/packs/available'>('/api/admin/packs/available');
	if (out === null || typeof out !== 'object' || Array.isArray(out) || !Array.isArray(out.packs))
		return { enabled: false, packs: [] };
	return { enabled: out.enabled === true, packs: out.enabled === true ? out.packs : [] };
}

/** startFetch starts fetching a pack; `license` is the recipe's licence exactly as shown (the administrator ticked the box). */
export function startFetch(id: string, license: string): Promise<FetchProgress> {
	return api<FetchProgress, 'POST /api/admin/packs/available/{id}'>(
		`/api/admin/packs/available/${encodeURIComponent(id)}`,
		{ method: 'POST', body: { license } }
	);
}

/** GET /api/admin/packs/available/{id}: the progress of one pack fetch. */
export function fetchProgress(id: string, signal?: AbortSignal): Promise<FetchProgress> {
	return api<FetchProgress, 'GET /api/admin/packs/available/{id}'>(
		`/api/admin/packs/available/${encodeURIComponent(id)}`,
		{ signal }
	);
}

/** cancelFetch stops a running fetch (the server removes what it downloaded); 204 also when none runs. */
export async function cancelFetch(id: string): Promise<void> {
	await api<void, 'DELETE /api/admin/packs/available/{id}'>(`/api/admin/packs/available/${encodeURIComponent(id)}`, {
		method: 'DELETE'
	});
}

function abortError(): DOMException {
	return new DOMException('Stopped waiting for the fetch.', 'AbortError');
}

/** waitForFetch polls a fetch's progress until it is no longer running (done, failed, or idle after a cancel). */
export async function waitForFetch(
	id: string,
	opts: {
		intervalMs?: number;
		signal?: AbortSignal;
		sleep?: (ms: number) => Promise<void>;
		/** Called with every progress read while the fetch runs. */
		onProgress?: (p: FetchProgress) => void;
	} = {}
): Promise<FetchProgress> {
	const interval = opts.intervalMs ?? 1000;
	const sleep = opts.sleep ?? ((ms: number) => new Promise<void>((r) => setTimeout(r, ms)));
	for (;;) {
		if (opts.signal?.aborted) throw abortError();
		const p = await fetchProgress(id, opts.signal);
		if (!isFetchState(p?.state) || !fetchRunning(p.state)) return p;
		opts.onProgress?.(p);
		await sleep(interval);
	}
}

/** GET /api/admin/speech: the server's speech settings and installed voices. */
export function getSpeechAdmin(): Promise<SpeechAdmin> {
	return api<SpeechAdmin, 'GET /api/admin/speech'>('/api/admin/speech');
}

/** putSpeechAdmin sets the switch "Offer the natural voice"; the answer is the whole Speech state. */
export function putSpeechAdmin(enabled: boolean): Promise<SpeechAdmin> {
	return api<SpeechAdmin, 'PUT /api/admin/speech'>('/api/admin/speech', { method: 'PUT', body: { enabled } });
}

/** clearSpeechCache empties the clip cache (every clip is made again when it is next played). */
export async function clearSpeechCache(): Promise<void> {
	await api<void, 'DELETE /api/admin/speech/cache'>('/api/admin/speech/cache', { method: 'DELETE' });
}
