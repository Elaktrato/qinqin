// What a study setup would study today (moved from the study page for the
// study modal): due and new counts, what Study all would add, the number of
// cards Start plans under the saved limits (the queue itself, #288), which card
// types have anything to study (#289), the type warnings and the line that says
// why nothing can start. Pure: the real planners (cardFlow, levelQueue) with
// the data the caller loaded.

import { t } from '#lib/i18n/index.ts';
import type { EntryBase, Scheme } from '#lib/api/types.ts';
import { deckSessionItems, sessionCounts } from '../session/cardFlow';
import { enabledKinds, type DeckSettings } from '#lib/studycore/deckSettings.ts';
import {
	levelEntryCount,
	levelPlanCounts,
	levelTypeWarnings,
	levelUsable,
	type LevelUnit
} from '../session/levelQueue';
import { limitsOf } from '#lib/studycore/limits.ts';
import { cardsInDecks } from '#lib/studycore/readModel.ts';
import { CARD_TYPES, type StudySessionMode } from '../session/session';
import { buriedLevelEntries, buriedNow } from '../session/siblings';
import { COMPANION_KINDS } from '../session/sessionStart';
import { hasStrokeData } from '#lib/writing/strokeIndex.ts';
import { writableChars } from '#lib/exercises/writing.ts';
import { profileOf } from '#lib/languages/profiles.ts';
import type { StudyContext } from '#lib/studycore/studyContext.ts';
import {
	OPT_IN_KINDS,
	OWN_KINDS,
	type OptInKind,
	type ReviewEvent,
	type StudyCard,
	type StudyCardKind
} from '#lib/studycore/types.ts';

/** The counts distinguish "none" from "some"; the session applies its own caps. */
const COUNT_CAP = 999;

export interface SetupLevelInput {
	/** The selected scheme when it is installed for the workspace language, else null. */
	scheme: Scheme | null;
	levelName: string | null;
	schemesLoaded: boolean;
	schemeError: string;
	/** How many schemes the workspace language has. */
	schemeCount: number;
	entries: readonly EntryBase[];
	loading: boolean;
	error: string;
}

export interface SetupPlanInput {
	status: 'no-workspace' | 'loading' | 'ready';
	mode: StudySessionMode;
	deckIds: readonly string[];
	/** The kinds the setup selects (setupKinds). */
	kinds: readonly StudyCardKind[];
	newLimit: number;
	reviewLimit: number;
	cards: readonly StudyCard[];
	reviews: readonly ReviewEvent[];
	deckSettings: Record<string, DeckSettings>;
	weights: readonly number[];
	ctx: StudyContext;
	language: string;
	/** `kind:entryId` companions the eligibility index rules out (EligibilityIndex.skip). */
	skip?: ReadonlySet<string>;
	/**
	 * The session would start offline (plansOffline): it plans no companions, so the counts and `session` leave them
	 * out too; the types stay offered (their companions return online).
	 */
	offline?: boolean;
	/** Offline (#455): the words whose companions may still be planned (EligibilityIndex.knows), as in the session. */
	offlineKnown?: (entryId: number) => boolean;
	/**
	 * Which opt-in kinds may be offered: `enabled` (the modal) those a selected
	 * deck switches on; `any` (Advanced, whose switch turns them on for every
	 * deck) each one as if switched on.
	 */
	optIns?: 'enabled' | 'any';
	level: SetupLevelInput;
}

/** Why a card type is not offered (#289). */
export type HiddenReason = 'onlyCharacters' | 'noSentences' | 'noWriting' | 'noPinyin' | 'notInLevels' | 'nothingNow';

export interface HiddenType {
	kind: StudyCardKind;
	reason: HiddenReason;
}

export interface Counts {
	due: number;
	fresh: number;
}

