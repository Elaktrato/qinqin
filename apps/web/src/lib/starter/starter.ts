// Starter mode (#214): a display rule that shows the script of a word step by step, as the learner gets to
// know that word. The stage is derived from the vocab card's own review history, never stored (like schedules
// and mastery), and the rule is pure and shared with Android (docs/contracts/starter/stages.json, decoded by
// starter.contract.test.ts). Nothing here changes a card id, a schedule or a review: switching Starter mode off
// shows every card normally and loses nothing.
//
// The model: a word earns a POINT for a success (Good or Easy) that comes at least MIN_GAP_MINUTES after the
// last counted review, so the learning steps of one sitting do not count. The FIRST success always counts
// (nothing came before it), so a new word moves from stage 1 to stage 2 on its first Good, in the same sitting;
// every later stage needs a success at least MIN_GAP_MINUTES after the one before.
// Hard pauses the word. Again drops it one stage (to the entry point of the previous stage). The stage is the
// highest one whose threshold the points reach, up to the word's final stage (its normal card).

import { readingLang, studyLang } from '#lib/i18n/lang.ts';
import { wordGrammarOf } from '#lib/entry/wordGrammar.ts';
import { startsWithStressedA } from '#lib/features/practice/grammarData/romance.ts';
import { italianDefinite, withArticle as joinArticle } from '#lib/features/practice/grammarData/italianArticles.ts';
import { frenchDefinite } from '#lib/features/practice/grammarData/frenchArticles.ts';
import { soundsAsWritten } from '#lib/languages/profiles.ts';
import { primaryLanguage } from '#lib/languages/primary.ts';
import { articlesOf } from '#lib/aids/genders.ts';
import type { HintKind, HintMode } from '#lib/features/flashcards/face/hints.ts';
import type { ReviewEvent, ReviewGrade } from '#lib/studycore/types.ts';

export type StarterProfile = 'ja' | 'zh' | 'ru' | 'pt' | 'ms' | 'ko' | 'es' | 'lt' | 'de' | 'en' | 'it' | 'fr';

/** The workspace-settings key (docs/contracts/settings/workspace-settings.json). */
export const STARTER_SETTINGS_KEY = 'starter';

/** A success counts only this long after the last counted review (the learning steps of one sitting do not). */
export const MIN_GAP_MINUTES = 720;

/** Points a word needs to enter stage s: thresholds[s - 1]. */
export const STARTER_THRESHOLDS: Readonly<Record<StarterProfile, readonly number[]>> = {
	ja: [0, 1, 2, 3, 5, 7],
	zh: [0, 1, 2, 4, 6],
	// Russian (#724): no script to step through, only the picture to let go of: the stressed word with the picture
	// for two counted successes, then with the picture as a hint, then the normal card.
	ru: [0, 2, 4],
	// Portuguese (#748): as Russian, the picture to let go of; the word is learnt with its article (o gato, as calças).
	pt: [0, 2, 4],
	// Malay (#210): as Russian, the picture to let go of; the word as it is written (Malay has no readings).
	ms: [0, 2, 4],
	// Korean (#209): Hangul is the only script, so as Russian the picture to let go of; the word is shown with its
	// standard pronunciation in brackets where the sound differs from the spelling (학교 [학꾜]).
	ko: [0, 2, 4],
	// Spanish (#207): as Portuguese, the picture to let go of; the word is learnt with its article (el gato, el agua).
	es: [0, 2, 4],
	// Lithuanian (#206): as Russian, the picture to let go of; the word with its accent marks (lt-words' stress reading).
	lt: [0, 2, 4],
	// German: as Portuguese, the picture to let go of; a noun is learnt with its article (der Hund, die Katze, das Haus).
	de: [0, 2, 4],
	// English: as Malay, the picture to let go of; the word as it is written (IPA is never on a front).
	en: [0, 2, 4],
	// Italian (Italian plan I7): as Spanish, the picture to let go of; the noun with its article by its first sound (il
	// gatto, lo zaino, l'acqua).
	it: [0, 2, 4],
	// French: as Italian, the picture to let go of; the noun with its article (le chat, la maison), and where the article
	// is elided its gender after it (l'eau (f.), l'arbre (m.)).
	fr: [0, 2, 4]
};

