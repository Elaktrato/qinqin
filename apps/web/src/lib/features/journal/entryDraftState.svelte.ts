// The journal editor's draft and its autosave (#593, split out of EntryEditor): the entry, its title, text and
// date as the learner edits them, whether the entry exists on the server yet, and the one save chain every save
// goes through. The editor owns one per mount (record 0009); timers and the save come in as deps.

import type { Timers } from '#lib/context/deps.ts';
import { AUTOSAVE_MS } from './entryDraft';
import { entryTitle, plainText, type SaveState } from './editorLogic';
import type { JournalEntry } from './types';

export interface EntryDraftDeps {
	timers: Timers;
	/** Sends the entry to the server and answers the stored copy. */
	save(entry: JournalEntry, opts: { keepalive?: boolean }): Promise<JournalEntry>;
	/**
	 * Runs after a save landed and the draft took the stored copy. Awaited inside the save chain, so the next save
	 * (and a delete waiting on the chain) starts after it.
	 */
	saved(entry: JournalEntry, info: { firstSave: boolean; textChanged: boolean }): Promise<void> | void;
	/** The text a failed save shows (catalogue text, record 0001). */
	errorText(err: unknown): string;
}

/** The editor's draft of one entry and its autosave chain; every save goes through it in order. */
export class EntryDraft {
	entry = $state<JournalEntry | null>(null);
	title = $state('');
	text = $state('');
	date = $state('');
	/** The entry exists on the server. */
	persisted = $state(false);
	saveState = $state<SaveState>('idle');
	/** Why the last save failed (catalogue text, record 0001). */
	saveError = $state('');

	#deps: EntryDraftDeps;
	#savedText = '';
	#dirty = false;
	/** The entry was deleted: stop saving it. */
	#gone = false;
	#timer: unknown = undefined;
	#chain: Promise<boolean> = Promise.resolve(true);

	constructor(deps: EntryDraftDeps) {
		this.#deps = deps;
	}

	/** Something was typed: save after a pause. */
	touch(): void {
		this.#dirty = true;
		this.saveState = 'dirty';
		this.#cancelTimer();
		this.#timer = this.#deps.timers.set(() => void this.flush(), AUTOSAVE_MS);
	}

	/** Saves now if there is anything unsaved; resolves false when the save failed. */
	flush(opts: { keepalive?: boolean } = {}): Promise<boolean> {
		this.#cancelTimer();
		this.#chain = this.#chain.then(() => this.#save(opts));
		return this.#chain;
	}

	/** Forgets the unsaved state before another entry loads (after a flush). */
	reset(): void {
		this.#cancelTimer();
		this.saveState = 'idle';
		this.#dirty = false;
		this.#gone = false;
	}

	/** A new, not yet saved entry. */
	startNew(fresh: JournalEntry, title: string): void {
		this.entry = fresh;
		this.title = title;
		this.text = '';
		this.date = fresh.date;
		this.persisted = false;
		this.#savedText = '';
	}

	/** An entry read from the server. */
	startLoaded(found: JournalEntry): void {
		this.entry = found;
		this.title = found.title;
		this.text = found.text;
		this.date = found.date;
		this.persisted = true;
		this.#savedText = found.text;
	}

	/** No entry to edit (not found, or the load failed). */
	clear(): void {
		this.entry = null;
	}

	/** The entry no longer exists on the server: keep the text on screen, but stop saving. */
	markGone(): void {
		this.#gone = true;
		this.#dirty = false;
		this.#cancelTimer();
		this.saveState = 'idle';
	}

	/**
	 * Stops saving before a delete and resolves once a save that is already on its way has landed: it must land
	 * before the delete, not after.
	 */
	async stopForDelete(): Promise<void> {
		this.#cancelTimer();
		this.#dirty = false;
		this.#gone = true;
		await this.#chain.catch(() => false);
	}

	/** The delete failed: the entry is still there. */
	deleteFailed(): void {
		this.#gone = false;
	}

	#cancelTimer(): void {
		if (this.#timer !== undefined) this.#deps.timers.clear(this.#timer);
		this.#timer = undefined;
	}

	async #save(opts: { keepalive?: boolean }): Promise<boolean> {
		const entry = this.entry;
		if (!entry || !this.#dirty || this.#gone) return true;
		// Nothing typed yet: an untouched new entry is never created.
		if (!this.persisted && this.title.trim() === '' && this.text.trim() === '') {
			this.#dirty = false;
			this.saveState = 'idle';
			return true;
		}
		this.#dirty = false;
		this.saveState = 'saving';
		// The server refuses control characters and a title over its limit: send what it takes.
		const snapshot: JournalEntry = {
			...entry,
			title: entryTitle(this.title),
			text: plainText(this.text),
			date: this.date || entry.date
		};
		const textChanged = snapshot.text !== this.#savedText;
		try {
			const saved = await this.#deps.save(snapshot, opts);
			this.entry = saved;
			this.#savedText = saved.text;
			const firstSave = !this.persisted;
			this.persisted = true;
			this.saveState = this.#dirty ? 'dirty' : 'saved';
			await this.#deps.saved(saved, { firstSave, textChanged });
			return true;
		} catch (err) {
			this.#dirty = true;
			this.saveError = this.#deps.errorText(err);
			this.saveState = 'error';
			return false;
		}
	}
}