export interface SetupPlan {
	counts: Counts;
	/** What Study all would contain (no session cap, no daily limit). */
	allCounts: Counts;
	/** The cards Start plans: the length of its queue under the saved limits. */
	session: number;
	/**
	 * The card types offered (the language's, opt-in ones per `optIns`) that
	 * have something to study now, due or new (the Study all plan). Every
	 * offered type while the data is not ready.
	 */
	available: StudyCardKind[];
	/** The offered types left out, with the reason; in kind order. */
	hidden: HiddenType[];
	/**
	 * What the Study all plan holds of each offered kind, whether the setup selects it or not (Start's mix-in rows,
	 * #358); a kind with nothing is absent. Empty until the data is ready.
	 */
	kindCounts: Partial<Record<StudyCardKind, number>>;
	byKind: Record<StudyCardKind, number>;
	/** Planned companion cards (made the first time they are studied). */
	companions: number;
	warnings: string[];
	/** Why Start cannot run, '' when it can. */
	guidance: string;
	/** No deck of the session has a daily limit. */
	noDailyLimit: boolean;
	levelUnit: LevelUnit;
	levelEntryTotal: number;
	/** The level resolves against the installed schemes. */
	levelSelected: boolean;
}

const NO_KINDS: Record<StudyCardKind, number> = {
	vocab: 0,
	sentence: 0,
	writing: 0,
	tone: 0,
	reverse: 0,
	cloze: 0,
	read: 0,
	listening: 0,
	dictation: 0,
	speaking: 0
};

function isOptIn(kind: StudyCardKind): boolean {
	return OPT_IN_KINDS.includes(kind as OptInKind);
}

function deckItems(
	input: SetupPlanInput,
	now: Date,
	opts: {
		studyAll?: boolean;
		limits?: boolean;
		kinds?: readonly StudyCardKind[];
		deckSettings?: Record<string, DeckSettings>;
		online?: boolean;
	} = {}
) {
	const kinds = opts.kinds ?? input.kinds;
	if (input.deckIds.length === 0 || kinds.length === 0) return [];
	return deckSessionItems({
		cards: input.cards,
		reviews: input.reviews,
		deckIds: input.deckIds,
		kinds,
		newLimit: opts.limits === true ? input.newLimit : COUNT_CAP,
		reviewLimit: opts.limits === true ? input.reviewLimit : COUNT_CAP,
		now,
		w: input.weights,
		language: input.language,
		deckSettings: opts.deckSettings ?? input.deckSettings,
		ctx: input.ctx,
		skip: input.skip,
		offline: opts.online !== true && input.offline === true,
		offlineKnown: input.offlineKnown,
		...(opts.studyAll === true ? { studyAll: true } : {})
	});
}

function deckCounts(
	input: SetupPlanInput,
	now: Date,
	studyAll: boolean
): { due: number; fresh: number; byKind: Record<StudyCardKind, number> } {
	return sessionCounts(deckItems(input, now, { studyAll }), input.reviews);
}

/**
 * The kinds the type chips may offer: the language's; opt-in ones per `optIns`, an own kind (Read the sentence, #184)
 * only when the selected decks hold such a card; neither for a level session.
 */
function offeredKinds(input: SetupPlanInput): StudyCardKind[] {
	const own = profileOf(input.language).cardKinds;
	if (input.mode === 'levels') return own.filter((kind) => !isOptIn(kind) && !isOwnKind(kind));
	const enabled =
		input.optIns === 'any' ? new Set<OptInKind>(OPT_IN_KINDS) : enabledKinds(input.deckSettings, input.deckIds);
	const made = new Set(cardsInDecks(input.cards, input.deckIds).map((card) => card.kind));
	return own.filter((kind) => (isOwnKind(kind) ? made.has(kind) : !isOptIn(kind) || enabled.has(kind as OptInKind)));
}

function isOwnKind(kind: StudyCardKind): boolean {
	return (OWN_KINDS as readonly StudyCardKind[]).includes(kind);
}