/** The language profile that has stages, or null (other languages get Starter mode when #199 defines theirs). */
export function starterProfile(language: string | undefined): StarterProfile | null {
	const base = primaryLanguage(language ?? '');
	return Object.hasOwn(STARTER_THRESHOLDS, base) ? (base as StarterProfile) : null;
}

/** What the rule needs to know about the word itself: Japanese words usually written in kana stop at stage 4. */
export interface StarterWord {
	usuallyKana: boolean;
}

/** usuallyKanaOf: JMdict tags the first sense `uk` when the word is usually written in kana alone. */
export function usuallyKanaOf(entry: { senseGroups?: readonly { tags: readonly string[] }[] }): boolean {
	return (entry.senseGroups?.[0]?.tags ?? []).includes('uk');
}

/** The stage that is the word's normal card. */
export function finalStage(profile: StarterProfile, word: StarterWord): number {
	if (profile === 'ja' && word.usuallyKana) return 4;
	return STARTER_THRESHOLDS[profile].length;
}

/** One review of the card: its time and grade. */
export interface StarterReview {
	at: string;
	grade: ReviewGrade;
}

/** cardStarterReviews: the card's own reviews of an event list, as {at, grade}. */
export function cardStarterReviews(cardId: string, events: readonly ReviewEvent[]): StarterReview[] {
	const out: StarterReview[] = [];
	for (const event of events) {
		if (event?.payload?.cardId !== cardId) continue;
		out.push({ at: event.ts, grade: event.payload.grade });
	}
	return out;
}

export interface StarterProgress {
	stage: number;
	points: number;
	/** The last review moved the word up: its card shows the "New" note once. */
	justAdvanced: boolean;
}

function stageOfPoints(profile: StarterProfile, word: StarterWord, points: number): number {
	const thresholds = STARTER_THRESHOLDS[profile];
	let stage = 1;
	for (let s = 1; s <= thresholds.length; s++) if (thresholds[s - 1] <= points) stage = s;
	return Math.min(stage, finalStage(profile, word));
}

/**
 * replayStarter derives a word's stage from its card's reviews (contract starter/stages): replayed in time
 * order; a review with an unreadable time or a grade outside 1-4 is skipped.
 */
export function replayStarter(
	profile: StarterProfile,
	word: StarterWord,
	reviews: readonly StarterReview[]
): StarterProgress {
	const rows = reviews
		.map((r) => ({ ms: Date.parse(r.at), grade: r.grade }))
		.filter((r) => Number.isFinite(r.ms) && (r.grade === 1 || r.grade === 2 || r.grade === 3 || r.grade === 4))
		.sort((a, b) => a.ms - b.ms);
	const thresholds = STARTER_THRESHOLDS[profile];
	const gap = MIN_GAP_MINUTES * 60_000;
	let points = 0;
	let lastAt: number | null = null;
	let before = 1;
	for (const row of rows) {
		before = stageOfPoints(profile, word, points);
		if (row.grade >= 3) {
			if (lastAt === null || row.ms - lastAt >= gap) {
				points += 1;
				lastAt = row.ms;
			}
		} else if (row.grade === 1) {
			points = thresholds[Math.max(1, before - 1) - 1];
			lastAt = row.ms;
		}
	}
	const stage = stageOfPoints(profile, word, points);
	return { stage, points, justAdvanced: rows.length > 0 && stage > before };
}

/** What the front of a card shows at a stage (contract starter/stages, `stages`). */
export interface StageSpec {
	stage: number;
	/** The picture: always on the front, a hint behind the Hint control, or as the normal card has it (settings). */
	picture: 'shown' | 'hint' | 'normal';
	/**
	 * The large text: romanisation (Japanese romaji), the reading (kana, pinyin, Russian stress, a Portuguese or Spanish
	 * noun with its article) or the written word.
	 */
	main: 'romanisation' | 'reading' | 'written';
	/** The small text beside or above the main one. */
	annotation: 'none' | 'romanisation' | 'reading';
	/** The hint modes the stage forces (resolveHints' `forced`). */
	forced: Partial<Record<HintKind, HintMode>>;
}

