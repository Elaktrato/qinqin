// The async-resource helper (#403): one value a screen loads and the state it is in, so every screen shows the same
// States pattern (v0.11.0 design §5; LoadState.svelte draws it with StateNote and Skeleton) instead of its own
// `loading`/`error` pair.
//
// API:
//   const r = resource((signal) => api.list(signal), { key?, gate?, empty?, notFound?, noWorkspace? })
//     — in a component's script: loads at once, loads again when what `key()` or `gate()` reads changes (aborting
//       the load before), and aborts when the component goes.
//   new Resource(loader, options) — the same without the component wiring (tests, a store); call `load()`.
//
//   r.phase        'loading' | 'ready' | 'empty' | 'error' | 'off' | 'no-workspace' | 'not-found'
//   r.value        the last loaded value (also while refreshing, and after `set`)
//   r.error        what the failed load threw ('error', 'not-found', 'no-workspace')
//   r.refreshing   a reload runs while the value is shown
//   r.refreshError a reload failed; the value stays (LoadState says "Could not refresh")
//   r.load()       a full load: shows loading, aborts the load before; a late answer of an old load is dropped
//   r.reload()     a refresh that keeps the shown value (a full load when there is none)
//   r.retry        a full load, as a bound function for a "Try again" action
//   r.set(v), r.update(fn)  the screen's own edits after an action (removing a row); empty follows the value
//   r.abort()      drop the load in flight
//
// Options:
//   key()          the reactive inputs of the loader (a route id); reading them here reloads on change
//   gate()         'off' | 'no-workspace' | null — decided before any request (a switched-off feature, no workspace)
//   empty(value)   when the loaded value is the empty state (default: an empty array)
//   notFound(err)  when a failure is "not found" (default: a 404 that is not the workspace-gone code)
//   noWorkspace(err) when a failure means there is no workspace (default: the 404 `workspace_not_found`)
//
// The library knows no API code (record 0004): errors are read by their `status` and `code`, as lib/api's ApiError
// carries them. The screen words an error with LoadState's `errorText` (lib/api's `loadErrorText`).
import { untrack } from 'svelte';

export type LoadPhase = 'loading' | 'ready' | 'empty' | 'error' | 'off' | 'no-workspace' | 'not-found';
export type LoadGate = 'off' | 'no-workspace' | null | undefined | false;

export interface ResourceOptions<T> {
	gate?: () => LoadGate;
	empty?: (value: T) => boolean;
	notFound?: (error: unknown) => boolean;
	noWorkspace?: (error: unknown) => boolean;
}

/** The workspace-gone answer (lib/api/client WORKSPACE_GONE_CODE; docs/contracts/auth/errors.json). */
const WORKSPACE_GONE = 'workspace_not_found';

const statusOf = (e: unknown): number | undefined =>
	typeof e === 'object' && e !== null && typeof (e as { status?: unknown }).status === 'number'
		? (e as { status: number }).status
		: undefined;
const codeOf = (e: unknown): string | undefined =>
	typeof e === 'object' && e !== null && typeof (e as { code?: unknown }).code === 'string'
		? (e as { code: string }).code
		: undefined;

const defaultNoWorkspace = (e: unknown): boolean => statusOf(e) === 404 && codeOf(e) === WORKSPACE_GONE;
const defaultNotFound = (e: unknown): boolean => statusOf(e) === 404 && codeOf(e) !== WORKSPACE_GONE;
const defaultEmpty = (v: unknown): boolean => Array.isArray(v) && v.length === 0;

/** One value a screen loads and its phase (loading, ready, error), with refreshes that keep the value (#403). */
export class Resource<T> {
	phase = $state<LoadPhase>('loading');
	value = $state.raw<T | undefined>(undefined);
	error = $state.raw<unknown>(undefined);
	refreshing = $state(false);
	refreshError = $state.raw<unknown>(undefined);

	#loader: (signal: AbortSignal) => Promise<T>;
	#options: ResourceOptions<T>;
	#controller: AbortController | null = null;

	constructor(loader: (signal: AbortSignal) => Promise<T>, options: ResourceOptions<T> = {}) {
		this.#loader = loader;
		this.#options = options;
	}

	#settle(value: T): void {
		this.value = value;
		this.phase = (this.#options.empty ?? defaultEmpty)(value) ? 'empty' : 'ready';
	}

	async #run(keep: boolean): Promise<void> {
		this.abort();
		const gate = this.#options.gate?.();
		if (gate) {
			this.phase = gate;
			this.refreshing = false;
			return;
		}
		const controller = new AbortController();
		this.#controller = controller;
		if (keep) {
			this.refreshing = true;
		} else {
			this.phase = 'loading';
			this.error = undefined;
		}
		try {
			const value = await this.#loader(controller.signal);
			if (controller.signal.aborted) return;
			this.error = undefined;
			this.refreshError = undefined;
			this.#settle(value);
		} catch (err) {
			if (controller.signal.aborted) return;
			if (keep) {
				this.refreshError = err;
			} else {
				this.error = err;
				this.phase = (this.#options.noWorkspace ?? defaultNoWorkspace)(err)
					? 'no-workspace'
					: (this.#options.notFound ?? defaultNotFound)(err)
						? 'not-found'
						: 'error';
			}
		} finally {
			if (this.#controller === controller) {
				this.#controller = null;
				this.refreshing = false;
			}
		}
	}

	load = (): Promise<void> => this.#run(false);

	reload = (): Promise<void> => this.#run(this.phase === 'ready' || this.phase === 'empty');

	retry = (): Promise<void> => this.#run(false);

	set = (value: T): void => {
		this.abort();
		this.refreshError = undefined;
		this.#settle(value);
	};

	update = (fn: (value: T) => T): void => {
		if (this.value === undefined) return;
		this.set(fn(this.value));
	};

	abort = (): void => {
		this.#controller?.abort();
		this.#controller = null;
		this.refreshing = false;
	};
}

/**
 * resource: a Resource wired to the component that creates it — loaded at once, loaded again when `key()` or
 * `gate()` read something new, aborted when the component goes. Call it in a component's script.
 */
export function resource<T>(
	loader: (signal: AbortSignal) => Promise<T>,
	options: ResourceOptions<T> & { key?: () => unknown } = {}
): Resource<T> {
	const r = new Resource(loader, options);
	$effect(() => {
		options.key?.();
		options.gate?.();
		untrack(() => void r.load());
		return () => r.abort();
	});
	return r;
}
