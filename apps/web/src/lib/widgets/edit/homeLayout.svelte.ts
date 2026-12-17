// Home's layout as Home shows and edits it (#493, edit Home in place; before: Settings → Home, #188/#366). The value
// is the same user-global keyed row `home-layout` as before (layout.ts): Home reads it (held for the session, #290),
// and in edit mode every change shows at once and saves as it happens. Saves queue one at a time, always of the
// newest layout; a failed save says so and offers Retry and Discard (back to what the server last confirmed).
//
// Every save writes the whole row, so edit mode never builds on a copy that may be old (the device copy Home showed
// first, or a layout another device changed since): it reads the row again as it opens and when the tab comes back
// (refresh), and changes wait until that read lands (canEdit). A failed read says so and offers Retry; it never falls
// back to the old copy.
//
// The home heatmap's layout (the `widget-options` row, a widget option set in edit mode) saves the same way.

import type { Session } from '#lib/context/session.svelte.ts';
import { errorText } from '#lib/api/apiErrors.ts';
import { t } from '#lib/i18n/index.ts';
import { refreshLayout, rememberHeatmapLayout, rememberLayout } from '../homeData';
import { saveLayout } from '../layout';
import { editableLayout } from '../editor';
import { DEFAULT_HEATMAP_LAYOUT, saveHeatmapLayout, type HeatmapLayout } from '../options';

export type SaveStatus = 'idle' | 'saving' | 'saved' | 'error';

/**
 * Home's layout as shown and edited (#493): changes show at once and save one at a time, with Retry and Discard
 * after a failure.
 */
export class HomeLayout {
	/** The layout Home shows: null = nothing stored, so the default. */
	stored = $state<string[] | null>(null);
	saveStatus = $state<SaveStatus>('idle');
	saveError = $state('');
	/** A fresh read is under way (edit mode opened, the tab came back): changes wait for it. */
	syncing = $state(false);
	/** Why the last fresh read failed ('' = it did not): changes wait for a Retry. */
	syncError = $state('');

	#session: Session;
	#save: (ids: readonly string[]) => Promise<void>;
	#load: () => Promise<string[] | null>;
	/** Counts fresh reads begun: only the newest one lands. */
	#reads = 0;
	/** Bumped by every change: a read begun before one never overwrites it. */
	#changes = 0;
	/** What the server last confirmed (or what was read): Discard goes back to it. */
	#confirmed: string[] | null = null;
	/** Set by the first change: a read that lands later never overwrites it. */
	#touched = false;
	#inFlight = false;
	#pending = false;

	constructor(
		session: Session,
		initial: string[] | null,
		save: (ids: readonly string[]) => Promise<void> = saveLayout,
		load: () => Promise<string[] | null> = () => refreshLayout(session)
	) {
		this.#session = session;
		this.#save = save;
		this.#load = load;
		this.stored = initial;
		this.#confirmed = initial;
	}

	/** loaded: a fresh read from the server. Ignored once this page changed the layout. */
	loaded(ids: string[] | null): void {
		if (this.#touched) return;
		this.stored = ids;
		this.#confirmed = ids;
	}

	/** canEdit: the layout is known fresh, so a change may build on it. */
	get canEdit(): boolean {
		return !this.syncing && this.syncError === '';
	}

	/** True while a save is under way or a change waits to be sent. */
	get busy(): boolean {
		return this.#inFlight || this.#pending;
	}

	/** A change of this page the server does not have yet (saving, waiting, or failed). */
	#unsaved(): boolean {
		return this.busy || this.saveStatus === 'error';
	}

	/**
	 * refresh reads the row again before (more) changes build on it. A change of this page that is not saved yet (in
	 * flight, waiting, or failed) is newer than any read, so the read is skipped then.
	 */
	async refresh(): Promise<void> {
		if (this.#unsaved()) return;
		const asked = ++this.#reads;
		const changes = this.#changes;
		this.syncing = true;
		this.syncError = '';
		try {
			const ids = await this.#load();
			if (asked !== this.#reads) return;
			if (changes === this.#changes && !this.#unsaved()) {
				this.stored = ids;
				this.#confirmed = ids;
			}
			this.syncing = false;
		} catch (err) {
			if (asked !== this.#reads) return;
			this.syncError = errorText(err, t('settings.home.noAnswer'));
			this.syncing = false;
		}
	}

	/** set shows a new layout at once and saves it; false (nothing changes) while the layout is not known fresh. */
	set(next: string[]): boolean {
		if (!this.canEdit) return false;
		this.#touched = true;
		this.#changes++;
		this.stored = next;
		void this.persist();
		return true;
	}

	/** persist saves the newest layout; also Retry after a failed save. */
	async persist(): Promise<void> {
		this.saveStatus = 'saving';
		this.saveError = '';
		if (this.#inFlight) {
			this.#pending = true;
			return;
		}
		this.#inFlight = true;
		try {
			do {
				this.#pending = false;
				const value = editableLayout(this.stored);
				await this.#save(value);
				rememberLayout(this.#session, value);
				this.#confirmed = value;
			} while (this.#pending);
			this.saveStatus = 'saved';
		} catch (err) {
			this.#pending = false;
			this.saveError = errorText(err, t('settings.home.noAnswer'));
			this.saveStatus = 'error';
		} finally {
			this.#inFlight = false;
		}
	}

	/** discard goes back to the layout the server last confirmed. */
	discard(): void {
		this.#changes++;
		this.stored = this.#confirmed;
		this.saveStatus = 'idle';
		this.saveError = '';
	}
}

/**
 * HeatmapChoice: the home heatmap's layout (garden, month or week). Saved on change, one save at a time and always of
 * the newest choice; a failed earlier save is superseded by the newer one, only a failed newest save goes back to the
 * last layout the server confirmed (#100 review). `saved` is what the heatmap on Home shows.
 */
export class HeatmapChoice {
	value = $state<HeatmapLayout>(DEFAULT_HEATMAP_LAYOUT);
	saved = $state<HeatmapLayout>(DEFAULT_HEATMAP_LAYOUT);
	error = $state('');

	#session: Session;
	#save: (layout: HeatmapLayout) => Promise<void>;
	#inFlight = false;
	#pending = false;

	constructor(
		session: Session,
		initial: HeatmapLayout,
		save: (layout: HeatmapLayout) => Promise<void> = saveHeatmapLayout
	) {
		this.#session = session;
		this.#save = save;
		this.value = this.saved = initial;
	}

	/** loaded: a fresh read; ignored while a choice is being saved. */
	loaded(layout: HeatmapLayout): void {
		if (this.#inFlight) return;
		this.value = this.saved = layout;
	}

	/** choose shows the choice and saves it; resolves true once the newest choice is saved. */
	async choose(next: HeatmapLayout): Promise<boolean> {
		this.value = next;
		this.error = '';
		if (this.#inFlight) {
			this.#pending = true;
			return false;
		}
		this.#inFlight = true;
		let failure: unknown;
		try {
			do {
				this.#pending = false;
				const value = this.value;
				try {
					await this.#save(value);
					rememberHeatmapLayout(this.#session, value);
					this.saved = value;
					failure = null;
				} catch (err) {
					failure = err;
				}
			} while (this.#pending);
		} finally {
			this.#inFlight = false;
		}
		if (failure === null) return true;
		this.value = this.saved;
		this.error = t('settings.home.layoutSaveFailed', { reason: errorText(failure, t('settings.home.noAnswer')) });
		return false;
	}
}