const JA_STAGES: readonly StageSpec[] = [
	{
		stage: 1,
		picture: 'shown',
		main: 'romanisation',
		annotation: 'none',
		forced: { picture: 'always', reading: 'never' }
	},
	{
		stage: 2,
		picture: 'shown',
		main: 'reading',
		annotation: 'romanisation',
		forced: { picture: 'always', reading: 'never' }
	},
	{
		stage: 3,
		picture: 'shown',
		main: 'reading',
		annotation: 'none',
		forced: { picture: 'always', reading: 'never' }
	},
	{ stage: 4, picture: 'hint', main: 'reading', annotation: 'none', forced: { picture: 'hint', reading: 'never' } },
	{
		stage: 5,
		picture: 'hint',
		main: 'written',
		annotation: 'reading',
		forced: { picture: 'hint', reading: 'never' }
	},
	{ stage: 6, picture: 'normal', main: 'written', annotation: 'none', forced: {} }
];

const ZH_STAGES: readonly StageSpec[] = [
	{
		stage: 1,
		picture: 'shown',
		main: 'reading',
		annotation: 'none',
		forced: { picture: 'always', reading: 'never' }
	},
	{
		stage: 2,
		picture: 'shown',
		main: 'written',
		annotation: 'reading',
		forced: { picture: 'always', reading: 'never' }
	},
	{
		stage: 3,
		picture: 'hint',
		main: 'written',
		annotation: 'reading',
		forced: { picture: 'hint', reading: 'never' }
	},
	{ stage: 4, picture: 'hint', main: 'written', annotation: 'none', forced: { picture: 'hint', reading: 'hint' } },
	{ stage: 5, picture: 'normal', main: 'written', annotation: 'none', forced: {} }
];

// Russian (#724): the reading is the stressed word (ко́шка); no romanisation on cards (Russian plan, owner answer 9.2).
const RU_STAGES: readonly StageSpec[] = [
	{
		stage: 1,
		picture: 'shown',
		main: 'reading',
		annotation: 'none',
		forced: { picture: 'always', reading: 'never' }
	},
	{ stage: 2, picture: 'hint', main: 'reading', annotation: 'none', forced: { picture: 'hint', reading: 'never' } },
	{ stage: 3, picture: 'normal', main: 'written', annotation: 'none', forced: {} }
];

// Portuguese (#748): the "reading" is the word with its definite article (o gato, a casa, os óculos), from the entry's
// grammar; IPA is never on a front (Portuguese plan P8.5). The stages are Russian's, and Malay's (#210), whose
// "reading" is the written word, Spanish's (#207), whose reading is the noun with its article (el gato, el agua),
// and Lithuanian's (#206), whose reading is the word with its accent marks.
// Korean (#209): the written word, with its standard pronunciation (`pron`) in brackets below it where the sound
// differs from the spelling (학교 [학꾜]; 나무 alone); no romanisation (plan ruling 8.4). The thresholds are Russian's.
const KO_STAGES: readonly StageSpec[] = [
	{
		stage: 1,
		picture: 'shown',
		main: 'written',
		annotation: 'reading',
		forced: { picture: 'always', reading: 'never' }
	},
	{
		stage: 2,
		picture: 'hint',
		main: 'written',
		annotation: 'reading',
		forced: { picture: 'hint', reading: 'never' }
	},
	{ stage: 3, picture: 'normal', main: 'written', annotation: 'none', forced: {} }
];

const STAGES: Readonly<Record<StarterProfile, readonly StageSpec[]>> = {
	ja: JA_STAGES,
	zh: ZH_STAGES,
	ru: RU_STAGES,
	pt: RU_STAGES,
	ms: RU_STAGES,
	ko: KO_STAGES,
	es: RU_STAGES,
	lt: RU_STAGES,
	de: RU_STAGES,
	en: RU_STAGES,
	it: RU_STAGES,
	fr: RU_STAGES
};

const KANA_NORMAL: StageSpec = { stage: 4, picture: 'normal', main: 'reading', annotation: 'none', forced: {} };

/** stageSpec: the row of a stage (a stage past the word's final one is its final one). */
export function stageSpec(profile: StarterProfile, stage: number, word: StarterWord): StageSpec {
	const final = finalStage(profile, word);
	const s = Math.min(Math.max(1, Math.floor(stage)), final);
	if (profile === 'ja' && word.usuallyKana && s === final) return KANA_NORMAL;
	return STAGES[profile][s - 1];
}

/** Whether the stage is the word's normal card: no Starter front, the card as it always was. */
export function isNormalStage(profile: StarterProfile, stage: number, word: StarterWord): boolean {
	return stage >= finalStage(profile, word);
}