/** The deck settings with every opt-in kind switched on for the selected decks (Advanced's view). */
function allOptIns(input: SetupPlanInput): Record<string, DeckSettings> {
	const out: Record<string, DeckSettings> = { ...input.deckSettings };
	for (const id of input.deckIds) {
		const stored = out[id];
		out[id] = { ...(stored ?? { deckId: id, extra: {} }), deckId: id, cardTypes: [...OPT_IN_KINDS] };
	}
	return out;
}

/** The kinds a single character makes, as the session plans them (companions.ts). */
const CHARACTER_KINDS: readonly StudyCardKind[] = ['writing', 'sentence', 'tone', 'cloze'];

/** Why a deck selection has nothing of `kind`: no word qualifies (by the index), or nothing is due or new now. */
function deckHiddenReason(input: SetupPlanInput, kind: StudyCardKind, selected: readonly StudyCard[]): HiddenReason {
	if (kind === 'vocab' || selected.some((card) => card.kind === kind)) return 'nothingNow';
	const qualifies = selected.some(
		(card) =>
			card.kind === 'vocab' &&
			(card.entryKind !== 'character' || CHARACTER_KINDS.includes(kind)) &&
			!(input.skip?.has(`${kind}:${card.entryId}`) ?? false) &&
			(kind !== 'writing' || card.written === undefined || writableChars(card.written).length > 0)
	);
	if (qualifies) return 'nothingNow';
	// Single characters (是, a course's script lessons) make no reverse, listening, dictation or speaking cards:
	// those come with words.
	const vocab = selected.filter((card) => card.kind === 'vocab');
	if (!CHARACTER_KINDS.includes(kind) && vocab.length > 0 && vocab.every((card) => card.entryKind === 'character'))
		return 'onlyCharacters';
	if (kind === 'sentence' || kind === 'cloze') return 'noSentences';
	if (kind === 'writing') return 'noWriting';
	if (kind === 'tone') return 'noPinyin';
	return 'nothingNow';
}

/**
 * deckAvailability: the offered kinds the Study all plan has no item of. Each
 * opt-in kind is planned in a pass of its own: a word with a queued card gets
 * no opt-in companion, and a word gets at most one (reverse preferred), so
 * planned together with the others they would look empty whenever Vocab is.
 */
function deckAvailability(
	input: SetupPlanInput,
	now: Date,
	offered: readonly StudyCardKind[],
	selected: readonly StudyCard[]
): { hidden: HiddenType[]; counts: Partial<Record<StudyCardKind, number>> } {
	const deckSettings = input.optIns === 'any' ? allOptIns(input) : input.deckSettings;
	const passes = [offered.filter((kind) => !isOptIn(kind)), ...offered.filter(isOptIn).map((kind) => [kind])];
	const counts: Partial<Record<StudyCardKind, number>> = {};
	for (const kinds of passes) {
		// Planned as online: offline, a companion type is not empty, only out of reach until the connection returns.
		for (const item of deckItems(input, now, { studyAll: true, kinds, deckSettings, online: true }))
			counts[item.kind] = (counts[item.kind] ?? 0) + 1;
	}
	return {
		hidden: offered
			.filter((kind) => counts[kind] === undefined)
			.map((kind) => ({ kind, reason: deckHiddenReason(input, kind, selected) })),
		counts
	};
}

function levelAvailability(
	input: SetupPlanInput,
	unit: LevelUnit,
	offered: readonly StudyCardKind[],
	selected: boolean,
	now: Date
): { hidden: HiddenType[]; counts: Partial<Record<StudyCardKind, number>> } {
	const counts: Partial<Record<StudyCardKind, number>> = {};
	if (!selected || input.level.loading || input.level.entries.length === 0) return { hidden: [], counts };
	const hidden = offered.flatMap((kind): HiddenType[] => {
		if (!levelUsable(unit, [kind])) return [{ kind, reason: 'notInLevels' }];
		const kindCounts = levelCounts(input, unit, [kind], selected, now, true);
		const n = kindCounts.due + kindCounts.fresh;
		if (n > 0) counts[kind] = n;
		return n > 0 ? [] : [{ kind, reason: 'nothingNow' }];
	});
	return { hidden, counts };
}

