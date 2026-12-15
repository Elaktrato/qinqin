// Pure helpers of the Anki import screen (#60): the field choices, the sample word and the deck choices.
import { t } from '#lib/i18n/index.ts';
import type { AnkiMapping, AnkiNoteType } from '#lib/api/ankiImport.ts';
import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';

/** The written-form and reading choices of a note type: every field by its position. */
export function mappingOptions(fields: readonly string[]): { written: { value: string; label: string }[] } {
	return {
		written: fields.map((name, i) => ({
			value: String(i),
			label: name.trim() === '' ? t('flashcards.anki.field', { n: i + 1 }) : name
		}))
	};
}

const CLOZE = /\{\{c1::(.*?)(?:::.*?)?\}\}/s;
const MAX_SAMPLE = 40;

/** sampleWord is the mapped word of the first sample note (a cloze type: its c1 text), cut at 40 characters. */
export function sampleWord(nt: Pick<AnkiNoteType, 'cloze' | 'samples'>, mapping: AnkiMapping): string {
	let word = nt.samples[0]?.[mapping.written] ?? '';
	if (nt.cloze) word = CLOZE.exec(word)?.[1] ?? '';
	const chars = [...word.trim()];
	return chars.length > MAX_SAMPLE ? chars.slice(0, MAX_SAMPLE).join('') + '…' : chars.join('');
}

/** The deck choices: Anki's own decks, General, then the learner's decks. */
export function ankiDeckOptions(decks: readonly { id: string; name: string }[]): { value: string; label: string }[] {
	return [
		{ value: 'anki', label: t('flashcards.anki.ankiDecks') },
		{ value: GENERAL_DECK_ID, label: 'General' },
		...decks.map((d) => ({ value: d.id, label: d.name }))
	];
}