/** starterForcedHints: the hint modes a stage forces, for resolveHints. */
export function starterForcedHints(
	profile: StarterProfile,
	stage: number,
	word: StarterWord
): Partial<Record<HintKind, HintMode>> {
	return stageSpec(profile, stage, word).forced;
}

/** The entry fields a Starter front reads. */
export interface StarterEntryLike {
	language: string;
	written: string;
	readings: readonly { type: string; value: string }[];
	/** The entry's attrs: a Portuguese or Spanish noun's `grammar` gives its article. */
	attrs?: Readonly<Record<string, string>>;
}

/** What the front of a card shows at a stage: the main text, and a small annotation above it (ruby: furigana, pinyin) or below it. */
export interface StarterFront {
	main: string;
	/** The `lang` the main text is read in. */
	mainLang: string | undefined;
	annotation: string | null;
	annotationLang: string | null | undefined;
	/** Above the main text (furigana or pinyin over the word) or below it (romaji under kana); null without an annotation. */
	placement: 'above' | 'below' | null;
	/**
	 * Chinese at the pinyin-only stage: the answer shows the characters too, so they are seen before a later stage asks
	 * for them (owner's answer, 2026-12-29). Absent otherwise.
	 */
	writtenOnAnswer?: true;
}

type Slot = { text: string; lang: string | undefined };

function readingOf(entry: StarterEntryLike, type: string): Slot | null {
	const r = entry.readings.find((x) => x.type === type);
	return r ? { text: r.value, lang: readingLang(type, entry.language) } : null;
}

/** Whether a reading type shows (hidden romanisation, #284: useRomanisation().shows); the default shows all. */
type Shows = (type: string) => boolean;
const SHOW_ALL: Shows = () => true;

const ARTICLES = {
	pt: { m: 'o', f: 'a', mp: 'os', fp: 'as' },
	es: { m: 'el', f: 'la', mp: 'los', fp: 'las' }
} as const;

/**
 * withArticle: a Portuguese or Spanish noun with its definite article, from its `grammar` attr (pt-words, es-words).
 * Portuguese: o for a masculine, a for a feminine noun, os and as for a plural-only one (os óculos, as calças).
 * Spanish: el, la, los, las (las gafas); a feminine noun that begins with a stressed a takes el in the singular (el
 * agua, el águila: its IPA begins with ˈa, the h silent), never before an unstressed one (la abuela). A noun of common
 * gender (o/a estudante, el/la médico), a noun whose gender changes with its meaning (no gender in the data) and every
 * other word stay bare.
 */
export function withArticle(entry: StarterEntryLike): string {
	const grammar = wordGrammarOf(entry.attrs);
	if (grammar === null || grammar.pos !== 'noun' || (grammar.gender !== 'm' && grammar.gender !== 'f')) {
		return entry.written;
	}
	const es = primaryLanguage(entry.language) === 'es';
	const forms = es ? ARTICLES.es : ARTICLES.pt;
	const plural = grammar.number === 'plural-only';
	let article: string = forms[plural ? (grammar.gender === 'm' ? 'mp' : 'fp') : grammar.gender];
	if (es && !plural && grammar.gender === 'f' && startsWithStressedA(entry)) article = forms.m;
	return `${article} ${entry.written}`;
}

/**
 * withItalianArticle: an Italian noun with its definite article by its first sound, from its `grammar` attr (it-words):
 * il, lo, l', la, and i, gli, le for a plural-only noun (gli occhiali); l' joins the noun (l'acqua). A noun of common
 * gender, one whose gender changes with its meaning and every other word stay bare.
 */
export function withItalianArticle(entry: StarterEntryLike): string {
	const grammar = wordGrammarOf(entry.attrs);
	if (grammar === null || grammar.pos !== 'noun' || (grammar.gender !== 'm' && grammar.gender !== 'f')) {
		return entry.written;
	}
	const article = italianDefinite(entry.written, grammar.gender, grammar.number === 'plural-only');
	return joinArticle(article, entry.written);
}

/**
 * withFrenchArticle: a French noun with its definite article, from its `grammar` attr (fr-words): le, la, and l' joined
 * before a vowel or a mute h, followed by the gender, which l' hides (l'eau (f.), l'arbre (m.), l'hôtel (m.); an
 * aspirated h keeps le or la: le hibou, la hache); les and the gender for a plural-only noun (les lunettes (f.)). A noun
 * of common gender, one whose gender changes with its meaning and every other word stay bare.
 */
