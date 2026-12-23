// The card browser's entry bases (#305): readings, glosses and levels of every card's entry, asked in steps of
// BASES_STEP ids so the rows fill in as each step arrives. A newer load supersedes an older one (its answers are
// dropped); a failed step marks the load failed. The loader is passed in (loadEntryBases over the session's cache).
import { untrack } from 'svelte';
import type { EntryBaseRow } from '#lib/api/types.ts';
import { rowBaseOf, type RowBase } from './browseRows';

export const BASES_STEP = 2000;

export type BasesLoader = (ids: number[]) => Promise<Map<number, EntryBaseRow>>;

/** The card browser's entry bases (#305), filled in step by step; a newer load drops an older one's answers. */
export class BrowseBases {
	bases = $state.raw<Map<number, RowBase>>(new Map());
	failed = $state(false);
	#seq = 0;
	#loader: BasesLoader;

	constructor(loader: BasesLoader) {
		this.#loader = loader;
	}

	async load(ids: number[]): Promise<void> {
		const mine = ++this.#seq;
		this.failed = false;
		try {
			for (let i = 0; i < ids.length; i += BASES_STEP) {
				const got = await this.#loader(ids.slice(i, i + BASES_STEP));
				if (mine !== this.#seq) return;
				const next = new Map(untrack(() => this.bases));
				for (const [id, base] of got) next.set(id, rowBaseOf(base));
				this.bases = next;
			}
		} catch {
			if (mine === this.#seq) this.failed = true;
		}
	}

	/** How many of `ids` have no base yet. */
	missing(ids: readonly number[]): number {
		return ids.filter((id) => !this.bases.has(id)).length;
	}
}