function levelCounts(
	input: SetupPlanInput,
	unit: LevelUnit,
	kinds: StudyCardKind[],
	selected: boolean,
	now: Date,
	studyAll: boolean
): Counts {
	if (!selected || input.level.entries.length === 0 || !levelUsable(unit, kinds)) return { due: 0, fresh: 0 };
	const counts = levelPlanCounts({
		entries: input.level.entries,
		cards: input.cards,
		reviews: input.reviews,
		now,
		w: input.weights,
		unit,
		kinds,
		ctx: input.ctx,
		hasStrokes: hasStrokeData,
		// A word buried by a reverse or cloze answer today is left out, as in the session.
		excludeEntries: buriedLevelEntries(
			buriedNow({ cards: input.cards, reviews: input.reviews, now, studyDay: input.ctx.day }),
			input.cards
		),
		skip: input.skip,
		...(studyAll ? { studyAll: true } : {})
	});
	return { due: counts.due, fresh: counts.fresh };
}

function levelGuidance(
	input: SetupPlanInput,
	unit: LevelUnit,
	kinds: StudyCardKind[],
	selected: boolean,
	counts: Counts
): string {
	const level = input.level;
	if (!level.schemesLoaded) return t('study.guide.loadingSchemes');
	if (level.schemeError) return level.schemeError;
	if (level.schemeCount === 0) return t('study.guide.noSchemes');
	if (!selected) return t('study.guide.chooseLevel');
	if (level.error) return level.error;
	if (level.loading) return t('study.guide.loadingLevel');
	if (level.entries.length === 0)
		return unit === 'character' ? t('study.guide.levelNoCharacters') : t('study.guide.levelNoWords');
	if (!levelUsable(unit, kinds))
		return unit === 'character' ? t('study.guide.characterKinds') : t('study.guide.vocabOnly');
	if (counts.due + counts.fresh === 0) {
		if (unit === 'character' && !input.kinds.includes('vocab')) return t('study.guide.nothingToWrite');
		return t('study.guide.levelDone');
	}
	return '';
}

/**
 * deckDue: for each of `decks`, what Study all would hold of it alone today (due and new, the setup's kinds) — the
 * counts beside the decks in the study sheet's "What to study" (#358). Empty until the data is ready.
 */
export function deckDue(input: SetupPlanInput, decks: readonly string[], now: Date): Record<string, number> {
	const out: Record<string, number> = {};
	if (input.status !== 'ready' || input.mode !== 'decks') return out;
	for (const id of decks) {
		const counts = sessionCounts(deckItems({ ...input, deckIds: [id] }, now, { studyAll: true }), input.reviews);
		out[id] = counts.due + counts.fresh;
	}
	return out;
}

