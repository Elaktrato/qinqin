#!/usr/bin/env node
// Build and validate the zh-grammar pack: merge the per-level authored
// fragments under plugins/data/zh-grammar/authored into the shipped
// lessons.json and a reviewable COVERAGE.md; the optional
// authored/diagrams.json adds grammar diagrams to examples (#276).
//
// Usage:
//
//   node scripts/build-grammar-pack.mjs [--pack zh|ja|de|de-en|ru|ru-de|pt|pt-de|es|es-de|ko|ko-de|ms|lt|en-de|en-hr|it|it-de|fr|fr-de] [--check] [--complete]
//       [--authored <dir>] [--out <dir>]
//
// --pack picks the pack (default zh: plugins/data/zh-grammar; ja:
// plugins/data/ja-grammar; de: plugins/data/de-grammar-hr, German explained
// in Croatian; de-en: plugins/data/de-grammar-en, the same lessons explained
// in English, built after de-grammar-hr; ru: plugins/data/ru-grammar, Russian explained in English;
// ru-de: plugins/data/ru-grammar-de, Russian explained in German, the same
// lessons as ru-grammar, built first; pt: plugins/data/pt-grammar, European
// Portuguese explained in English; pt-de: plugins/data/pt-grammar-de, the same
// lessons explained in German, built after pt-grammar; ko: plugins/data/ko-grammar, Korean explained in English;
// ko-de: plugins/data/ko-grammar-de, the same lessons explained in German, built after ko-grammar; ms:
// plugins/data/ms-grammar, Malay explained in English; lt: plugins/data/lt-grammar, Lithuanian explained in English; en-de:
// plugins/data/en-grammar-de, British English explained in German, with a sounds level and
// the British IPA; en-hr: plugins/data/en-grammar-hr, the same lessons explained in
// Croatian, built after en-grammar-de; it: plugins/data/it-grammar, Italian explained in English; it-de:
// plugins/data/it-grammar-de, the same lessons explained in German, built after it-grammar; fr:
// plugins/data/fr-grammar, French explained in English; fr-de: plugins/data/fr-grammar-de, the same lessons explained
// in German, built after fr-grammar; or the directory of a twin, ru-grammar-hr, that explains another pack's lessons in
// one more language and is described by its authored/twin.json: scripts/grammar-twins.mjs). Defaults: --authored <pack dir>/authored and
// --out <pack dir>. --check validates and writes nothing; --complete
// additionally requires every level's fragment, every row 1..level.rows to
// appear at least once, and the pack's total lesson range.
import { mkdir, readdir, readFile, writeFile } from 'node:fs/promises';
import { readFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { twinPack } from './grammar-twins.mjs';

export class PackError extends Error {}

function fail(message) {
	throw new PackError(message);
}

// The Chinese pack's seven levels in difficulty order. The row counts are the
// corrected, binding syllabus row counts (the original plan under-counted
// HSK 1 by 数词, 连接词语或短语 and 叹词, and HSK 2 by one row; HSK 3–7–9
// follow the outline's 细目 rows, with HSK 4's long 连接分句或句子 list
// counted as two rows). A level's
// `rows` is a floor: a fragment may author rows above it (the syllabus may
// have more), and --complete requires rows 1..rows but allows extras.
export const LEVELS = [
	{ id: 'hsk-1', name: 'Level 1 · First sentences', schemeLevel: 'HSK 1', rows: 48 },
	{ id: 'hsk-2', name: 'Level 2 · Everyday basics', schemeLevel: 'HSK 2', rows: 61 },
	{ id: 'hsk-3', name: 'Level 3 · Getting around', schemeLevel: 'HSK 3', rows: 57 },
	{ id: 'hsk-4', name: 'Level 4 · Connected speech', schemeLevel: 'HSK 4', rows: 46 },
	{ id: 'hsk-5', name: 'Level 5 · Nuance and attitude', schemeLevel: 'HSK 5', rows: 39 },
	{ id: 'hsk-6', name: 'Level 6 · Formal ground', schemeLevel: 'HSK 6', rows: 31 },
	{ id: 'hsk-7-9', name: 'Level 7 · Mastery', schemeLevel: 'HSK 7–9', rows: 40 }
];

// The Japanese pack's five levels. A level's `rows` is the number of points
// qinqin's own selection gives it (docs/superpowers/specs/
// 2026-11-21-ja-grammar-pack-design.md); like the HSK rows it is a floor.
export const JA_LEVELS = [
	{ id: 'n5', name: 'Level N5 · First sentences', schemeLevel: 'N5', rows: 40 },
	{ id: 'n4', name: 'Level N4 · Everyday Japanese', schemeLevel: 'N4', rows: 46 },
	{ id: 'n3', name: 'Level N3 · Connected speech', schemeLevel: 'N3', rows: 57 },
	{ id: 'n2', name: 'Level N2 · Nuance and attitude', schemeLevel: 'N2', rows: 55 },
	{ id: 'n1', name: 'Level N1 · Mastery', schemeLevel: 'N1', rows: 60 }
];

// The German pack's four levels (German explained in Croatian). The CEFR
// levels are a scale, not a grammar list: the points per level and their
// order are qinqin's own. No German levels pack exists, so the levels carry
// no badge (scheme null).
export const DE_LEVELS = [
	{ id: 'a1', name: 'Razina A1 · Prve rečenice', schemeLevel: 'A1', rows: 32 },
	{ id: 'a2', name: 'Razina A2 · Svakodnevni njemački', schemeLevel: 'A2', rows: 30 },
	{ id: 'b1', name: 'Razina B1 · Povezani govor', schemeLevel: 'B1', rows: 26 },
	{ id: 'b2', name: 'Razina B2 · Nijanse i stil', schemeLevel: 'B2', rows: 21 }
];
// The same levels for the German pack explained in English (de-grammar-en), which teaches the lessons of
// de-grammar-hr under the same ids.
export const DE_EN_LEVELS = [
	{ id: 'a1', name: 'Level A1 · First sentences', schemeLevel: 'A1', rows: 32 },
	{ id: 'a2', name: 'Level A2 · Everyday German', schemeLevel: 'A2', rows: 30 },
	{ id: 'b1', name: 'Level B1 · Connected speech', schemeLevel: 'B1', rows: 26 },
	{ id: 'b2', name: 'Level B2 · Nuance and style', schemeLevel: 'B2', rows: 21 }
];

// The Russian packs' levels (#714): the same ids in both explanation languages, as both packs teach the same
// lessons. Like the German CEFR levels they are estimates, and no
// Russian levels pack gives them a badge yet (scheme null).
export const RU_LEVELS = [
	{ id: 'a1', name: 'Level A1 · First steps', schemeLevel: 'A1', rows: 31 },
	{ id: 'a2', name: 'Level A2 · Everyday Russian', schemeLevel: 'A2', rows: 30 },
	{ id: 'b1', name: 'Level B1 · Connected speech', schemeLevel: 'B1', rows: 30 }
];
export const RU_DE_LEVELS = [
	{ id: 'a1', name: 'Stufe A1 · Erste Schritte', schemeLevel: 'A1', rows: 31 },
	{ id: 'a2', name: 'Stufe A2 · Russisch im Alltag', schemeLevel: 'A2', rows: 30 },
	{ id: 'b1', name: 'Stufe B1 · Zusammenhängend sprechen', schemeLevel: 'B1', rows: 30 }
];

// The European Portuguese packs' levels (#740): the same ids in both explanation languages; estimates, without a
// badge (no Portuguese levels pack names them). The first, sounds (#738), holds the sounds-and-spelling lessons that
// open the course.
export const PT_LEVELS = [
	{ id: 'sounds', name: 'Sounds and spelling', schemeLevel: '', rows: 12 },
	{ id: 'a1', name: 'Level A1 · First sentences', schemeLevel: 'A1', rows: 32 },
	{ id: 'a2', name: 'Level A2 · Everyday Portuguese', schemeLevel: 'A2', rows: 31 },
	{ id: 'b1', name: 'Level B1 · Connected speech', schemeLevel: 'B1', rows: 28 }
];
export const PT_DE_LEVELS = [
	{ id: 'sounds', name: 'Laute und Schreibung', schemeLevel: '', rows: 12 },
	{ id: 'a1', name: 'Stufe A1 · Erste Sätze', schemeLevel: 'A1', rows: 32 },
	{ id: 'a2', name: 'Stufe A2 · Portugiesisch im Alltag', schemeLevel: 'A2', rows: 31 },
	{ id: 'b1', name: 'Stufe B1 · Zusammenhängend sprechen', schemeLevel: 'B1', rows: 28 }
];

// The Korean packs' levels (#209, Korean plan K14): the same ids in both explanation languages. qinqin's own
// selection, beginner to intermediate; no badge (TOPIK publishes no open grammar list, and the krdict levels are
// word levels).
export const KO_LEVELS = [
	{ id: 'level-1', name: 'Level 1 · First sentences', schemeLevel: '', rows: 25 },
	{ id: 'level-2', name: 'Level 2 · Everyday Korean', schemeLevel: '', rows: 25 },
	{ id: 'level-3', name: 'Level 3 · Connected speech', schemeLevel: '', rows: 25 },
	{ id: 'level-4', name: 'Level 4 · Nuance and reported speech', schemeLevel: '', rows: 25 }
];
export const KO_DE_LEVELS = [
	{ id: 'level-1', name: 'Stufe 1 · Erste Sätze', schemeLevel: '', rows: 25 },
	{ id: 'level-2', name: 'Stufe 2 · Koreanisch im Alltag', schemeLevel: '', rows: 25 },
	{ id: 'level-3', name: 'Stufe 3 · Zusammenhängend sprechen', schemeLevel: '', rows: 25 },
	{ id: 'level-4', name: 'Stufe 4 · Nuancen und indirekte Rede', schemeLevel: '', rows: 25 }
];
// The Spanish packs' levels (#207, Spanish plan S5): the same ids in both explanation languages; estimates, without a
// badge (es-levels names words, not grammar). The first, sounds, holds the sounds-and-spelling lessons of Spain's
// Spanish.
export const ES_LEVELS = [
	{ id: 'sounds', name: 'Sounds and spelling', schemeLevel: '', rows: 11 },
	{ id: 'a1', name: 'Level A1 · First sentences', schemeLevel: 'A1', rows: 33 },
	{ id: 'a2', name: 'Level A2 · Everyday Spanish', schemeLevel: 'A2', rows: 30 },
	{ id: 'b1', name: 'Level B1 · Connected speech', schemeLevel: 'B1', rows: 28 }
];
export const IT_LEVELS = [
	{ id: 'sounds', name: 'Sounds and spelling', schemeLevel: '', rows: 9 },
	{ id: 'a1', name: 'Level A1 · First sentences', schemeLevel: 'A1', rows: 33 },
	{ id: 'a2', name: 'Level A2 · Everyday Italian', schemeLevel: 'A2', rows: 30 },
	{ id: 'b1', name: 'Level B1 · Connected speech', schemeLevel: 'B1', rows: 28 }
];
export const IT_DE_LEVELS = [
	{ id: 'sounds', name: 'Laute und Schreibung', schemeLevel: '', rows: 9 },
	{ id: 'a1', name: 'Stufe A1 · Erste Sätze', schemeLevel: 'A1', rows: 33 },
	{ id: 'a2', name: 'Stufe A2 · Italienisch im Alltag', schemeLevel: 'A2', rows: 30 },
	{ id: 'b1', name: 'Stufe B1 · Zusammenhängend sprechen', schemeLevel: 'B1', rows: 28 }
];
export const FR_LEVELS = [
	{ id: 'sounds', name: 'Sounds and spelling', schemeLevel: '', rows: 10 },
	{ id: 'a1', name: 'Level A1 · First sentences', schemeLevel: 'A1', rows: 33 },
	{ id: 'a2', name: 'Level A2 · Everyday French', schemeLevel: 'A2', rows: 30 },
	{ id: 'b1', name: 'Level B1 · Connected speech', schemeLevel: 'B1', rows: 28 }
];
export const FR_DE_LEVELS = [
	{ id: 'sounds', name: 'Laute und Schreibung', schemeLevel: '', rows: 10 },
	{ id: 'a1', name: 'Stufe A1 · Erste Sätze', schemeLevel: 'A1', rows: 33 },
	{ id: 'a2', name: 'Stufe A2 · Französisch im Alltag', schemeLevel: 'A2', rows: 30 },
	{ id: 'b1', name: 'Stufe B1 · Zusammenhängend sprechen', schemeLevel: 'B1', rows: 28 }
];
export const ES_DE_LEVELS = [
	{ id: 'sounds', name: 'Laute und Schreibung', schemeLevel: '', rows: 11 },
	{ id: 'a1', name: 'Stufe A1 · Erste Sätze', schemeLevel: 'A1', rows: 33 },
	{ id: 'a2', name: 'Stufe A2 · Spanisch im Alltag', schemeLevel: 'A2', rows: 30 },
	{ id: 'b1', name: 'Stufe B1 · Zusammenhängend sprechen', schemeLevel: 'B1', rows: 28 }
];

// The English packs' levels (E5): estimates, without a badge. The first,
// sounds, holds the pronunciation lessons. en-grammar-de explains them in German, en-grammar-hr in Croatian, under the
// same lesson ids and with the same English examples.
export const EN_DE_LEVELS = [
	{ id: 'sounds', name: 'Laute und Aussprache', schemeLevel: '', rows: 7 },
	{ id: 'a1', name: 'Stufe A1 · Erste Sätze', schemeLevel: 'A1', rows: 31 },
	{ id: 'a2', name: 'Stufe A2 · Englisch im Alltag', schemeLevel: 'A2', rows: 30 },
	{ id: 'b1', name: 'Stufe B1 · Zusammenhängend sprechen', schemeLevel: 'B1', rows: 27 },
	{ id: 'b2', name: 'Stufe B2 · Feinheiten', schemeLevel: 'B2', rows: 18 }
];
export const EN_HR_LEVELS = [
	{ id: 'sounds', name: 'Glasovi i izgovor', schemeLevel: '', rows: 7 },
	{ id: 'a1', name: 'Razina A1 · Prve rečenice', schemeLevel: 'A1', rows: 31 },
	{ id: 'a2', name: 'Razina A2 · Engleski u svakodnevici', schemeLevel: 'A2', rows: 30 },
	{ id: 'b1', name: 'Razina B1 · Povezani govor', schemeLevel: 'B1', rows: 27 },
	{ id: 'b2', name: 'Razina B2 · Nijanse', schemeLevel: 'B2', rows: 18 }
];

const ZH_SOURCE =
	'Topic coverage follows the grammar outline (语法大纲) of the 《HSK 考试大纲》 / Syllabus for the\n' +
	'Chinese Proficiency Test, CLEC/CTI, 2025-11 (effective 2026-07). The outline is used as a topic\n' +
	'index only: the lesson grouping and order, explanations, examples and exercises are qinqin\u2019s own,\n' +
	'and no syllabus text is reproduced. The syllabus grants no reuse licence.';

const JA_SOURCE =
	'The JLPT publishes no grammar list. The selection and order of grammar points per level are\n' +
	'qinqin\u2019s own (docs/superpowers/specs/2026-11-21-ja-grammar-pack-design.md), not taken from JLPT\n' +
	'preparation books or other published lists; the levels are estimates. Explanations, examples and\n' +
	'exercises are qinqin\u2019s own.';

const DE_SOURCE =
	'German grammar explained in Croatian, for Croatian speakers. The CEFR (Common European Framework of\n' +
	'Reference) describes what a learner can do, not which grammar to teach: the selection and order of\n' +
	'grammar points per level are qinqin\u2019s own, and the levels are estimates. Explanations, examples,\n' +
	'translations and exercises were written by an AI model (Claude, Anthropic) and checked by AI reviewers;\n' +
	'no native speaker or teacher has reviewed them yet.';

const DE_EN_SOURCE =
	'German grammar explained in English, for English speakers: the lessons of de-grammar-hr under the same ids.\n' +
	'The CEFR (Common European Framework of Reference) describes what a learner can do, not which grammar to\n' +
	'teach: the selection and order of grammar points per level are qinqin\u2019s own, and the levels are\n' +
	'estimates. Explanations, examples, translations and exercises were written by an AI model (Claude,\n' +
	'Anthropic) and reviewed by agents acting as teachers of German; no person has reviewed them yet.';

const RU_SOURCE_TAIL =
	'The CEFR (Common European Framework of Reference) describes what a learner can do, not which grammar to\n' +
	'teach, and no ТРКИ (TORFL) text is reproduced: the selection and order of grammar points per level are\n' +
	'qinqin\u2019s own, and the levels are estimates. Explanations, examples, stress marks, translations and\n' +
	'exercises were written by an AI model (Claude, Anthropic) and reviewed by agents acting as native-speaker\n' +
	'teachers, not yet by a person (REVIEW.md).';
const RU_SOURCE = 'Russian grammar explained in English. ' + RU_SOURCE_TAIL;
const RU_DE_SOURCE = 'Russian grammar explained in German, for German speakers. ' + RU_SOURCE_TAIL;

// The Malay pack's levels (#210): estimates, without a badge (ms-levels names A1–B2 words, not grammar). The first,
// sounds, holds the sounds-and-spelling lessons that open the course.
export const MS_LEVELS = [
	{ id: 'sounds', name: 'Sounds and spelling', schemeLevel: '', rows: 6 },
	{ id: 'a1', name: 'Level A1 · First sentences', schemeLevel: 'A1', rows: 28 },
	{ id: 'a2', name: 'Level A2 · Everyday Malay', schemeLevel: 'A2', rows: 26 },
	{ id: 'b1', name: 'Level B1 · Connected speech', schemeLevel: 'B1', rows: 22 }
];

// The Lithuanian pack's levels (#206): estimates, without a badge (lt-levels names A1–B2 words, not grammar). The
// first, sounds, holds the letters and stress lessons that open the course.
export const LT_LEVELS = [
	{ id: 'sounds', name: 'Sounds and spelling', schemeLevel: '', rows: 2 },
	{ id: 'a1', name: 'Level A1 · First steps', schemeLevel: 'A1', rows: 29 },
	{ id: 'a2', name: 'Level A2 · Everyday Lithuanian', schemeLevel: 'A2', rows: 30 },
	{ id: 'b1', name: 'Level B1 · Connected speech', schemeLevel: 'B1', rows: 27 }
];

const LT_SOURCE =
	'Lithuanian grammar explained in English. The language taught is Standard Lithuanian (bendrinė kalba). The CEFR\n' +
	'describes what a learner can do, not which grammar to teach: the selection and order of grammar points per level\n' +
	'are qinqin\u2019s own, and the levels are estimates. Explanations, examples, translations and exercises were\n' +
	'written by an AI model (Claude, Anthropic) and reviewed by agents acting as native-speaker teachers, not yet by a\n' +
	'person (REVIEW.md).';

const MS_SOURCE =
	'Malay grammar explained in English. The variety taught is Standard Malay of Malaysia (bahasa Melayu) in Rumi\n' +
	'(Latin) script; Indonesian forms are named as Indonesian, never taught as the norm. The CEFR describes what a\n' +
	'learner can do, not which grammar to teach, and no Dewan Bahasa dan Pustaka text is reproduced: the selection\n' +
	'and order of grammar points per level are qinqin\u2019s own, and the levels are estimates. Explanations, examples,\n' +
	'IPA, translations and exercises were written by an AI model (Claude, Anthropic) and reviewed by agents acting as\n' +
	'native-speaker teachers, not yet by a person (REVIEW.md).';

const PT_SOURCE_TAIL =
	'The variety taught is European Portuguese (Portugal), in the spelling of the 1990 agreement as Portugal applies\n' +
	'it; Brazilian forms are named as Brazilian, never taught as the norm. The CEFR describes what a learner can do,\n' +
	'not which grammar to teach, and no Camões or QuaREPE text is reproduced: the selection and order of grammar\n' +
	'points per level are qinqin\u2019s own, and the levels are estimates. Explanations, examples, IPA, translations\n' +
	'and exercises were written by an AI model (Claude, Anthropic) and reviewed by agents acting as native-speaker\n' +
	'teachers, not yet by a person (REVIEW.md).';
const PT_SOURCE = 'European Portuguese grammar explained in English. ' + PT_SOURCE_TAIL;
const ES_SOURCE_TAIL =
	'The variety taught is the Spanish of Spain (Castilian: vosotros, the pretérito perfecto as Spain uses it, the\n' +
	'distinción of c/z and s); Latin American forms are named as Latin American, never taught as the norm. The CEFR\n' +
	'describes what a learner can do, not which grammar to teach, and no Instituto Cervantes text is reproduced: the\n' +
	'selection and order of grammar points per level are qinqin\u2019s own, and the levels are estimates. Explanations,\n' +
	'examples, IPA, translations and exercises were written by an AI model (Claude, Anthropic) and reviewed by agents\n' +
	'acting as native-speaker teachers, not yet by a person (REVIEW.md).';
const ES_SOURCE = 'Spanish grammar (Spain) explained in English. ' + ES_SOURCE_TAIL;
const ES_DE_SOURCE = 'Spanish grammar (Spain) explained in German, for German speakers. ' + ES_SOURCE_TAIL;
const IT_SOURCE_TAIL =
	'The Italian taught is standard Italian (italiano standard, the pronunciation of the neo-standard with open and\n' +
	'closed e and o); regional forms are named as regional, never taught as the norm. The CEFR describes what a learner\n' +
	'can do, not which grammar to teach, and no CILS, CELI or PLIDA text is reproduced: the selection and order of\n' +
	'grammar points per level are qinqin\u2019s own, and the levels are estimates. Explanations, examples, IPA,\n' +
	'translations and exercises were written by an AI model (Claude, Anthropic) and reviewed by agents acting as\n' +
	'native-speaker teachers, not yet by a person (REVIEW.md).';
const IT_SOURCE = 'Italian grammar explained in English. ' + IT_SOURCE_TAIL;
const IT_DE_SOURCE = 'Italian grammar explained in German, for German speakers. ' + IT_SOURCE_TAIL;
const FR_SOURCE_TAIL =
	'The French taught is the French of France (standard pronunciation, the spelling most French texts use, with the\n' +
	'1990 corrections accepted but not required); regional forms (such as the Belgian and Swiss septante) are named as\n' +
	'regional, never taught as the norm. The CEFR describes what a learner can do, not which grammar to teach, and no DELF, DALF or\n' +
	'France Education International text is reproduced: the selection and order of grammar points per level are\n' +
	'qinqin\u2019s own, and the levels are estimates. Explanations, examples, IPA, translations and exercises were\n' +
	'written by an AI model (Claude, Anthropic) and reviewed by agents acting as native-speaker teachers, not yet by a\n' +
	'person (REVIEW.md).';
const FR_SOURCE = 'French grammar explained in English. ' + FR_SOURCE_TAIL;
const FR_DE_SOURCE = 'French grammar explained in German, for German speakers. ' + FR_SOURCE_TAIL;
const PT_DE_SOURCE = 'European Portuguese grammar explained in German, for German speakers. ' + PT_SOURCE_TAIL;

const KO_SOURCE_TAIL =
	'The Korean taught is the standard language of South Korea (표준어), examples in the polite 해요체 unless a lesson\n' +
	'teaches another speech level. No TOPIK material or published grammar list is reproduced: the selection and order of\n' +
	'grammar points per level are qinqin\u2019s own, and the levels are estimates. Explanations, examples, pronunciations,\n' +
	'translations and exercises were written by an AI model (Claude, Anthropic); see REVIEW.md for the review state.';
const KO_SOURCE = 'Korean grammar explained in English. ' + KO_SOURCE_TAIL;
const KO_DE_SOURCE = 'Korean grammar explained in German, for German speakers. ' + KO_SOURCE_TAIL;

const EN_SOURCE_TAIL =
	'The English taught is British English (Standard Southern British pronunciation as the dictionary writes it in IPA,\n' +
	'British spelling and usage); American forms are named as American, never taught as the norm. The CEFR describes\n' +
	'what a learner can do, not which grammar to teach, and no Cambridge or British Council material is reproduced:\n' +
	'the selection and order of grammar points per level are qinqin\u2019s own, and the levels are estimates.\n' +
	'Explanations, examples, IPA, translations and exercises were written by an AI model (Claude, Anthropic) and\n' +
	'reviewed by agents acting as teachers of English, not yet by a person (REVIEW.md).';
const EN_DE_SOURCE = 'English grammar explained in German, for German speakers. ' + EN_SOURCE_TAIL;
const EN_HR_SOURCE = 'English grammar explained in Croatian, for Croatian speakers: the lessons of en-grammar-de under the same ids. ' + EN_SOURCE_TAIL;

// PACKS describes each grammar pack the script builds: its directory, its
// levels, the level scheme its badges use (null: no badge), its COVERAGE.md
// heading and source paragraph, the lesson range --complete requires,
// whether examples carry a reading (readings) and whether a focus must be
// whole words (latin: a space-separated script, where a focus cut out of a
// word would make a cloze that gives the answer away). The Russian packs
// add: stress (the reading is the text with a stress mark, U+0301, after the
// stressed vowel of every word of two or more vowels, checked by
// checkStress, and no stress mark in a focus, distractor or key word),
// freeOrder (every example sets noOrder: Russian word order is free, so a
// word-order exercise would reject correct sentences) and twin (the pack
// that teaches the same lessons in another explanation language: every
// lesson id must be one of its lessons). The Portuguese packs add: ipa (a
// reading is optional and, when given, is the pt-PT pronunciation in IPA
// between slashes, checked by checkIpa) and statedOrder (every example states
// noOrder, true when the sentence has a second correct word order, so the
// review decides each word-order exercise) and soundsLevel (#738: the level
// of the pronunciation lessons; each is tagged pronunciation and every example
// has its IPA, and no lesson of another level carries that tag). The Malay pack
// takes the same members, with ipaCheck (its own IPA symbols, checkMsIpa). The Lithuanian pack takes statedOrder and
// soundsLevel (its two sounds lessons have no IPA, as the pack has no readings) and adds accents (#206: no acute, grave or tilde in an example's text, a distractor, a key word or a pattern line,
// since Lithuanian is written without them; it has no readings). The English packs (E5) take the Malay members with
// ipaCheck checkEnIpa (the British IPA of the en-words dictionary) and latin; en-hr adds twin and sameExamples (its
// lessons keep en-grammar-de's level, tags, key words and examples, all but the translation and the review metadata). Any pack's
// lesson may carry topic tags (the contract's lowercase ids). The Korean packs add pron (a reading is optional and,
// when given, is the sentence's standard pronunciation in Hangul where it differs from the spelling, checked by
// checkPron) and use freeOrder (Korean word order before the verb is free). The twins do not name each other
// as sameAs: the Grammar page shows a lesson whose sameAs names a row of
// the same level only inside that row, which would hide the German pack.
export const PACKS = {
	zh: {
		dir: 'zh-grammar',
		levels: LEVELS,
		scheme: 'hsk-words',
		heading: '# Chinese grammar — HSK coverage',
		source: ZH_SOURCE,
		rowColumn: 'Syllabus row (qinqin\u2019s words)',
		minLessons: 300,
		maxLessons: 500,
		readings: true,
		latin: false
	},
	ja: {
		dir: 'ja-grammar',
		levels: JA_LEVELS,
		scheme: 'jlpt-kanji',
		heading: '# Japanese grammar — coverage',
		source: JA_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 250,
		maxLessons: 500,
		readings: true,
		latin: false
	},
	de: {
		dir: 'de-grammar-hr',
		levels: DE_LEVELS,
		scheme: null,
		heading: '# German grammar explained in Croatian — coverage',
		source: DE_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 100,
		maxLessons: 200,
		readings: false,
		latin: true
	},
	'de-en': {
		dir: 'de-grammar-en',
		levels: DE_EN_LEVELS,
		scheme: null,
		heading: '# German grammar explained in English — coverage',
		source: DE_EN_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 100,
		maxLessons: 200,
		readings: false,
		latin: true,
		twin: 'de-grammar-hr'
	},
	ru: {
		dir: 'ru-grammar',
		levels: RU_LEVELS,
		scheme: null,
		heading: '# Russian grammar — coverage',
		source: RU_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 85,
		maxLessons: 130,
		readings: true,
		latin: true,
		stress: true,
		freeOrder: true
	},
	'ru-de': {
		dir: 'ru-grammar-de',
		levels: RU_DE_LEVELS,
		scheme: null,
		heading: '# Russian grammar explained in German — coverage',
		source: RU_DE_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 85,
		maxLessons: 130,
		readings: true,
		latin: true,
		stress: true,
		freeOrder: true,
		twin: 'ru-grammar'
	},
	pt: {
		dir: 'pt-grammar',
		levels: PT_LEVELS,
		scheme: null,
		heading: '# European Portuguese grammar — coverage',
		source: PT_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 80,
		maxLessons: 130,
		readings: false,
		ipa: true,
		latin: true,
		statedOrder: true,
		soundsLevel: 'sounds'
	},
	'pt-de': {
		dir: 'pt-grammar-de',
		levels: PT_DE_LEVELS,
		scheme: null,
		heading: '# European Portuguese grammar explained in German — coverage',
		source: PT_DE_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 80,
		maxLessons: 130,
		readings: false,
		ipa: true,
		latin: true,
		statedOrder: true,
		soundsLevel: 'sounds',
		twin: 'pt-grammar'
	},
	ko: {
		dir: 'ko-grammar',
		levels: KO_LEVELS,
		scheme: null,
		heading: '# Korean grammar — coverage',
		source: KO_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 90,
		maxLessons: 130,
		readings: false,
		pron: true,
		latin: true,
		freeOrder: true
	},
	'ko-de': {
		dir: 'ko-grammar-de',
		levels: KO_DE_LEVELS,
		scheme: null,
		heading: '# Korean grammar explained in German — coverage',
		source: KO_DE_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 90,
		maxLessons: 130,
		readings: false,
		pron: true,
		latin: true,
		freeOrder: true,
		twin: 'ko-grammar'
	},
	es: {
		dir: 'es-grammar',
		levels: ES_LEVELS,
		scheme: null,
		heading: '# Spanish grammar (Spain) — coverage',
		source: ES_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 80,
		maxLessons: 130,
		readings: false,
		ipa: 'es',
		latin: true,
		statedOrder: true,
		soundsLevel: 'sounds'
	},
	'es-de': {
		dir: 'es-grammar-de',
		levels: ES_DE_LEVELS,
		scheme: null,
		heading: '# Spanish grammar (Spain) explained in German — coverage',
		source: ES_DE_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 80,
		maxLessons: 130,
		readings: false,
		ipa: 'es',
		latin: true,
		statedOrder: true,
		soundsLevel: 'sounds',
		twin: 'es-grammar'
	},
	it: {
		dir: 'it-grammar',
		levels: IT_LEVELS,
		scheme: null,
		heading: '# Italian grammar — coverage',
		source: IT_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 80,
		maxLessons: 130,
		readings: false,
		ipa: true,
		ipaCheck: checkItIpa,
		latin: true,
		statedOrder: true,
		soundsLevel: 'sounds'
	},
	'it-de': {
		dir: 'it-grammar-de',
		levels: IT_DE_LEVELS,
		scheme: null,
		heading: '# Italian grammar explained in German — coverage',
		source: IT_DE_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 80,
		maxLessons: 130,
		readings: false,
		ipa: true,
		ipaCheck: checkItIpa,
		latin: true,
		statedOrder: true,
		soundsLevel: 'sounds',
		twin: 'it-grammar'
	},
	fr: {
		dir: 'fr-grammar',
		levels: FR_LEVELS,
		scheme: null,
		heading: '# French grammar — coverage',
		source: FR_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 80,
		maxLessons: 130,
		readings: false,
		ipa: true,
		ipaCheck: checkFrIpa,
		latin: true,
		statedOrder: true,
		soundsLevel: 'sounds'
	},
	'fr-de': {
		dir: 'fr-grammar-de',
		levels: FR_DE_LEVELS,
		scheme: null,
		heading: '# French grammar explained in German — coverage',
		source: FR_DE_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 80,
		maxLessons: 130,
		readings: false,
		ipa: true,
		ipaCheck: checkFrIpa,
		latin: true,
		statedOrder: true,
		soundsLevel: 'sounds',
		twin: 'fr-grammar'
	},
	ms: {
		dir: 'ms-grammar',
		levels: MS_LEVELS,
		scheme: null,
		heading: '# Malay grammar — coverage',
		source: MS_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 70,
		maxLessons: 130,
		readings: false,
		ipa: true,
		ipaCheck: checkMsIpa,
		latin: true,
		statedOrder: true,
		soundsLevel: 'sounds'
	},
	'en-de': {
		dir: 'en-grammar-de',
		levels: EN_DE_LEVELS,
		scheme: null,
		heading: '# English grammar explained in German — coverage',
		source: EN_DE_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 100,
		maxLessons: 130,
		readings: false,
		ipa: true,
		ipaCheck: checkEnIpa,
		latin: true,
		statedOrder: true,
		soundsLevel: 'sounds'
	},
	'en-hr': {
		dir: 'en-grammar-hr',
		levels: EN_HR_LEVELS,
		scheme: null,
		heading: '# English grammar explained in Croatian — coverage',
		source: EN_HR_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 100,
		maxLessons: 130,
		readings: false,
		ipa: true,
		ipaCheck: checkEnIpa,
		latin: true,
		statedOrder: true,
		soundsLevel: 'sounds',
		twin: 'en-grammar-de',
		sameExamples: true
	},
	lt: {
		dir: 'lt-grammar',
		levels: LT_LEVELS,
		scheme: null,
		heading: '# Lithuanian grammar — coverage',
		source: LT_SOURCE,
		rowColumn: 'Grammar point (qinqin\u2019s selection)',
		minLessons: 80,
		maxLessons: 130,
		readings: false,
		latin: true,
		accents: true,
		statedOrder: true,
		soundsLevel: 'sounds'
	}
};

// The pronunciation reading of the Korean packs (#209): the example sentence as it is said in the standard
// pronunciation, in Hangul syllables, spaces and the text's punctuation, given only where it differs from the
// spelling (liaison 먹어요 [머거요], tensing 학교 [학꾜], nasalisation 합니다 [함니다]).
const HANGUL_SYLLABLE = /[\uAC00-\uD7A3]/u;
export function checkPron(text, reading) {
	if (reading === text) return 'is the text itself (leave the member out where the pronunciation is the spelling)';
	for (const ch of reading) {
		if (HANGUL_SYLLABLE.test(ch) || /[\s.,!?…~'"’“”-]/u.test(ch)) continue;
		return `${JSON.stringify(ch)} is not a Hangul syllable or punctuation`;
	}
	const punct = (s) => s.replace(/[^.,!?…]/gu, '');
	if (punct(reading) !== punct(text)) return 'its punctuation is not the text\'s';
	return '';
}

// The IPA of the Portuguese packs (#740): a broad transcription of European Portuguese (Lisbon), as the
// dictionary's phonemic line writes it, between slashes. Its symbols are the letters below, the combining tilde
// (U+0303) of the nasal vowels and glides, the stress marks ˈ and ˌ, the linking mark ‿, the length mark ː, the
// syllable dot and spaces between words, compared in NFD (õ is o and the tilde); a letter of the spelling (c, ç, h)
// and ã (European Portuguese writes the nasal a ɐ̃) are refused.
const PT_IPA = new Set([...'aɐeɛɨiɔouəjwbdfɡklʎmnɲpɾʁrsʃtvzʒɫβðɣ\u0303ˈˌ‿ː. ']);

// The IPA of the Spanish packs (#207): a broad transcription of the Spanish of Spain (Madrid: distinción θ, yeísmo
// ʝ), as es-words' phonemic line writes it, between slashes: the letters below, the tie bar of t͡ʃ (U+0361), the
// stress marks, the linking mark, the syllable dot and spaces; β ð ɣ for the sounds lessons' softened b, d, g, and ʎ
// for the lleísmo they mention. A letter of the spelling (c, z, v, y, ñ, h) is refused.
const ES_IPA = new Set([...'aeiouojwbdfɡklʎmnɲpɾrsθxʝʃtβðɣ\u0361ˈˌ‿. ']);

// The IPA of the Italian packs: a broad transcription of standard Italian between slashes: the letters below (open
// ɛ and ɔ, ʎ, ɲ, the long consonants written double, ŋ and ɱ before velars and labiodentals), the tie bar of t͡s, d͡z,
// t͡ʃ, d͡ʒ (U+0361), the length mark ː (accepted, though it-grammar writes no vowel length), the stress marks, the
// linking mark, the syllable dot and spaces. A letter of the spelling (c, h, q, x, y) is refused.
const IT_IPA = new Set([...'aeɛioɔujwbdfɡklʎmnɲŋɱprsʃtvzʒ\u0361ːˈˌ‿. ']);
export function checkItIpa(reading) {
	if (!/^\/[^/]+\/$/.test(reading)) return 'want the IPA between slashes, like /ˈparlo itaˈljano/';
	for (const ch of Array.from(reading.slice(1, -1).normalize('NFD'))) {
		if (!IT_IPA.has(ch)) return `${JSON.stringify(ch)} is not a symbol of the Italian IPA (spelling letters, capitals and punctuation are refused)`;
	}
	return '';
}

// The IPA of the French packs: a broad transcription of the standard French of France between slashes, as fr-words'
// IPA writes it: the oral vowels (with ɛ, ɔ, ø, œ, ə, and a beside the back ɑ that the dictionaries keep in pâte), the nasal vowels written with the
// combining tilde (U+0303: ɑ̃ ɛ̃ ɔ̃ œ̃), the glides j, w and ɥ, the uvular ʁ, the linking mark ‿ of a liaison, the
// syllable dot and spaces. French has no lexical stress, so no stress mark is written; the length mark ː is refused
// too. A letter of the spelling (c, g, h, q, r, x) is refused; y is the vowel of tu.
const FR_IPA = new Set([...'aɑeɛiouyøœəɔjwɥbdfɡklmnɲŋpʁstvzʃʒ\u0303‿. ']);
const FR_NASAL_BASES = new Set([...'ɑɛɔœ']);
export function checkFrIpa(reading) {
	if (!/^\/[^/]+\/$/.test(reading)) return 'want the IPA between slashes, like /ʒə paʁl fʁɑ̃sɛ/';
	const chars = Array.from(reading.slice(1, -1).normalize('NFD'));
	if (!chars.some((ch) => !' .\u203f'.includes(ch))) return 'want a transcription, not only spaces, dots and linking marks';
	for (const [i, ch] of chars.entries()) {
		if (!FR_IPA.has(ch)) return `${JSON.stringify(ch)} is not a symbol of the French IPA (spelling letters, stress and length marks, capitals and punctuation are refused)`;
		// Only the four nasal vowels take the tilde: ã or ñ is the spelling, not the IPA.
		if (ch === '\u0303' && !FR_NASAL_BASES.has(chars[i - 1])) return `${JSON.stringify((chars[i - 1] ?? '') + ch)} is not a nasal vowel of the French IPA (ɑ̃ ɛ̃ ɔ̃ œ̃)`;
	}
	return '';
}

// checkIpa returns '' when reading is an IPA transcription of the language (pt by default; es) by the rules above,
// else the first problem.
export function checkIpa(reading, lang = 'pt') {
	if (lang === 'es') {
		if (!/^\/[^/]+\/$/.test(reading)) return 'want the IPA between slashes, like /ˈaβlo espaˈɲol/';
		for (const ch of Array.from(reading.slice(1, -1).normalize('NFD'))) {
			if (!ES_IPA.has(ch)) return `${JSON.stringify(ch)} is not a symbol of the Spanish IPA (spelling letters, capitals and punctuation are refused)`;
		}
		return '';
	}
	if (!/^\/[^/]+\/$/.test(reading)) return 'want the IPA between slashes, like /ˈʃɐmu mɨ ˈɐnɐ/';
	const chars = Array.from(reading.slice(1, -1).normalize('NFD'));
	for (const [i, ch] of chars.entries()) {
		// The nasal a of European Portuguese is ɐ̃; an ã is the spelling's letter.
		const bad = !PT_IPA.has(ch) ? ch : ch === '\u0303' && chars[i - 1] === 'a' ? 'ã' : '';
		if (bad) return `${JSON.stringify(bad)} is not a symbol of the Portuguese IPA (spelling letters, capitals and punctuation are refused)`;
	}
	return '';
}

// The stress rule of the Russian packs (a local copy of the rule of R1's stress module, #709): a stress mark is
// U+0301 right after a vowel; a word with ё or with one vowel has none; any other word of Cyrillic letters has one
// (two for a word with two accepted stresses, тво́ро́г), except the unstressed prepositions below: the compound
// из-за and из-под, and the forms with an added о (обо мне, надо мной, передо мной), which
// lean on the next word. Unmarked на́до (must) passes too; the teacher review checks it.
const STRESS = '\u0301';
const RU_VOWELS = new Set([...'аеёиоуыэюяАЕЁИОУЫЭЮЯ']);
const RU_UNSTRESSED = new Set(['из-за', 'из-под', 'обо', 'ото', 'изо', 'подо', 'надо', 'передо']);
const RU_WORD = /[\p{L}\u0301]+(?:-[\p{L}\u0301]+)*/gu;
const CYRILLIC = /\p{Script=Cyrillic}/u;

// checkStress returns '' when reading is text with stress marks by the rule above, else the first problem.
export function checkStress(text, reading) {
	if (reading.replaceAll(STRESS, '') !== text) return 'without its stress marks it is not the text';
	for (const [word] of reading.matchAll(RU_WORD)) {
		if (!CYRILLIC.test(word)) continue;
		const chars = Array.from(word);
		let vowels = 0;
		let marks = 0;
		for (let i = 0; i < chars.length; i++) {
			if (RU_VOWELS.has(chars[i])) vowels++;
			if (chars[i] !== STRESS) continue;
			marks++;
			if (i === 0 || !RU_VOWELS.has(chars[i - 1])) return `${JSON.stringify(word)} has a stress mark that is not on a vowel`;
		}
		if (marks === 0) {
			if (vowels >= 2 && !/[ёЁ]/.test(word) && !RU_UNSTRESSED.has(word.toLowerCase())) {
				return `${JSON.stringify(word)} has no stress mark`;
			}
			continue;
		}
		if (/[ёЁ]/.test(word)) return `${JSON.stringify(word)} has ё and a stress mark`;
		if (vowels === 1) return `${JSON.stringify(word)} has one vowel and a stress mark`;
		if (marks > 2) return `${JSON.stringify(word)} has ${marks} stress marks, want 1 (2 for a variant stress)`;
	}
	return '';
}
// The IPA of the Malay pack (#210): a broad transcription of Standard Malay of Malaysia, as English Wiktionary's
// Malay entries write it, between slashes: the letters below, the tie bar (U+0361) of t͡ʃ and d͡ʒ, the stress marks ˈ
// and ˌ, the syllable dot and spaces between words. Spelling letters that are not IPA (c, y, q) are refused.
const MS_IPA = new Set([...'aeiouəɛɔbdfɡhjklmnŋɲprstvwxzʃʒɣʔ\u0361ˈˌ. ']);

// checkMsIpa returns '' when reading is a Malay IPA transcription by the rule above, else the first problem.
export function checkMsIpa(reading) {
	if (!/^\/[^/]+\/$/.test(reading)) return 'want the IPA between slashes, like /saja ˈmakan nasi/';
	for (const ch of Array.from(reading.slice(1, -1).normalize('NFD'))) {
		if (!MS_IPA.has(ch)) return `${JSON.stringify(ch)} is not a symbol of the Malay IPA (spelling letters, capitals and punctuation are refused)`;
	}
	return '';
}

// The IPA of the English packs (E5): British English (Standard Southern British) as the en-words dictionary writes it
// from Wiktionary, between slashes: the vowel letters below with the length mark ː, ɹ for r, the tie bar (U+0361), the
// syllabic mark (U+0329, bottle /ˈbɒt.l̩/), the stress marks, the syllable dot and spaces. Spelling letters that are
// not IPA here (c, q, x, y, r, o) and American symbols (ɚ, ɝ, ɾ) are refused.
const EN_IPA = new Set([...'aeiuæɑɒɔəɛɜɪʊʌːbdfɡhjklmnŋpstvwzθðʃʒɹʔ\u0361\u0329ˈˌ. ']);

// checkEnIpa returns '' when reading is a British English IPA transcription by the rule above, else the first problem.
export function checkEnIpa(reading) {
	if (!/^\/[^/]+\/$/.test(reading)) return 'want the IPA between slashes, like /ðə ˈkæt sæt/';
	for (const ch of Array.from(reading.slice(1, -1).normalize('NFD'))) {
		if (!EN_IPA.has(ch)) return `${JSON.stringify(ch)} is not a symbol of the British English IPA (spelling letters, capitals, American symbols and punctuation are refused)`;
	}
	return '';
}

// The accent marks of the Lithuanian pack (#206): acute, grave and tilde, written after the letter they mark (NFD).
// The marks sit on a vowel or on l, m, n, r (vaĩkas, ar̃); a c with an acute is Croatian ć in a twin's explanation.
const LT_ACCENTS = /[aeiouylmnr]\p{M}*[\u0300\u0301\u0303]/iu;

// hasLtAccent reports whether s carries a Lithuanian accent mark (a gap is filled with plain text).
const hasLtAccent = (s) => LT_ACCENTS.test(s.normalize('NFD'));

const ID = /^[a-z0-9]+(-[a-z0-9]+)*$/;
// A topic tag (docs/contracts/grammar: the server's tagPattern and limits).
const TAG = /^[a-z]+(-[a-z]+)*$/;
const MAX_TAGS = 10;
const MAX_TAG = 40;
const PRONUNCIATION = 'pronunciation';
const KINDS = new Set(['similar', 'clearly-wrong']);
const HTML_OR_MARKDOWN = /[<>[\]*`]/;

const runes = (s) => Array.from(s).length;

function checkText(path, s, required, max) {
	if (required && (typeof s !== 'string' || s.trim() === '')) fail(`${path}: is required`);
	if (typeof s === 'string' && runes(s) > max) fail(`${path}: ${runes(s)} characters, at most ${max}`);
}

function checkID(path, id) {
	if (typeof id !== 'string' || !ID.test(id)) {
		fail(`${path}: ${JSON.stringify(id)} is not a valid id (lowercase letters, digits and single hyphens)`);
	}
}

// readFragment returns the merged rows of a level's authored fragment(s):
// <id>.json and any <id>-part-*.json, in filename order. It returns null
// when the level has no fragment yet.
async function readFragment(authoredDir, id) {
	let entries;
	try {
		entries = await readdir(authoredDir);
	} catch (err) {
		if (err.code === 'ENOENT') return null; // nothing authored yet
		throw err;
	}
	const files = entries
		.filter((f) => f === `${id}.json` || (f.startsWith(`${id}-part-`) && f.endsWith('.json')))
		.sort();
	if (files.length === 0) return null;
	const rows = [];
	let level;
	for (const f of files) {
		let frag;
		try {
			frag = JSON.parse(await readFile(join(authoredDir, f), 'utf8'));
		} catch (err) {
			fail(`${f}: not valid JSON: ${err.message}`);
		}
		if (level === undefined) level = frag.level;
		for (const row of frag.rows ?? []) rows.push(row);
	}
	return { level, rows };
}

// validateLesson checks one lesson against the schema and the pack's content
// rules, pushing its example ids and its contrast count. The path is the
// row's prefix, for example "hsk-1 rows[3]".
function validateLesson(path, lesson, levelId, lessonIds, exampleIds, pack = PACKS.zh) {
	checkID(`${path}.lesson.id`, lesson.id);
	if (lessonIds.has(lesson.id)) fail(`${path}.lesson.id: ${JSON.stringify(lesson.id)} is used twice`);
	lessonIds.add(lesson.id);
	if (lesson.level !== levelId) fail(`${path}.lesson.level: ${JSON.stringify(lesson.level)} != ${JSON.stringify(levelId)}`);

	checkText(`${path}.lesson.title`, lesson.title, true, 120);
	checkText(`${path}.lesson.summary`, lesson.summary, true, 300);

	if (!Array.isArray(lesson.pattern) || lesson.pattern.length < 1 || lesson.pattern.length > 3) {
		fail(`${path}.lesson.pattern: ${Array.isArray(lesson.pattern) ? lesson.pattern.length : 0} lines, want 1 to 3`);
	}
	lesson.pattern.forEach((line, j) => checkText(`${path}.lesson.pattern[${j}]`, line, true, 120));

	if (!Array.isArray(lesson.body) || lesson.body.length < 1 || lesson.body.length > 4) {
		fail(`${path}.lesson.body: ${Array.isArray(lesson.body) ? lesson.body.length : 0} paragraphs, want 1 to 4`);
	}
	lesson.body.forEach((para, j) => {
		checkText(`${path}.lesson.body[${j}]`, para, true, 2000);
		if (typeof para === 'string' && HTML_OR_MARKDOWN.test(para)) fail(`${path}.lesson.body[${j}]: no HTML or Markdown`);
	});

	const examples = lesson.examples;
	if (!Array.isArray(examples) || examples.length < 4 || examples.length > 8) {
		fail(`${path}.lesson.examples: ${Array.isArray(examples) ? examples.length : 0} examples, want 4 to 8`);
	}
	let contrasts = 0;
	examples.forEach((ex, j) => {
		const ep = `${path}.lesson.examples[${j}]`;
		checkID(`${ep}.id`, ex.id);
		if (exampleIds.has(ex.id)) fail(`${ep}.id: ${JSON.stringify(ex.id)} is used twice`);
		exampleIds.add(ex.id);
		checkText(`${ep}.text`, ex.text, true, 500);
		// A sounds lesson (#738) teaches by its IPA, so every example has one.
		const sounds = pack.soundsLevel !== undefined && levelId === pack.soundsLevel;
		if (pack.readings) checkText(`${ep}.reading`, ex.reading, true, 500);
		else if (pack.ipa && (ex.reading !== undefined || sounds)) {
			checkText(`${ep}.reading`, ex.reading, true, 500);
			const problem = pack.ipaCheck ? pack.ipaCheck(ex.reading) : checkIpa(ex.reading, pack.ipa === 'es' ? 'es' : 'pt');
			if (problem) fail(`${ep}.reading: ${problem}`);
		} else if (pack.pron && ex.reading !== undefined) {
			checkText(`${ep}.reading`, ex.reading, true, 500);
			const problem = checkPron(ex.text, ex.reading);
			if (problem) fail(`${ep}.reading: ${problem}`);
		} else if (ex.reading !== undefined) fail(`${ep}.reading: this pack has no readings (leave the member out)`);
		if (pack.accents && typeof ex.text === 'string' && hasLtAccent(ex.text)) fail(`${ep}.text: no accent marks (Lithuanian is written without them)`);
		if (pack.stress && typeof ex.text === 'string') {
			const problem = checkStress(ex.text, ex.reading);
			if (problem) fail(`${ep}.reading: ${problem}`);
		}
		checkText(`${ep}.translation`, ex.translation, true, 500);
		checkText(`${ep}.focus`, ex.focus, true, 500);
		if (pack.stress && typeof ex.focus === 'string' && ex.focus.includes(STRESS)) fail(`${ep}.focus: no stress marks`);
		if (typeof ex.focus === 'string' && typeof ex.text === 'string' && count(ex.text, ex.focus) !== 1) {
			fail(`${ep}.focus: ${JSON.stringify(ex.focus)} occurs ${count(ex.text, ex.focus)} times in text, want 1`);
		}
		if (pack.latin && typeof ex.focus === 'string' && typeof ex.text === 'string' && !wholeWords(ex.text, ex.focus)) {
			fail(`${ep}.focus: ${JSON.stringify(ex.focus)} is part of a word in text, want whole words`);
		}
		const distractors = ex.distractors;
		if (!Array.isArray(distractors) || distractors.length < 2 || distractors.length > 4) {
			fail(`${ep}.distractors: ${Array.isArray(distractors) ? distractors.length : 0} distractors, want 2 to 4`);
		}
		const seen = new Set();
		distractors.forEach((d, k) => {
			const dp = `${ep}.distractors[${k}]`;
			if (typeof d !== 'string' || d.trim() === '') fail(`${dp}: must not be empty`);
			if (d === ex.focus) fail(`${dp}: ${JSON.stringify(d)} equals focus`);
			if (seen.has(d)) fail(`${dp}: ${JSON.stringify(d)} is listed twice`);
			if (pack.stress && d.includes(STRESS)) fail(`${dp}: no stress marks (the gap is filled with plain text)`);
			if (pack.accents && typeof d === 'string' && hasLtAccent(d)) fail(`${dp}: no accent marks (the gap is filled with plain text)`);
			seen.add(d);
		});
		if (typeof ex.contrast !== 'boolean') fail(`${ep}.contrast: must be a boolean`);
		if (ex.contrast) contrasts++;
		if (ex.noOrder !== undefined && typeof ex.noOrder !== 'boolean') fail(`${ep}.noOrder: must be a boolean`);
		if (pack.freeOrder && ex.noOrder !== true) fail(`${ep}.noOrder: the word order of this language is free, want true`);
		if (pack.statedOrder && typeof ex.noOrder !== 'boolean') {
			fail(`${ep}.noOrder: say whether the sentence has a second correct word order (true) or not (false)`);
		}
		if (!Array.isArray(ex.kinds) || !ex.kinds.includes('clearly-wrong')) {
			fail(`${ep}.kinds: must include "clearly-wrong"`);
		}
		for (const kind of ex.kinds) if (!KINDS.has(kind)) fail(`${ep}.kinds: ${JSON.stringify(kind)} is not a valid kind`);
	});
	if (contrasts < 1 || contrasts > 2) fail(`${path}.lesson: ${contrasts} contrast examples, want 1 to 2`);
	if (lesson.tags !== undefined) validateTags(`${path}.lesson.tags`, lesson.tags);
	if (pack.soundsLevel !== undefined) {
		const tagged = Array.isArray(lesson.tags) && lesson.tags.includes(PRONUNCIATION);
		if (levelId === pack.soundsLevel && !tagged) {
			fail(`${path}.lesson.tags: a lesson of level "${pack.soundsLevel}" is tagged ${PRONUNCIATION}`);
		}
		if (levelId !== pack.soundsLevel && tagged) {
			fail(`${path}.lesson.tags: a ${PRONUNCIATION} lesson belongs to level "${pack.soundsLevel}"`);
		}
	}
	if (lesson.words !== undefined) validateWords(`${path}.lesson.words`, lesson.words);
	if (pack.accents) {
		(Array.isArray(lesson.words) ? lesson.words : []).forEach((w, j) => {
			if (typeof w === 'string' && hasLtAccent(w)) fail(`${path}.lesson.words[${j}]: no accent marks (a key word is written as the dictionary writes it)`);
		});
		(Array.isArray(lesson.pattern) ? lesson.pattern : []).forEach((line, j) => {
			if (typeof line === 'string' && hasLtAccent(line)) fail(`${path}.lesson.pattern[${j}]: no accent marks`);
		});
	}
	if (pack.stress && Array.isArray(lesson.words)) {
		lesson.words.forEach((w, j) => {
			if (w.includes(STRESS)) fail(`${path}.lesson.words[${j}]: no stress marks (a key word is written as the dictionary writes it)`);
		});
	}
}

// validateTags checks a lesson's optional topic tags: 1 to MAX_TAGS distinct lowercase ids.
function validateTags(path, tags) {
	if (!Array.isArray(tags) || tags.length < 1 || tags.length > MAX_TAGS) {
		fail(`${path}: want 1 to ${MAX_TAGS} tags (leave the member out for none)`);
	}
	const seen = new Set();
	tags.forEach((tag, j) => {
		if (typeof tag !== 'string' || !TAG.test(tag) || tag.length > MAX_TAG) {
			fail(`${path}[${j}]: ${JSON.stringify(tag)} is not a tag (lowercase words joined by hyphens, at most ${MAX_TAG} characters)`);
		}
		if (seen.has(tag)) fail(`${path}[${j}]: ${JSON.stringify(tag)} is listed twice`);
		seen.add(tag);
	});
}

// The key words of a lesson (docs/contracts/grammar/README.md, "Key words"; the server's limits).
const MAX_WORDS = 12;
const MAX_WORD = 20;

// validateWords checks a lesson's optional key words: 1 to MAX_WORDS distinct words written as the dictionary writes
// them, without surrounding space.
function validateWords(path, words) {
	if (!Array.isArray(words) || words.length < 1 || words.length > MAX_WORDS) {
		fail(`${path}: want 1 to ${MAX_WORDS} words (leave the member out for none)`);
	}
	const seen = new Set();
	words.forEach((word, j) => {
		if (typeof word !== 'string' || word === '' || word.trim() !== word || [...word].length > MAX_WORD) {
			fail(`${path}[${j}]: ${JSON.stringify(word)} must be 1 to ${MAX_WORD} characters without surrounding space`);
		}
		if (seen.has(word)) fail(`${path}[${j}]: ${JSON.stringify(word)} is listed twice`);
		seen.add(word);
	});
}

// The grammar-diagram roles (#276), from the contract docs/contracts/aids/diagrams.json.
export const DIAGRAM_ROLES = JSON.parse(
	readFileSync(new URL('../docs/contracts/aids/diagrams.json', import.meta.url), 'utf8')
).roles.map((r) => r.role);
const DIAGRAM_SKIPPED = /[\p{P}\s]/gu;
const MAX_DIAGRAM_PARTS = 24;
const MAX_DIAGRAM_PART = 40;

// readDiagrams reads the optional authored/diagrams.json: {version: 1, diagrams: {exampleId: [[text, role], ...]}}.
async function readDiagrams(authoredDir) {
	let raw;
	try {
		raw = await readFile(join(authoredDir, 'diagrams.json'), 'utf8');
	} catch (err) {
		if (err.code === 'ENOENT') return {};
		throw err;
	}
	const file = JSON.parse(raw);
	if (file?.version !== 1 || typeof file.diagrams !== 'object' || file.diagrams === null) {
		fail('diagrams.json: want {"version": 1, "diagrams": {...}}');
	}
	return file.diagrams;
}

// applyDiagrams validates each authored diagram against its example (the contract's rule: known roles, parts of 1
// to 40 characters without punctuation or white space that cover the text without its punctuation and white space)
// and sets the example's `diagram`.
function applyDiagrams(diagrams, lessons) {
	const examples = new Map();
	for (const { lesson } of lessons) for (const ex of lesson.examples) examples.set(ex.id, ex);
	for (const [id, parts] of Object.entries(diagrams)) {
		const ex = examples.get(id);
		const p = `diagrams.json ${id}`;
		if (!ex) fail(`${p}: not an example of the pack`);
		if (!Array.isArray(parts) || parts.length < 1 || parts.length > MAX_DIAGRAM_PARTS) {
			fail(`${p}: want 1 to ${MAX_DIAGRAM_PARTS} parts`);
		}
		const out = parts.map((part, i) => {
			if (!Array.isArray(part) || part.length !== 2 || typeof part[0] !== 'string' || typeof part[1] !== 'string') {
				fail(`${p}[${i}]: want [text, role]`);
			}
			const [text, role] = part;
			if (!DIAGRAM_ROLES.includes(role)) fail(`${p}[${i}]: ${JSON.stringify(role)} is not a diagram role`);
			if (text === '' || [...text].length > MAX_DIAGRAM_PART || text.replace(DIAGRAM_SKIPPED, '') !== text) {
				fail(`${p}[${i}]: ${JSON.stringify(text)} must be 1 to ${MAX_DIAGRAM_PART} characters without punctuation`);
			}
			return { text, role };
		});
		const joined = out.map((x) => x.text).join('');
		const cover = ex.text.replace(DIAGRAM_SKIPPED, '');
		if (joined !== cover) fail(`${p}: the parts ${JSON.stringify(joined)} do not cover ${JSON.stringify(cover)}`);
		ex.diagram = out;
	}
}

// wholeWords: the focus occurs in text with no letter or digit right before or after it (and starts and ends with
// one), so the gap of the cloze is whole words.
const WORD_CHAR = /[\p{L}\p{N}]/u;
export function wholeWords(text, focus) {
	const at = text.indexOf(focus);
	if (at < 0 || focus === '') return false;
	const chars = Array.from(focus);
	if (!WORD_CHAR.test(chars[0]) || !WORD_CHAR.test(chars.at(-1))) return false;
	const before = Array.from(text.slice(0, at)).at(-1);
	const after = Array.from(text.slice(at + focus.length))[0];
	return !(before && WORD_CHAR.test(before)) && !(after && WORD_CHAR.test(after));
}

function count(haystack, needle) {
	if (needle === '') return 0;
	return haystack.split(needle).length - 1;
}

// renderLessons is the lessons.json object: the pack's levels in their
// order and the lessons in level/row/split order, with the authoring
// metadata (contrast, kinds) stripped; an example's diagram (#276, from
// authored/diagrams.json) is kept.
export function renderLessons(levels, lessons, pack = PACKS.zh) {
	const index = new Map(levels.map((lv, i) => [lv.id, i]));
	const ordered = lessons
		.map((l, i) => ({ ...l, i }))
		.sort((a, b) => index.get(a.levelId) - index.get(b.levelId) || a.row - b.row || a.i - b.i);
	return {
		levels: levels.map((lv) => ({
			id: lv.id,
			name: lv.name,
			schemeLevels: pack.scheme ? [{ scheme: pack.scheme, level: lv.schemeLevel }] : []
		})),
		lessons: ordered.map(({ lesson }) => ({
			id: lesson.id,
			level: lesson.level,
			title: lesson.title,
			summary: lesson.summary,
			pattern: lesson.pattern,
			body: lesson.body,
			examples: lesson.examples.map(({ contrast, kinds, ...example }) => example),
			...(lesson.tags === undefined ? {} : { tags: lesson.tags }),
			...(lesson.words === undefined ? {} : { words: lesson.words })
		}))
	};
}

// renderCoverage is COVERAGE.md: a heading, the source paragraph, then one
// table per level mapping every syllabus row to its lesson id (or ids).
export function renderCoverage(levels, lessons, pack = PACKS.zh) {
	const byLevel = new Map();
	for (const l of lessons) {
		if (!byLevel.has(l.levelId)) byLevel.set(l.levelId, new Map());
		const byRow = byLevel.get(l.levelId);
		if (!byRow.has(l.row)) byRow.set(l.row, []);
		byRow.get(l.row).push(l);
	}
	const lines = [pack.heading, '', pack.source, ''];
	for (const lv of levels) {
		const byRow = byLevel.get(lv.id) ?? new Map();
		lines.push(`## ${lv.name}`, '', `| # | ${pack.rowColumn} | Lesson(s) |`, '|---|-------------------------------|-----------|');
		let maxRow = lv.rows;
		for (const row of byRow.keys()) if (row > maxRow) maxRow = row;
		for (let row = 1; row <= maxRow; row++) {
			const entries = byRow.get(row) ?? [];
			const label = entries.map((l) => l.label).join(' / ');
			const ids = entries.map((l) => l.lesson.id).join(', ');
			lines.push(`| ${row} | ${label} | ${entries.length ? ids : 'not authored yet'} |`);
		}
		lines.push('');
	}
	return lines.join('\n') + '\n';
}

function json(value) {
	return `${JSON.stringify(value, null, 2)}\n`;
}

// The example fields a sameExamples pack shares with its twin, as lessons.json keeps them: everything but the
// translation and the review metadata (contrast, kinds), which lessons.json does not keep.
const SHARED_EXAMPLE_FIELDS = ['id', 'text', 'focus', 'distractors', 'reading', 'noOrder'];

// sameAsTwin fails unless lesson keeps twin's level, tags, key words and examples (SHARED_EXAMPLE_FIELDS).
function sameAsTwin(lesson, twin, twinName) {
	if (!twin?.examples) fail(`${lesson.id}: the lessons of ${twinName} are needed with their examples`);
	const same = (a, b) => JSON.stringify(a ?? null) === JSON.stringify(b ?? null);
	for (const field of ['level', 'tags', 'words']) {
		if (!same(lesson[field], twin[field])) fail(`${lesson.id}.${field}: differs from ${twinName}`);
	}
	if (lesson.examples.length !== twin.examples.length) fail(`${lesson.id}: ${lesson.examples.length} examples, ${twinName} has ${twin.examples.length}`);
	lesson.examples.forEach((e, i) => {
		for (const field of SHARED_EXAMPLE_FIELDS) {
			if (!same(e[field], twin.examples[i][field])) fail(`${lesson.id}.examples[${i}].${field}: differs from ${twinName}`);
		}
	});
}

// buildGrammarPack reads the authored fragments in LEVELS order, validates
// them against the schema and the pack's content rules, and — unless
// check — writes lessons.json and COVERAGE.md. It returns the covered row
// count and the lesson count.
//
// For a pack with a twin, twinLessons holds the lesson ids of the twin (a Set, or a Map from id to lesson; main
// reads them from its lessons.json): every lesson must be one of them. A pack with sameExamples (en-hr) needs the
// Map: each of its lessons must keep the twin's level, tags, key words and examples (SHARED_EXAMPLE_FIELDS), so a
// fix to the English of one pack cannot miss the other.
export async function buildGrammarPack({
	authoredDir,
	outDir,
	levels,
	pack = PACKS.zh,
	check = false,
	complete = false,
	twinLessons
}) {
	levels ??= pack.levels;
	if (pack.twin && !twinLessons) fail(`${pack.dir}: the lessons of ${pack.twin} are needed (build it first)`);
	const lessons = [];
	const lessonIds = new Set();
	const exampleIds = new Set();
	const covered = new Map();
	let rows = 0;

	for (const lv of levels) {
		const fragment = await readFragment(authoredDir, lv.id);
		if (!fragment) {
			if (complete) fail(`${lv.id}: no authored fragment (--complete requires every level)`);
			continue;
		}
		rows += lv.rows;
		covered.set(lv.id, new Set());
		if (fragment.level?.id !== lv.id) {
			fail(`${lv.id}: fragment level ${JSON.stringify(fragment.level?.id)} != ${JSON.stringify(lv.id)}`);
		}
		const labelsByRow = new Map();
		fragment.rows.forEach((entry, i) => {
			const path = `${lv.id} rows[${i}]`;
			const row = entry?.row;
			if (!Number.isInteger(row) || row < 1) fail(`${path}: row must be a positive integer`);
			const label = entry?.label;
			if (typeof label !== 'string' || label.trim() === '') fail(`${path}.label: is required`);
			if (labelsByRow.has(row)) {
				if (labelsByRow.get(row).has(label)) fail(`${path}: row ${row} appears twice with the same label`);
				labelsByRow.get(row).add(label);
			} else {
				labelsByRow.set(row, new Set([label]));
			}
			const lesson = entry?.lesson;
			if (!lesson || typeof lesson !== 'object' || Array.isArray(lesson)) fail(`${path}.lesson: is required`);
			validateLesson(path, lesson, lv.id, lessonIds, exampleIds, pack);
			covered.get(lv.id).add(row);
			lessons.push({ lesson, levelId: lv.id, row, label });
		});
	}

	if (lessons.length === 0) fail('no lessons authored (write at least one authored fragment)');
	if (pack.twin) {
		for (const { lesson } of lessons) {
			if (!twinLessons.has(lesson.id)) fail(`${lesson.id}: ${pack.twin} has no lesson ${JSON.stringify(lesson.id)}`);
			if (pack.sameExamples) sameAsTwin(lesson, twinLessons.get(lesson.id), pack.twin);
		}
	}
	applyDiagrams(await readDiagrams(authoredDir), lessons);

	if (complete) {
		for (const lv of levels) {
			const seen = covered.get(lv.id);
			if (!seen) fail(`${lv.id}: no authored fragment (--complete requires every level)`);
			for (let row = 1; row <= lv.rows; row++) {
				if (!seen.has(row)) fail(`${lv.id}: row ${row} is not authored`);
			}
		}
		if (lessons.length < pack.minLessons || lessons.length > pack.maxLessons) {
			fail(`lessons: ${lessons.length} lessons, want ${pack.minLessons} to ${pack.maxLessons}`);
		}
	}

	if (!check) {
		await mkdir(outDir, { recursive: true });
		await writeFile(join(outDir, 'lessons.json'), json(renderLessons(levels, lessons, pack)));
		await writeFile(join(outDir, 'COVERAGE.md'), renderCoverage(levels, lessons, pack));
	}
	return { rows, lessons: lessons.length };
}

async function main(argv) {
	const args = [...argv];
	const flag = (name) => {
		const i = args.indexOf(name);
		if (i < 0) return '';
		const value = args[i + 1] ?? '';
		if (!value) fail(`${name} needs a value`);
		args.splice(i, 2);
		return value;
	};
	const packName = flag('--pack') || 'zh';
	const root = fileURLToPath(new URL('..', import.meta.url));
	// A twin (scripts/grammar-twins.mjs) is named by its directory and described by its authored/twin.json.
	const pack = PACKS[packName] ?? (await twinPack(PACKS, join(root, 'plugins', 'data'), packName, fail));
	if (!pack) fail(`--pack: ${JSON.stringify(packName)} is not a pack (${Object.keys(PACKS).join(', ')}, or a directory with authored/twin.json)`);
	const authored = flag('--authored');
	const out = flag('--out');
	const check = args.includes('--check');
	const complete = args.includes('--complete');
	if (args.some((a) => a !== '--check' && a !== '--complete')) {
		fail(
			'usage: node scripts/build-grammar-pack.mjs [--pack zh|ja|de|de-en|ru|ru-de|pt|pt-de|es|es-de|ko|ko-de|ms|lt|en-de|en-hr|it|it-de|fr|fr-de] [--check] [--complete] [--authored <dir>] [--out <dir>]'
		);
	}
	const authoredDir = authored ? resolve(authored) : join(root, 'plugins', 'data', pack.dir, 'authored');
	const outDir = out ? resolve(out) : join(root, 'plugins', 'data', pack.dir);
	let twinLessons;
	if (pack.twin) {
		const twin = JSON.parse(await readFile(join(root, 'plugins', 'data', pack.twin, 'lessons.json'), 'utf8'));
		twinLessons = new Map(twin.lessons.map((l) => [l.id, l]));
	}
	const result = await buildGrammarPack({ authoredDir, outDir, pack, check, complete, twinLessons });
	console.log(`${result.rows} rows, ${result.lessons} lessons`);
	if (!check) console.log(`wrote ${join(outDir, 'lessons.json')} and ${join(outDir, 'COVERAGE.md')}`);
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? '').href) {
	main(process.argv.slice(2)).catch((err) => {
		console.error(err instanceof PackError ? `build-grammar-pack: ${err.message}` : err);
		process.exit(1);
	});
}
