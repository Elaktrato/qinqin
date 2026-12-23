// The study modal's pure view (the study modal design, 4.1): which card-type
// chips show and how a click changes the setup, and the wording of its lines.

import { t, type MessageKey } from '#lib/i18n/index.ts';
import { formatList } from '#lib/i18n/format.ts';
import { profileOf } from '#lib/languages/profiles.ts';
import { CARD_TYPES, type StudySessionMode } from '../session/session';
import { isUncheckable, setupKinds, type SetupNote, type StudySetup } from './setup';
import type { HiddenReason, HiddenType } from './setupPlan';
import {
	CARD_KINDS,
	OPT_IN_KINDS,
	OWN_KINDS,
	UNCHECKABLE_KINDS,
	type OptInKind,
	type StudyCardKind
} from '#lib/studycore/types.ts';

export interface ChipView {
	id: StudyCardKind;
	label: string;
	checked: boolean;
	/** The last selected kind: it cannot be unchecked. */
	locked: boolean;
}

function isOptIn(kind: StudyCardKind): kind is OptInKind {
	return OPT_IN_KINDS.includes(kind as OptInKind);
}

function isOwn(kind: StudyCardKind): boolean {
	return (OWN_KINDS as readonly StudyCardKind[]).includes(kind);
}

/**
 * visibleChips: the kinds the language offers; Reverse and Cloze only when a
 * selected deck switches them on (`enabled`), and never for a level session;
 * of those, only the ones with something to study (`available`, the plan's,
 * #289; null while unknown: all). A hidden kind keeps its stored choice, and
 * the last selected chip is locked among the visible ones.
 */
export function visibleChips(
	setup: StudySetup,
	enabled: ReadonlySet<OptInKind>,
	language: string,
	available: readonly StudyCardKind[] | null = null
): ChipView[] {
	const offered = profileOf(language).cardKinds;
	// An own kind (Read the sentence, #184) shows only once the plan knows the learner has such a card.
	const shown = (kind: StudyCardKind) => (available === null ? !isOwn(kind) : available.includes(kind));
	// Opt-in and own kinds (Read the sentence, #184) are never studied in a level session.
	const selected = setupKinds(setup, enabled, language).filter(
		(kind) => (setup.mode === 'decks' || !isUncheckable(kind)) && shown(kind)
	);
	return CARD_KINDS.filter(
		(kind) =>
			offered.includes(kind) &&
			(!isUncheckable(kind) || (setup.mode === 'decks' && (!isOptIn(kind) || enabled.has(kind)))) &&
			shown(kind)
	).map((kind) => {
		const checked = selected.includes(kind);
		return {
			id: kind,
			label: CARD_TYPES.find((type) => type.id === kind)?.label ?? kind,
			checked,
			locked: checked && selected.length === 1
		};
	});
}

/** toggleChip: the setup after a click on `id`; an opt-in chip changes only `unchecked`; nothing selected is refused. */
export function toggleChip(
	setup: StudySetup,
	id: StudyCardKind,
	enabled: ReadonlySet<OptInKind>,
	language: string,
	available: readonly StudyCardKind[] | null = null
): StudySetup {
	let next: StudySetup;
	if (isUncheckable(id)) {
		next = setup.unchecked.includes(id)
			? { ...setup, unchecked: setup.unchecked.filter((kind) => kind !== id) }
			: {
					...setup,
					unchecked: UNCHECKABLE_KINDS.filter((kind) => kind === id || setup.unchecked.includes(kind))
				};
	} else {
		next = setup.cardTypes.includes(id)
			? { ...setup, cardTypes: setup.cardTypes.filter((kind) => kind !== id) }
			: { ...setup, cardTypes: CARD_KINDS.filter((kind) => kind === id || setup.cardTypes.includes(kind)) };
	}
	return visibleChips(next, enabled, language, available).some((chip) => chip.checked) ? next : setup;
}

/** chipPatch: the members a click on `id` changes (the store writes only these). */
export function chipPatch(
	setup: StudySetup,
	id: StudyCardKind,
	enabled: ReadonlySet<OptInKind>,
	language: string,
	available: readonly StudyCardKind[] | null = null
): Pick<StudySetup, 'cardTypes'> | Pick<StudySetup, 'unchecked'> | Record<string, never> {
	const next = toggleChip(setup, id, enabled, language, available);
	if (next === setup) return {};
	return isUncheckable(id) ? { unchecked: next.unchecked } : { cardTypes: next.cardTypes };
}

/** whatLine: the What row's value — "My decks · 3 of 4" (every deck: "All my decks"), or "HSK 3.0 · 3" for a level. */
export function whatLine(input: {
	mode: StudySessionMode;
	decks: number;
	allDecks: number;
	scheme: string | null;
	level: string | null;
}): string {
	if (input.mode === 'levels')
		return input.scheme === null || input.level === null
			? t('study.start.whatLevelNone')
			: t('study.start.whatLevel', { scheme: input.scheme, level: input.level });
	return input.decks >= input.allDecks
		? t('study.start.whatAllDecks')
		: t('study.start.whatDecks', { count: input.decks, total: input.allDecks });
}

/** startLength: LENGTH's two choices, today's plan under the limits and all of it, each with its count. */
export function startLength(planned: number, all: number): { value: 'planned' | 'all'; label: string }[] {
	return [
		{ value: 'planned', label: t('study.start.planned', { count: planned }) },
		{ value: 'all', label: t('study.start.all', { count: all }) }
	];
}

const NOTE_KEYS: Record<SetupNote, MessageKey> = {
	levelGone: 'study.modal.note.levelGone',
	decksGone: 'study.modal.note.decksGone',
	typesGone: 'study.modal.note.typesGone'
};

/** noteText: the one line that says the saved setup was repaired, or null. */
export function noteText(notes: readonly SetupNote[]): string | null {
	return notes.length === 0 ? null : notes.map((note) => t(NOTE_KEYS[note])).join(' ');
}

const HIDDEN_KEYS: Record<HiddenReason, MessageKey> = {
	onlyCharacters: 'study.types.hidden.onlyCharacters',
	noSentences: 'study.types.hidden.noSentences',
	noWriting: 'study.types.hidden.noWriting',
	noPinyin: 'study.types.hidden.noPinyin',
	notInLevels: 'study.types.hidden.notInLevels',
	nothingNow: 'study.types.hidden.nothingNow'
};
const HIDDEN_ORDER: readonly HiddenReason[] = [
	'onlyCharacters',
	'noSentences',
	'noWriting',
	'noPinyin',
	'notInLevels',
	'nothingNow'
];

/**
 * hiddenTypesText: one line per reason naming the card types left out (#289);
 * for an administrator the sentence line says where example sentences come from.
 */
export function hiddenTypesText(hidden: readonly HiddenType[], opts: { admin: boolean }): string[] {
	return HIDDEN_ORDER.flatMap((reason) => {
		const kinds = hidden
			.filter((h) => h.reason === reason)
			.map((h) => CARD_TYPES.find((type) => type.id === h.kind)?.label ?? h.kind);
		if (kinds.length === 0) return [];
		const line = t(HIDDEN_KEYS[reason], { types: formatList(kinds) });
		return [reason === 'noSentences' && opts.admin ? `${line} ${t('study.types.hidden.seed')}` : line];
	});
}