/** planSetup: what Start and Study all would study now. */
export function planSetup(input: SetupPlanInput, now: Date): SetupPlan {
	const unit: LevelUnit = input.level.scheme?.unit === 'character' ? 'character' : 'word';
	const selected =
		input.level.schemesLoaded &&
		input.level.scheme !== null &&
		input.level.levelName !== null &&
		input.level.scheme.levels.some((level) => level.name === input.level.levelName);
	const levelTotal = levelEntryCount(input.level.entries, unit);
	const capped = (counts: Counts): number =>
		Math.min(counts.due, input.reviewLimit) + Math.min(counts.fresh, input.newLimit);

	if (input.mode === 'levels') {
		// Level sessions never plan reverse, cloze or read.
		const kinds = input.kinds.filter((kind) => !isOptIn(kind) && !isOwnKind(kind));
		const counts = levelCounts(input, unit, kinds, selected, now, false);
		const guidance =
			input.status === 'no-workspace'
				? t('study.guide.noWorkspace')
				: input.status === 'loading'
					? t('study.guide.loading')
					: input.kinds.length === 0
						? t('study.config.selectType')
						: levelGuidance(input, unit, kinds, selected, counts);
		const offered = offeredKinds(input);
		const availability =
			input.status === 'ready'
				? levelAvailability(input, unit, offered, selected, now)
				: { hidden: [], counts: {} };
		const hidden = availability.hidden;
		return {
			counts,
			allCounts: levelCounts(input, unit, kinds, selected, now, true),
			session: capped(counts),
			available: offered.filter((kind) => !hidden.some((h) => h.kind === kind)),
			hidden,
			kindCounts: availability.counts,
			byKind: { ...NO_KINDS },
			companions: 0,
			warnings: levelTypeWarnings(unit, kinds),
			guidance,
			noDailyLimit: false,
			levelUnit: unit,
			levelEntryTotal: levelTotal,
			levelSelected: selected
		};
	}

	const plan = deckCounts(input, now, false);
	const all = deckCounts(input, now, true);
	const counts = { due: plan.due, fresh: plan.fresh };
	const selectedCards = cardsInDecks(input.cards, input.deckIds);
	const offered = offeredKinds(input);
	const availability =
		input.status === 'ready' && input.deckIds.length > 0 && selectedCards.length > 0
			? deckAvailability(input, now, offered, selectedCards)
			: { hidden: [], counts: {} };
	const hidden = availability.hidden;
	const available = offered.filter((kind) => !hidden.some((h) => h.kind === kind));
	const warnings =
		selectedCards.length === 0
			? []
			: input.kinds
					.filter(
						(kind) =>
							(!isOwnKind(kind) || offered.includes(kind)) &&
							plan.byKind[kind] === 0 &&
							!hidden.some((h) => h.kind === kind)
					)
					// Offline, companions wait for the connection (showCompanionNote says so), they are not missing.
					.filter((kind) => input.offline !== true || !COMPANION_KINDS.includes(kind))
					.map((kind) =>
						t('study.setup.nothingOfType', {
							type: CARD_TYPES.find((type) => type.id === kind)?.label ?? kind
						})
					);
	let guidance = '';
	if (input.status === 'no-workspace') guidance = t('study.guide.noWorkspace');
	else if (input.status === 'loading') guidance = t('study.guide.loading');
	else if (input.kinds.length === 0) guidance = t('study.config.selectType');
	else if (input.deckIds.length === 0) guidance = t('study.guide.selectDeck');
	else if (selectedCards.length === 0) guidance = t('study.guide.noCards');
	else if (available.length === 0) guidance = t('study.guide.decksDone');
	else if (!input.kinds.some((kind) => available.includes(kind))) guidance = t('study.guide.otherTypes');
	else if (counts.due + counts.fresh === 0) guidance = t('study.guide.decksDone');
	return {
		counts,
		allCounts: { due: all.due, fresh: all.fresh },
		// The queue Start plans, not an estimate from the counts (#288).
		session: guidance === '' ? deckItems(input, now, { limits: true }).length : 0,
		available,
		hidden,
		kindCounts: availability.counts,
		byKind: plan.byKind,
		companions:
			plan.byKind.sentence +
			plan.byKind.writing +
			plan.byKind.tone +
			plan.byKind.reverse +
			plan.byKind.cloze +
			plan.byKind.listening +
			plan.byKind.dictation +
			plan.byKind.speaking,
		warnings,
		guidance,
		noDailyLimit:
			input.deckIds.length > 0 &&
			input.deckIds.every((id) => {
				const limit = limitsOf(input.ctx, id);
				return limit.new === null && limit.reviews === null;
			}),
		levelUnit: unit,
		levelEntryTotal: levelTotal,
		levelSelected: selected
	};
}
