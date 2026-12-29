// The words of the practice exams' sections and question types, as literal catalogue keys (the catalogue check finds
// every key used); a type a newer pack names shows its id.

import { t, type MessageKey } from '#lib/i18n/index.ts';
import type { Scoring, Section } from './pack';
import type { ExamMode } from './exam';
import type { ExamScore } from './report';

const SECTION_KEYS: Readonly<Record<Section, MessageKey>> = {
	vocab: 'practice.exam.section.vocab',
	grammar: 'practice.exam.section.grammar',
	reading: 'practice.exam.section.reading',
	writing: 'practice.exam.section.writing'
};

const TYPE_KEYS: Readonly<Record<string, MessageKey>> = {
	'kanji-reading': 'practice.exam.type.kanjiReading',
	orthography: 'practice.exam.type.orthography',
	'word-formation': 'practice.exam.type.wordFormation',
	context: 'practice.exam.type.context',
	paraphrase: 'practice.exam.type.paraphrase',
	usage: 'practice.exam.type.usage',
	'grammar-form': 'practice.exam.type.grammarForm',
	'sentence-order': 'practice.exam.type.sentenceOrder',
	'text-grammar': 'practice.exam.type.textGrammar',
	'short-text': 'practice.exam.type.shortText',
	'medium-text': 'practice.exam.type.mediumText',
	'long-text': 'practice.exam.type.longText',
	'compare-texts': 'practice.exam.type.compareTexts',
	'opinion-text': 'practice.exam.type.opinionText',
	'info-search': 'practice.exam.type.infoSearch',
	'match-reply': 'practice.exam.type.matchReply',
	'word-bank': 'practice.exam.type.wordBank',
	'passage-sentences': 'practice.exam.type.passageSentences',
	cloze: 'practice.exam.type.cloze',
	'paragraph-order': 'practice.exam.type.paragraphOrder',
	'match-texts': 'practice.exam.type.matchTexts',
	'write-character': 'practice.exam.type.writeCharacter',
	topic: 'practice.exam.type.topic',
	blank: 'practice.exam.type.blank',
	'similar-meaning': 'practice.exam.type.similarMeaning',
	'main-idea': 'practice.exam.type.mainIdea',
	'sentence-sequence': 'practice.exam.type.sentenceSequence',
	'insert-sentence': 'practice.exam.type.insertSentence',
	headline: 'practice.exam.type.headline',
	'cloze-long': 'practice.exam.type.clozeLong'
};

export const sectionLabel = (s: Section): string => t(SECTION_KEYS[s]);

export const typeLabel = (type: string): string => (Object.hasOwn(TYPE_KEYS, type) ? t(TYPE_KEYS[type]) : type);

/** The level's place from the easiest: JLPT counts down (N5 first), HSK, TOPIK and CEFR count up. */
export function levelRank(level: string): number {
	const l = level.toLowerCase();
	const jlpt = /^n(\d)$/.exec(l);
	if (jlpt) return 10 - Number(jlpt[1]);
	const cefr = /^([abc])([12])$/.exec(l);
	if (cefr) return (cefr[1].charCodeAt(0) - 96) * 2 + Number(cefr[2]);
	const n = /(\d+)/.exec(l);
	return n ? Number(n[1]) : 0;
}

/** The level as the paper names it: "n1" is N1, "hsk3" is HSK 3, "topik1" is TOPIK I. */
export const levelLabel = (level: string): string =>
	level
		.toUpperCase()
		.replace(/^HSK(\d)/, 'HSK $1')
		.replace(/^(TOPIK)([12])$/, (_, name: string, n: string) => `${name} ${ROMAN[Number(n)]}`);

/** TOPIK names its two papers with Roman numerals. */
const ROMAN = ['', 'I', 'II'];

/** How a paper marks its choices: 1–4 as on the JLPT, A–G as on the HSK, a–g as on German CEFR exams, ①–④ as on the TOPIK. */
export type ChoiceStyle = 'digits' | 'upper' | 'lower' | 'circled';

/** choiceStyle: the choice marks of a paper scored so. */
export const choiceStyle = (scoring: Scoring): ChoiceStyle =>
	scoring === 'hsk' ? 'upper' : scoring === 'cefr' ? 'lower' : scoring === 'topik' ? 'circled' : 'digits';

/** The mark of choice (or bank option) i, from 0 (a bank has up to 7 options). */
export function choiceMark(i: number, style: ChoiceStyle): string {
	if (style === 'upper') return String.fromCharCode(65 + i);
	if (style === 'lower') return String.fromCharCode(97 + i);
	// ① is U+2460; the circled numbers run on to ⑳.
	if (style === 'circled' && i < 20) return String.fromCharCode(0x2460 + i);
	return String(i + 1);
}

/** A report's score in a list: "52 / 120 · likely pass", or for TOPIK "75 / 100 · level 2". */
export function scoreValue(s: ExamScore): string {
	const score = { score: s.total, max: s.max };
	if (s.scoring === 'topik' && s.topikLevel !== null)
		return t('practice.exam.score.valueLevel', { ...score, level: s.topikLevel });
	return t(s.passed && s.scoring !== 'topik' ? 'practice.exam.score.valuePass' : 'practice.exam.score.value', score);
}

/** "N1 full exam", "N1 short exam", "N1 reading". */
export function examTitle(level: string, mode: ExamMode, part?: Section): string {
	const l = levelLabel(level);
	if (mode === 'part' && part !== undefined)
		return t('practice.exam.name.part', { level: l, part: sectionLabel(part) });
	return t(mode === 'short' ? 'practice.exam.name.short' : 'practice.exam.name.full', { level: l });
}

/** The interface speaks the pack's language (zh-Hans for a zh pack): its own instructions need no translation. */
export function speaksPackLanguage(uiLanguage: string, packLanguage: string): boolean {
	return uiLanguage.split('-')[0] === packLanguage;
}

/** The instruction of a type in the interface language when the pack has it and the learner asked, else the pack's. */
export function instructionOf(
	instruction: Readonly<Record<string, string>>,
	packLanguage: string,
	uiLanguage: string,
	translated: boolean
): { text: string; lang: string } {
	if (speaksPackLanguage(uiLanguage, packLanguage)) translated = false;
	if (translated && instruction[uiLanguage]) return { text: instruction[uiLanguage], lang: uiLanguage };
	if (translated && instruction.en) return { text: instruction.en, lang: 'en' };
	const own = instruction[packLanguage] ?? Object.values(instruction)[0] ?? '';
	return { text: own, lang: packLanguage };
}
