// The card browser's bulk actions and their undo (#305): one change at a time over the chosen cards, the progress
// while it writes, the error it ends with, and the toast's Undo, kept UNDO_MS (paused while the pointer or the focus
// is on the toast). Timers come from the session's deps (record 0009); the writes and the reload are passed in.
import { errorText } from '#lib/api/apiErrors.ts';
import type { Timers } from '#lib/context/deps.ts';
import { t } from '#lib/i18n/index.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import type { BulkChange, BulkOptions } from '../commands/bulk';
import { PartialCardsError } from '../commands/cards';
import { UNDO_MS } from '../decks/cardActions';
import { doneText } from './browseView';

/** What the toast's Undo writes back. */
export interface UndoSlot {
	ws: number;
	rows: StudyCard[];
	revive: boolean;
	text: string;
}

export interface BulkRunDeps {
	timers: Timers;
	/** bulkCards over the session's study state. */
	bulk(ws: number, ids: readonly string[], change: BulkChange, opts: BulkOptions): Promise<StudyCard[]>;
	/** bulkRestore over the session's study state. */
	restore(ws: number, rows: readonly StudyCard[], opts: { revive: boolean } & BulkOptions): Promise<void>;
	/** Reloads the workspace's cards after a write (forced). */
	reload(ws: number): Promise<void>;
	/** The workspace shown now: a write that ends after a switch neither reloads nor offers its undo. */
	current(): number | null;
	/** A deck's name, for the toast of a move. */
	deckName(id: string): string;
	/** The cards a delete removed (they leave the selection). */
	onDeleted(ids: ReadonlySet<string>): void;
}

/** Runs the card browser's bulk changes one at a time with progress, and keeps the undo for a while (#305). */
export class BulkRun {
	busy = $state(false);
	progress = $state<{ done: number; total: number } | null>(null);
	error = $state('');
	/** The workspace `follow` last saw (undefined before the first call). */
	#shown: number | null | undefined = undefined;
	undo = $state<UndoSlot | null>(null);
	#deps: BulkRunDeps;
	#timer: unknown = undefined;
	#paused = false;

	constructor(deps: BulkRunDeps) {
		this.#deps = deps;
	}

	/** Offers the undo of `slot`, unless the workspace changed while it was written. */
	#offer(slot: UndoSlot): void {
		if (slot.ws !== this.#deps.current()) return;
		this.undo = slot;
		this.#arm();
	}

	/** Reloads `ws`, unless another workspace is shown now (its cards must not replace the new ones). */
	async #reload(ws: number): Promise<void> {
		if (ws === this.#deps.current()) await this.#deps.reload(ws);
	}

	/** The toast is gone: nothing holds it any more (an Undo click leaves no pointerleave or focusout behind). */
	#dropToast(): void {
		this.undo = null;
		this.#paused = false;
		this.#deps.timers.clear(this.#timer);
	}

	#arm(): void {
		this.#deps.timers.clear(this.#timer);
		if (!this.#paused) this.#timer = this.#deps.timers.set(() => (this.undo = null), UNDO_MS);
	}

	#onProgress = (done: number, total: number): void => void (this.progress = { done, total });

	/** Applies `change` to `ids` in workspace `ws` (nothing without a workspace, ids, or while busy). */
	async run(ws: number | null, change: BulkChange, ids: readonly string[]): Promise<void> {
		if (ws === null || ids.length === 0 || this.busy) return;
		this.busy = true;
		this.error = '';
		this.#dropToast();
		const asked = new Set(ids);
		const target = change.type === 'move' ? this.#deps.deckName(change.deckId) : '';
		try {
			const before = await this.#deps.bulk(ws, ids, change, { onProgress: this.#onProgress });
			const count = before.filter((row) => asked.has(row.id)).length || before.length;
			if (before.length > 0) {
				this.#offer({
					ws,
					rows: before,
					revive: change.type === 'delete',
					text: doneText(change, count, target)
				});
			}
			if (change.type === 'delete') this.#deps.onDeleted(asked);
		} catch (err) {
			// An error of a workspace no longer shown is not shown under another one.
			if (ws === this.#deps.current()) this.error = errorText(err, t('flashcards.browse.failed'));
			if (err instanceof PartialCardsError && err.rows.length > 0) {
				this.#offer({
					ws,
					rows: err.rows,
					revive: change.type === 'delete',
					text: doneText(change, err.rows.length, target)
				});
			}
		} finally {
			this.busy = false;
			this.progress = null;
			await this.#reload(ws);
		}
	}

	/** The toast's Undo: writes the last change's rows back as they were. */
	async undoLast(): Promise<void> {
		const slot = this.undo;
		if (slot === null || this.busy) return;
		this.#dropToast();
		this.busy = true;
		try {
			await this.#deps.restore(slot.ws, slot.rows, { revive: slot.revive, onProgress: this.#onProgress });
		} catch (err) {
			if (slot.ws === this.#deps.current()) this.error = errorText(err, t('study.store.undoFailed'));
		} finally {
			this.busy = false;
			this.progress = null;
			await this.#reload(slot.ws);
		}
	}

	/** The pointer or the focus is on the toast: it stays. */
	pause(): void {
		this.#paused = true;
		this.#deps.timers.clear(this.#timer);
	}

	/** The pointer or the focus left the toast: its time starts again. */
	resume(): void {
		this.#paused = false;
		this.#arm();
	}

	/** The page now shows workspace `ws`: the undo of another workspace's change goes, and so does an error. */
	follow(ws: number | null): void {
		if (this.undo !== null && this.undo.ws !== ws) this.#dropToast();
		if (this.#shown !== undefined && this.#shown !== ws) this.error = '';
		this.#shown = ws;
	}

	dispose(): void {
		this.#deps.timers.clear(this.#timer);
	}
}
