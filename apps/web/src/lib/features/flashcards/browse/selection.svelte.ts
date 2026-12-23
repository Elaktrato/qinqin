// The card browser's selection (#305): select mode, the chosen card ids and the anchor of a range (shift-click).
import type { BrowseRow } from './browseRows';

/** Which card browser rows are selected, with range selection from an anchor. */
export class BrowseSelection {
	/** Select mode: rows show their checkboxes (a long press on a phone turns it on). */
	selecting = $state(false);
	selected = $state.raw<Set<string>>(new Set());
	#anchor: number | null = null;

	/** Toggle one row of `rows`, or with `range` every row from the anchor to it. */
	toggle(rows: readonly BrowseRow[], row: BrowseRow, index: number, range: boolean): void {
		const next = new Set(this.selected);
		if (range && this.#anchor !== null) {
			const [from, to] = this.#anchor < index ? [this.#anchor, index] : [index, this.#anchor];
			for (const r of rows.slice(from, to + 1)) next.add(r.card.id);
		} else if (next.has(row.card.id)) next.delete(row.card.id);
		else next.add(row.card.id);
		this.#anchor = index;
		this.selected = next;
	}

	longPress(row: BrowseRow, index: number): void {
		this.selecting = true;
		this.#anchor = index;
		this.selected = new Set([...this.selected, row.card.id]);
	}

	/** Every row of `rows`, or none when they are all chosen already. */
	toggleAll(rows: readonly BrowseRow[], allChosen: boolean): void {
		this.selected = allChosen ? new Set() : new Set(rows.map((row) => row.card.id));
	}

	end(): void {
		this.selecting = false;
		this.selected = new Set();
		this.#anchor = null;
	}

	/** Deleted cards leave the selection. */
	drop(ids: ReadonlySet<string>): void {
		this.selected = new Set([...this.selected].filter((id) => !ids.has(id)));
	}
}
