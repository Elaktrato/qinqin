// The hints of the study session's card on screen (#215): the workspace's hint settings, the card's hint state
// (bound from its HintScope), starter mode (#214), the Picture hint (#212) and the plan of a resolved card. One per
// session page, built during its init: its effect (the shown card's picture) is the page's first after the
// shortcut scopes, as it was when it sat in the page.
import { t } from '#lib/i18n/index.ts';
import type { Entry } from '#lib/api/types.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import { pictureFor } from '#lib/aids/pictures.ts';
import { readVisualAids } from '#lib/aids/visualAids.ts';
import type { RomanisationView } from '#lib/languages/useRomanisation.ts';
import type { ReviewEvent } from '#lib/studycore/types.ts';
import { dictationHintEntry } from '#lib/features/flashcards/cards/dictation.ts';
import type { CardHints } from '#lib/features/flashcards/face/cardHints.svelte.ts';
import {
	EMPTY_PLAN,
	hintsForEntry,
	readHintSettings,
	resolveHints,
	type HintKind,
	type HintMode
} from '#lib/features/flashcards/face/hints.ts';
import {
	readStarterSettings,
	replayStarter,
	stageNote,
	starterAppliesTo,
	starterForcedHints,
	starterFront,
	starterProfile,
	usuallyKanaOf,
	type StarterFront,
	type StarterReview
} from '#lib/starter/starter.ts';
import type { FlowItem } from './cardFlow';

/** A card once it can be shown: what the hints read of it. */
export interface HintCard {
	item: FlowItem;
	entry: Entry;
}

export interface StarterView {
	front: StarterFront | null;
	note: string | null;
	forced: Partial<Record<HintKind, HintMode>>;
}

export interface SessionHintsOptions {
	session: Session;
	/** The page's romanisation view (useRomanisation, a context read). */
	romanisation: RomanisationView;
	/** The entry id of the card on screen (its picture is fetched). */
	shownEntryId: () => number | undefined;
	/** The card's hint state: the page's state, bound from the card's HintScope. */
	cardHints: () => CardHints | null;
	/** The workspace's reviews and this session's (starter mode replays them). */
	history: () => readonly ReviewEvent[];
}

/** The hints of the session's card on screen (#215): settings, the card's hint state and the Picture hint. */
export class SessionHints {
	readonly #session: Session;
	readonly #cardHints: () => CardHints | null;
	readonly #history: () => readonly ReviewEvent[];
	// Hidden romanisation (#284): the hidden readings are the last hint step.
	readonly #romanisation: RomanisationView;
	readonly #noteText: Record<string, string>;

	readonly hintSettings = $derived.by(() => readHintSettings(this.#session.workspaces.current?.settings));
	// Starter mode (#214): the stage of a vocab card's word, derived from the card's own reviews.
	readonly starterSettings = $derived.by(() => readStarterSettings(this.#session.workspaces.current?.settings));
	readonly starterReviews = $derived.by(() => {
		const byCard = new Map<string, StarterReview[]>();
		if (!this.starterSettings.enabled) return byCard;
		for (const review of this.#history()) {
			const id = review?.payload?.cardId;
			if (typeof id !== 'string') continue;
			const list = byCard.get(id) ?? [];
			list.push({ at: review.ts, grade: review.payload.grade });
			byCard.set(id, list);
		}
		return byCard;
	});
	// The Picture hint (#212) is offered once the entry's picture is known and the Pictures visual aid is on.
	readonly visualAids = $derived.by(() => readVisualAids(this.#session.workspaces.current?.settings));
	pictureTick = $state(0);

	constructor(opts: SessionHintsOptions) {
		this.#session = opts.session;
		this.#cardHints = opts.cardHints;
		this.#history = opts.history;
		this.#romanisation = opts.romanisation;
		this.#noteText = {
			kana: t('flashcards.starter.new.kana'),
			katakana: t('flashcards.starter.new.katakana'),
			noRomaji: t('flashcards.starter.new.noRomaji'),
			pictureHint: t('flashcards.starter.new.pictureHint'),
			kanji: t('flashcards.starter.new.kanji'),
			hanzi: t('flashcards.starter.new.hanzi'),
			noPinyin: t('flashcards.starter.new.noPinyin'),
			normal: t('flashcards.starter.new.normal')
		};
		$effect(() => {
			const id = opts.shownEntryId();
			if (id === undefined || !this.visualAids.pictures) return;
			void pictureFor(this.#session.caches.pictures, id).then(() => (this.pictureTick += 1));
		});
	}

	/** The card's hint state (null while no card's HintScope is mounted). */
	get cardHints(): CardHints | null {
		return this.#cardHints();
	}

	starterOf = (current: HintCard): StarterView | null => {
		if (current.item.kind !== 'vocab') return null;
		const profile = starterProfile(current.entry.language);
		if (profile === null) return null;
		const deckIds = current.item.card?.deckIds ?? current.item.deckIds ?? [];
		if (!starterAppliesTo(this.starterSettings, current.entry.language, deckIds)) return null;
		const romanisation = this.#romanisation;
		const word = { usuallyKana: profile === 'ja' && usuallyKanaOf(current.entry) };
		const progress = replayStarter(profile, word, this.starterReviews.get(current.item.cardId) ?? []);
		const front = starterFront(profile, progress.stage, word, current.entry, { shows: romanisation.shows });
		const kana = current.entry.readings.find((r) => r.type === 'kana')?.value ?? '';
		const note = progress.justAdvanced
			? stageNote(profile, progress.stage, word, { katakana: /^[゠-ヿ]+$/.test(kana), shows: romanisation.shows })
			: null;
		return {
			front,
			note: note === null ? null : this.#noteText[note],
			forced: starterForcedHints(profile, progress.stage, word)
		};
	};

	hasPicture = (id: number): boolean => {
		void this.pictureTick;
		return this.visualAids.pictures && (this.#session.caches.pictures.peek(id) ?? null) !== null;
	};

	// A dictation card (#229) offers no reading hint for a word whose written form is a reading: it would be the answer.
	hintEntryOf = (current: HintCard) => {
		const entry = hintsForEntry(current.entry, {
			hasPicture: this.hasPicture(current.entry.id),
			romanisation: this.#romanisation.prefs
		});
		return current.item.kind === 'dictation' ? dictationHintEntry(entry) : entry;
	};

	// current is null for a moment when the card leaves: the page still reads the leaving card's hints (the key
	// line) before its HintScope is gone, and Svelte (5.59) no longer keeps the {@const} at its last card then.
	hintPlanOf = (current: HintCard | null) =>
		current === null
			? EMPTY_PLAN
			: resolveHints({
					cardKind: current.item.kind,
					settings: this.hintSettings,
					entry: this.hintEntryOf(current),
					forced: this.starterOf(current)?.forced
				});
}
