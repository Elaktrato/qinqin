// The caller's feature switches (GET /api/features, docs/contracts/features/),
// one per session (record 0009): one fetch feeds the shell nav, the feature
// pages, the widgets and Settings → Features. `list` is what applies in the
// current workspace: the account's switches with the workspace's overrides
// (the workspace-settings key `features`, ./workspaceSwitches.ts).

import type { Api } from '#lib/context/deps.ts';
import type { SavedCopies } from '#lib/pwa/savedCopies.ts';
import { effectiveSwitches } from './workspaceSwitches.ts';

/** One user's switch of one core feature; updatedAt is null while never set (on). */
export interface FeatureSwitch {
	id: string;
	enabled: boolean;
	updatedAt?: string | null;
}

export interface FeatureSwitchesValue {
	list: FeatureSwitch[];
	status: 'idle' | 'loading' | 'ready' | 'error';
}

export interface FeatureSwitchesDeps {
	api: Api;
	/** False once the session ended: a late answer then sets nothing. */
	alive(): boolean;
	/** The worker's saved copy (#485): the first load shows it until the answer arrives. */
	saved?: Pick<SavedCopies, 'read'> | null;
	/** The current workspace's settings: its `features` overrides apply over the account's switches. */
	workspaceSettings?: () => unknown;
}

function parse(raw: unknown): FeatureSwitch[] {
	if (!Array.isArray(raw)) return [];
	return raw.flatMap((r) => {
		if (typeof r !== 'object' || r === null) return [];
		const { id, enabled, updatedAt } = r as Record<string, unknown>;
		if (typeof id !== 'string' || typeof enabled !== 'boolean') return [];
		return [{ id, enabled, updatedAt: typeof updatedAt === 'string' ? updatedAt : null }];
	});
}

function sameSwitch(a: FeatureSwitch, b: FeatureSwitch): boolean {
	return a.id === b.id && a.enabled === b.enabled && a.updatedAt === b.updatedAt;
}

/** The session's feature switches: fetched once, with the current workspace's overrides applied in `list`. */
export class FeatureSwitches implements FeatureSwitchesValue {
	readonly #deps: FeatureSwitchesDeps;
	#value = $state.raw<FeatureSwitchesValue>({ list: [], status: 'idle' });
	// The last effective list `list` answered (not state: a cache of what it derived).
	#effective: FeatureSwitch[] | null = null;

	constructor(deps: FeatureSwitchesDeps) {
		this.#deps = deps;
	}

	/** The switches in effect in the current workspace: the account's, with the workspace's own overrides. */
	get list(): FeatureSwitch[] {
		const next = effectiveSwitches(this.#value.list, this.#deps.workspaceSettings?.());
		// The workspace list changes for any setting of any workspace: answer the same array while no switch
		// changed, so what derives from the switches (a study plan's load) does not run again for nothing.
		const last = this.#effective;
		if (last !== null && last.length === next.length && last.every((s, i) => sameSwitch(s, next[i]))) return last;
		this.#effective = next;
		return next;
	}

	/** The account's switches (the default of every workspace), as GET /api/features answers them. */
	get account(): FeatureSwitch[] {
		return this.#value.list;
	}

	get status(): FeatureSwitchesValue['status'] {
		return this.#value.status;
	}

	/** set replaces the switches (a test, or the answer of a load). */
	set(value: FeatureSwitchesValue): void {
		this.#value = value;
	}

	/**
	 * load fetches the caller's switches; never throws. The first load shows the saved copy, when there is one, while
	 * the answer is on its way (#485); a failed load keeps that copy instead of an error.
	 */
	async load(): Promise<void> {
		const first = this.#value.status === 'idle';
		this.#value = { list: [], status: 'loading' };
		let answered = false;
		const copy =
			first && this.#deps.saved ? this.#deps.saved.read<unknown>('/api/features') : Promise.resolve(undefined);
		void copy.then((saved) => {
			if (saved === undefined || answered || !this.#deps.alive() || this.#value.status !== 'loading') return;
			this.set({ list: parse(saved), status: 'ready' });
		});
		try {
			const list = parse(await this.#deps.api<unknown>('/api/features'));
			answered = true;
			// An answer for a session that has ended belongs to someone else (#173).
			if (!this.#deps.alive()) return;
			this.set({ list, status: 'ready' });
		} catch {
			answered = true;
			const saved = await copy;
			if (!this.#deps.alive()) return;
			this.#value = saved === undefined ? { list: [], status: 'error' } : { list: parse(saved), status: 'ready' };
		}
	}

	/** save stores one switch, then reloads the list (nav, widgets, pages); a failed write throws. */
	async save(id: string, enabled: boolean): Promise<void> {
		await this.#deps.api<void, 'PUT /api/features/{id}'>(`/api/features/${encodeURIComponent(id)}`, {
			method: 'PUT',
			body: { enabled }
		});
		await this.load();
	}
}