export function withFrenchArticle(entry: StarterEntryLike): string {
	const grammar = wordGrammarOf(entry.attrs);
	if (grammar === null || grammar.pos !== 'noun' || (grammar.gender !== 'm' && grammar.gender !== 'f')) {
		return entry.written;
	}
	const article = frenchDefinite(entry.written, grammar.gender, grammar.number === 'plural-only');
	if (article === 'le' || article === 'la') return `${article} ${entry.written}`;
	return `${joinArticle(article, entry.written)} (${grammar.gender}.)`;
}

/**
 * withGermanArticle: a German noun with its definite article, the first one of its first `article` reading
 * ("die Katze, die Katzen" gives die Katze; "der/das Teller" der Teller); a word without the reading stays bare.
 */
export function withGermanArticle(entry: StarterEntryLike): string {
	const line = entry.readings.find((r) => r.type === 'article')?.value ?? '';
	const article = articlesOf(line)[0];
	return article === undefined ? entry.written : `${article} ${entry.written}`;
}

function slotFor(
	profile: StarterProfile,
	entry: StarterEntryLike,
	what: 'romanisation' | 'reading' | 'written',
	shows: Shows
): Slot {
	const written: Slot = { text: entry.written, lang: studyLang(entry.language) };
	if (what === 'written') return written;
	// Japanese: the kana reading is shown as the dictionary stores it, so a loanword stays in katakana
	// (コーヒー) and is never converted to hiragana. Chinese: pinyin.
	// Hidden romanisation (#284): hidden romaji gives way to the kana; hidden pinyin to bopomofo when that shows,
	// else to the characters.
	if (what === 'romanisation' && shows('romaji')) return readingOf(entry, 'romaji') ?? written;
	if (profile === 'ja') return readingOf(entry, 'kana') ?? written;
	// Russian: the stressed word, written with U+0301 (ru-words' `stress` reading); Lithuanian: the word with its accent
	// marks (lt-words' `stress` reading: vaĩkas, rankà).
	if (profile === 'ru' || profile === 'lt') return readingOf(entry, 'stress') ?? written;
	// Portuguese and Spanish: a noun with its definite article; any other word as it is written.
	if (profile === 'pt' || profile === 'es') return { text: withArticle(entry), lang: written.lang };
	// German: a noun with the first article of its dictionary's article line (der Hund; der/das Teller gives der, the
	// line's first gender being the standard one); any other word as it is written.
	if (profile === 'de') return { text: withGermanArticle(entry), lang: written.lang };
	// Italian: a noun with its definite article by its first sound (il gatto, lo zaino, l'acqua).
	if (profile === 'it') return { text: withItalianArticle(entry), lang: written.lang };
	// French: a noun with its definite article (le chat, la maison), the gender after an elided one (l'eau (f.)).
	if (profile === 'fr') return { text: withFrenchArticle(entry), lang: written.lang };
	// Malay and English: the word as it is written (Malay has no readings or articles; an English front never shows
	// IPA, and English has no gendered article to learn with the noun).
	if (profile === 'ms' || profile === 'en') return written;
	// Korean: the standard pronunciation in brackets ([학꾜]); one that sounds as written is no reading to show.
	if (profile === 'ko') {
		const pron = entry.readings.find((r) => r.type === 'pron');
		if (pron === undefined || soundsAsWritten(pron, entry.written)) return written;
		return { text: `[${pron.value}]`, lang: readingLang('pron', entry.language) };
	}
	const type = ['pinyin', 'bopomofo'].find((t) => shows(t));
	return (type === undefined ? null : readingOf(entry, type)) ?? written;
}

/**
 * starterFront: what the front of the card shows at this stage, or null for the word's normal card. A
 * reading the entry lacks falls back to the written form, so a card is never empty.
 */
export function starterFront(
	profile: StarterProfile,
	stage: number,
	word: StarterWord,
	entry: StarterEntryLike,
	opts: { shows?: Shows } = {}
): StarterFront | null {
	if (isNormalStage(profile, stage, word) && !(profile === 'ja' && word.usuallyKana)) return null;
	const spec = stageSpec(profile, stage, word);
	const shows = opts.shows ?? SHOW_ALL;
	const main = slotFor(profile, entry, spec.main, shows);
	const note = spec.annotation === 'none' ? null : slotFor(profile, entry, spec.annotation, shows);
	const shown = note !== null && note.text !== main.text;
	const front: StarterFront = {
		main: main.text,
		mainLang: main.lang,
		annotation: shown ? note.text : null,
		annotationLang: shown ? note.lang : null,
		// Korean: the bracketed pronunciation stands below the word, never over it as ruby.
		placement: !shown ? null : spec.main === 'written' && profile !== 'ko' ? 'above' : 'below'
	};
	if (profile === 'zh' && main.text !== entry.written) front.writtenOnAnswer = true;
	return front;
}

