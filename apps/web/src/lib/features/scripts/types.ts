// The writing-system trainer (#204, kana #63): the shapes of the script data and of a practice question.
// The data files are in ./data (CC BY-SA 4.0, written by the project; data/ATTRIBUTION.md).

export type SystemId = 'hiragana' | 'katakana' | 'hangul' | 'cyrillic' | 'bopomofo';
export const SYSTEM_IDS: readonly SystemId[] = ['hiragana', 'katakana', 'hangul', 'cyrillic', 'bopomofo'];

/**
 * recognise: glyph to sound. recall: sound to glyph. read: a syllable or word to its sound. type: sound to typed glyph.
 * write: sound to a glyph drawn stroke by stroke on the writing pad (kana: KanjiVG stroke data, #62; Hangul: the
 * trainer's own stroke data, Korean plan K10).
 * forms: a letter in its italic form to the upright letter (Cyrillic, #711: italic т looks like m).
 */
export type Mode = 'recognise' | 'recall' | 'read' | 'type' | 'write' | 'forms';
export const MODES: readonly Mode[] = ['recognise', 'recall', 'read', 'type', 'write', 'forms'];

/**
 * The systems with stroke data to write by: the kana (the server's Japanese stroke pack) and Hangul (bundled,
 * ./hangulStrokes.ts). Cyrillic and bopomofo have none.
 */
export const WRITABLE_SYSTEMS: readonly SystemId[] = ['hiragana', 'katakana', 'hangul'];

/** canWrite says whether a system has a write mode; for the kana the server must also have the Japanese stroke pack. */
export function canWrite(system: SystemId): boolean {
	return WRITABLE_SYSTEMS.includes(system);
}

/** canForms says whether a system has letters whose italic form differs (the forms mode): Cyrillic. */
export function canForms(system: ScriptSystem): boolean {
	return system.items.some((i) => i.italic !== undefined);
}

/**
 * systemModes: the modes a system offers, in order: write only with stroke data (`writeReady`: the server has it),
 * forms only for a system with italic forms.
 */
export function systemModes(system: ScriptSystem, writeReady: boolean): Mode[] {
	return MODES.filter(
		(m) => (m !== 'write' || (canWrite(system.id) && writeReady)) && (m !== 'forms' || canForms(system))
	);
}

/**
 * Content text in the languages it was written in (`{"en": …, "de": …}`; English always). The older charts write a
 * plain string, which reads as English.
 */
export type Localised = Readonly<Record<string, string>> & { readonly en: string };

/** One letter, jamo or kana of a chart. */
export interface ScriptItem {
	/** `<system>:<glyph>`: the key of the item's progress. */
	id: string;
	glyph: string;
	/** The lower-case form of a cased letter (Cyrillic). */
	lower?: string;
	/** The romanisation shown to the learner. */
	roman: string;
	/** Every spelling of the sound (the shown one, its parts at `/`, and the alternatives): two items that share one are confusable. */
	sounds: string[];
	/** The chart group (`basic`, `dakuten`, `consonant`, …). */
	group: string;
	/** What the voice speaks (a jamo alone is spoken as a syllable). */
	sound: string;
	/** The keyboard key (Hangul 2-set, ЙЦУКЕН) that types it. */
	key?: string;
	/** The key on the phonetic Russian layout (ЯВЕРТЫ); absent where phonetic layouts disagree. */
	phonetic?: string;
	note?: Localised;
	lookalike?: boolean;
	/** How the letter's italic and handwritten form differs (Cyrillic); absent when it looks like the upright one. */
	italic?: Localised;
	/** Upright lower-case letters its italic form is mistaken for (italic т for м): the forms mode's first distractors. */
	italicLike?: string[];
}

export interface ScriptWord {
	/** The word as written (no stress mark): the key of its progress. */
	text: string;
	/** The word with its stress marked (U+0301 on the stressed vowel; Cyrillic); else the text. */
	shown: string;
	roman: string;
	/** The gloss per meaning language (content, not interface text). */
	gloss: Localised;
	/** A reading note shown after the answer (vowel reduction, a sign, devoicing). */
	note?: Localised;
	/** What the voice says: the word itself, or the characters a notation spells (bopomofo). */
	sound: string;
	/** How the word is said, in the script, where a sound change makes it differ from the spelling (Hangul: 음악 → 으막). */
	pron?: string;
	/** The reading rule the word shows (a ScriptRule id): its read question asks for `pron`. */
	rule?: string;
	/** Wrong readings of the word offered beside `pron` (the spelling read letter by letter, a near miss). */
	misread?: string[];
}

/** A syllable to read (Cyrillic hard and soft pairs: ма and мя). */
export interface ScriptSyllable {
	text: string;
	roman: string;
	/** The syllable of the other kind with the same consonant and vowel sound (мя for ма). */
	pair?: string;
}

/** A reading rule of a system (stress, vowel reduction, the signs), with words that show it. */
export interface ScriptRule {
	id: string;
	title: Localised;
	text: Localised;
	/** Example words, stressed as shown. */
	examples: string[];
}

export interface ScriptSystem {
	id: SystemId;
	language: string;
	/** The language the voice speaks the system's sounds in (bopomofo: zh-TW, Taiwan's voice, #568). */
	voice: string;
	groups: string[];
	items: ScriptItem[];
	words: ScriptWord[];
	syllables: ScriptSyllable[];
	rules: ScriptRule[];
}

/** A question of a practice round. */
export interface Question {
	mode: Mode;
	system: SystemId;
	/** The key of the item or word the answer counts for (`hiragana:あ`, `hiragana:word:ねこ`). */
	itemId: string;
	/** What is shown (a glyph, a word, or a romanisation). */
	prompt: string;
	/** What the voice speaks for the prompt, if anything. */
	speak: string | null;
	/** The choices (empty for `type`). */
	options: string[];
	/** The correct choice, or for `type` the first accepted text. */
	answer: string;
	/** Every text that counts as correct. */
	accepts: string[];
	/** The gloss shown after the answer (words), in the meaning language picked when shown. */
	gloss?: Localised;
	/** A note shown after the answer (a reading note, how an italic form differs). */
	note?: Localised;
	/** The key hint for a typing question. */
	key?: string;
	/** The key on the phonetic layout, when the system has one (null: phonetic layouts disagree for it). */
	phonetic?: string | null;
	/** How the prompt is drawn (the forms mode): in the Cyrillic serif italic or the handwriting face (#713). */
	face?: 'italic' | 'hand';
	/** The choices are written in the script (a word's pronunciation in brackets), not a romanisation. */
	scriptChoices?: boolean;
}
