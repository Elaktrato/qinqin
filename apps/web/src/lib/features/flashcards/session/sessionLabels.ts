// The study session's labels, read once at setup: the grades, the sentence tiers, the key line of each kind and the
// practice tag; and the deck and level tags of a card (#286). Split out of sessionController.svelte.ts (#477).
import { t } from '#lib/i18n/index.ts';
import { shortScheme } from '#lib/entry/badgeText.ts';
import type { FlowItem } from '#lib/features/flashcards/session/cardFlow.ts';
import type { ReviewGrade, StudyCardKind } from '#lib/studycore/types.ts';
import type { SaladTier } from '#lib/exercises/wordSalad.ts';
import type { StudySessionController } from './sessionController.svelte.ts';
import type { StudySessionConfig } from '#lib/features/flashcards/session/session.ts';

export interface SessionLabels {
	gradeNames: Record<ReviewGrade, string>;
	tierLabels: Record<SaladTier, string>;
	keyHints: Record<StudyCardKind, string>;
}

/** sessionLabels: the labels of the grades, the sentence tiers and the key line of each kind. */
export function sessionLabels(): SessionLabels {
	return {
		gradeNames: {
			1: t('study.grade.again'),
			2: t('study.grade.hard'),
			3: t('study.grade.good'),
			4: t('study.grade.easy')
		},
		tierLabels: {
			0: t('study.session.tier0'),
			1: t('study.session.tier1'),
			2: t('study.session.tier2')
		},
		// The key map per kind, shown under the grade buttons.
		keyHints: {
			vocab: t('study.session.keys.vocab'),
			sentence: t('study.session.keys.sentence'),
			writing: t('study.session.keys.writing'),
			tone: t('study.session.keys.tone'),
			reverse: t('study.session.keys.reverse'),
			cloze: t('study.session.keys.cloze'),
			read: t('study.session.keys.read'),
			listening: t('study.session.keys.listening'),
			dictation: t('study.session.keys.dictation'),
			speaking: t('study.session.keys.speaking')
		}
	};
}

/** practiceLabelOf: the tag of a focus (#76) or practice session (#303); null for an ordinary one. */
export function practiceLabelOf(practice: StudySessionConfig['practice'] | null): string | null {
	return practice === null || practice === undefined
		? null
		: practice.type === 'focus'
			? t('study.focus.tag')
			: practice.type === 'ahead'
				? t('study.practice.ahead')
				: t('study.practice.cram');
}

/** The card's first deck (General for general) and its level ("JLPT kanji N5"), each a tag on the face (#286). */
export function deckAndLevel(c: StudySessionController, item: FlowItem): { deck: string | null; level: string | null } {
	const deckId = (item.card?.deckIds ?? item.deckIds ?? [])[0];
	const deck =
		deckId === undefined
			? ''
			: deckId === 'general'
				? t('flashcards.deck.general')
				: (c.deckNames.get(deckId) ?? '');
	const entry = c.entries[item.entryId];
	const badge = entry?.badges?.[0];
	const level =
		c.sessionLevel ||
		(badge === undefined
			? ''
			: t('study.session.levelName', { scheme: shortScheme(badge.schemeName), level: badge.levelName }));
	return { deck: deck || null, level: level || null };
}