/** The "New" note a card shows the first time its word reaches a stage: which change it announces. */
export type StageNote = 'kana' | 'katakana' | 'noRomaji' | 'pictureHint' | 'kanji' | 'hanzi' | 'noPinyin' | 'normal';

/**
 * stageNote names what changed on arriving at `stage` (null at stage 1: nothing came before). A loanword's
 * kana are katakana, so its note says so (the reading is the dictionary's, never converted).
 */
export function stageNote(
	profile: StarterProfile,
	stage: number,
	word: StarterWord,
	opts: { katakana?: boolean; shows?: Shows } = {}
): StageNote | null {
	const final = finalStage(profile, word);
	const s = Math.min(Math.max(1, Math.floor(stage)), final);
	if (s <= 1) return null;
	const shows = opts.shows ?? SHOW_ALL;
	let note: StageNote | null;
	if (profile === 'ja') {
		if (word.usuallyKana && s === final) return s === 4 ? 'normal' : null;
		note =
			(['kana', 'noRomaji', 'pictureHint', 'kanji', 'normal'] as const).map((n) =>
				n === 'kana' && opts.katakana ? 'katakana' : n
			)[s - 2] ?? null;
		// Hidden romaji (#284): the word started in kana, so neither change happened.
		if (!shows('romaji') && (note === 'kana' || note === 'katakana' || note === 'noRomaji')) return null;
		return note;
	}
	// Every language but Japanese and Chinese has only the picture to let go of.
	if (profile !== 'zh') return (['pictureHint', 'normal'] as const)[s - 2] ?? null;
	note = (['hanzi', 'pictureHint', 'noPinyin', 'normal'] as const)[s - 2] ?? null;
	// Hidden pinyin (#284): no pinyin was shown to take away; with no reading standing in the characters came first.
	if (note === 'noPinyin' && !shows('pinyin')) return null;
	if (note === 'hanzi' && !shows('pinyin') && !shows('bopomofo')) return null;
	return note;
}

// --- Settings -------------------------------------------------------------------------------------

/** Starter mode of a workspace: on or off, and whether it also applies to the learner's own cards. */
export interface StarterSettings {
	enabled: boolean;
	/** `base`: the Starter set only; `all`: every vocab card of the workspace. */
	scope: 'base' | 'all';
}

export const DEFAULT_STARTER: StarterSettings = { enabled: false, scope: 'base' };

/** readStarterSettings reads `settings.starter`: an absent or invalid member is the default (off, base set). */
export function readStarterSettings(settings: Record<string, unknown> | null | undefined): StarterSettings {
	const stored = settings?.[STARTER_SETTINGS_KEY];
	if (typeof stored !== 'object' || stored === null || Array.isArray(stored)) return { ...DEFAULT_STARTER };
	const s = stored as Record<string, unknown>;
	return {
		enabled: typeof s.enabled === 'boolean' ? s.enabled : DEFAULT_STARTER.enabled,
		scope: s.scope === 'all' || s.scope === 'base' ? s.scope : DEFAULT_STARTER.scope
	};
}

/** starterPatch: the merge patch (settings contract) that sets one or both members. */
export function starterPatch(change: Partial<StarterSettings>): Record<string, unknown> {
	return { [STARTER_SETTINGS_KEY]: { ...change } };
}

/** The deterministic id of the deck a language's Starter set is copied into. */
export function starterSetDeckId(language: string): string {
	return `d-starter-${starterProfile(language) ?? language.toLowerCase().replace(/[^a-z0-9]/g, '')}`;
}

/** appliesToCard: Starter mode touches a card when it is on and the card is in scope. */
export function starterAppliesTo(settings: StarterSettings, language: string, deckIds: readonly string[]): boolean {
	if (!settings.enabled || starterProfile(language) === null) return false;
	return settings.scope === 'all' || deckIds.includes(starterSetDeckId(language));
}
