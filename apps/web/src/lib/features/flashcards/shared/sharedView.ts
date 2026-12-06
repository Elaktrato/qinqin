// Texts of the shared-deck screens (#142) that do not belong in a component.
import { t, type MessageKey } from '#lib/i18n/index.ts';
import { CARD_TYPES } from './deckFile';
import type { MergeResult } from './sharedImport';

const LICENCE_LABELS: Record<string, string> = {
	'CC-BY-4.0': 'CC BY 4.0',
	'CC-BY-SA-4.0': 'CC BY-SA 4.0',
	'CC0-1.0': 'CC0 1.0'
};

/** licenceLabel: the licence as people write it ("CC BY 4.0"). */
export function licenceLabel(id: string): string {
	return LICENCE_LABELS[id] ?? id;
}

const KIND_LABELS: Record<string, MessageKey> = {
	reverse: 'study.cardType.reverse',
	cloze: 'study.cardType.cloze',
	listening: 'study.cardType.listening',
	dictation: 'study.cardType.dictation',
	speaking: 'study.cardType.speaking'
};

/** cardKindsText: "Words" plus the deck's extra card kinds, in kind order. */
export function cardKindsText(cardTypes: readonly string[]): string {
	const extra = CARD_TYPES.filter((k) => cardTypes.includes(k)).map((k) => t(KIND_LABELS[k]));
	return [t('flashcards.shared.kindWords'), ...extra].join(', ');
}

/** reportLines: what an import did (or an update would do), only the counts that are not zero. */
export function reportLines(m: MergeResult): string[] {
	const lines: string[] = [];
	const add = (key: MessageKey, count: number) => {
		if (count > 0) lines.push(t(key, { count }));
	};
	add('flashcards.shared.report.added', m.added.length);
	add('flashcards.shared.report.already', m.already.length);
	add('flashcards.shared.report.keptOut', m.keptOut.length);
	add('flashcards.shared.report.flagged', m.flagged.length);
	add('flashcards.shared.report.unflagged', m.unflagged.length);
	add('flashcards.shared.report.skipped', m.skipped.length);
	if (lines.length === 0) lines.push(t('flashcards.shared.report.nothing'));
	return lines;
}
