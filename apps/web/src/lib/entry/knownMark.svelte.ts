// The entry page's "I know this" mark (#361): the person's known mark of the entry shown, set and cleared in the
// current workspace. The page lends the write and says which entry is on screen.
import { errorText } from '#lib/api/apiErrors.ts';
import { t } from '#lib/i18n/index.ts';

export interface KnownMarkDeps {
	/** Sets or clears the mark (setKnownMark). */
	set: (workspace: number, entryId: number, known: boolean) => Promise<void>;
	/** The id of the entry on screen, so a late answer for another entry is dropped. */
	shown: () => number | null;
}

/** The entry page's "I know this" mark (#361) in the current workspace. */
export class KnownMark {
	known = $state(false);
	busy = $state(false);
	error = $state('');

	readonly #deps: KnownMarkDeps;

	constructor(deps: KnownMarkDeps) {
		this.#deps = deps;
	}

	/** Flips the mark of an entry; a press while a write is in flight does nothing. */
	async toggle(workspace: number, entryId: number): Promise<void> {
		if (this.busy) return;
		const next = !this.known;
		this.busy = true;
		this.error = '';
		try {
			await this.#deps.set(workspace, entryId, next);
			if (this.#deps.shown() === entryId) this.known = next;
		} catch (err) {
			this.error = errorText(err, t('entry.known.failed'));
		} finally {
			this.busy = false;
		}
	}
}
