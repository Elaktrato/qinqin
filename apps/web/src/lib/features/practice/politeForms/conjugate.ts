// The polite present and past of a Korean verb or adjective from its class (Korean plan K19; docs/contracts/drills/
// README.md, "Grammar drills"): the 아/어 form (먹어, 가, 와, 해, 더워, 들어, 지어, 몰라, 그래, 써), then -요 for the polite
// present (해요체) and the 아/어 form with ㅆ and -어요 for the polite past (먹었어요, 갔어요, 했어요). The classes are the
// regular verbs (ㄹ-final ones are regular before -아/어), 하다, and the irregular ㅂ, ㄷ, ㅅ, 르, ㅎ and 으 classes. The
// wrong forms are the mistakes a beginner makes: an irregular verb conjugated as a regular one (덥어요, 듣어요), the
// other vowel (먹아요, 예빠요), the stem with -요 alone (되요, 마시요; 됬어요), a vowel left uncontracted where Korean always
// contracts (가아요, 켜어요, 바쁘아요), and the other tense. None of them is a standard spelling (보아요, 배우어요,
// 마시어요, 되어요 and 하여요 are, and the drill never offers them), and none a spelling common in speech: 바뻐요, 아퍼요
// (a ㅡ stem after ㅏ or ㅗ with 어) are said all the time, so those stems get 바쁘아요 instead, and 가까와요 (the
// spelling before 1988) is not offered either: 가깝다 gets 가깝어요. Pure.

import { composeSyllable, decomposeSyllable, type SyllableParts } from '#lib/languages/hangul.ts';

/** The classes a verb of the drill data has. */
export const VERB_CLASSES = ['regular', 'ㄹ', '하', 'ㅂ', 'ㄷ', 'ㅅ', '르', 'ㅎ', '으'] as const;
export type VerbClass = (typeof VERB_CLASSES)[number];

/** The tenses the drill asks. */
export const POLITE_TENSES = ['present', 'past'] as const;
export type PoliteTense = (typeof POLITE_TENSES)[number];

/** The vowels after which the ending is -아 (bright vowels); after any other, -어. */
const BRIGHT = new Set(['ㅏ', 'ㅗ', 'ㅑ']);

/** A vowel-final stem's last vowel contracted with -어/-아 (오 + 아 → 와; 가 + 아 → 가). */
const CONTRACT: Readonly<Record<string, string>> = {
	ㅏ: 'ㅏ',
	ㅓ: 'ㅓ',
	ㅕ: 'ㅕ',
	ㅐ: 'ㅐ',
	ㅔ: 'ㅔ',
	ㅗ: 'ㅘ',
	ㅜ: 'ㅝ',
	ㅣ: 'ㅕ',
	ㅚ: 'ㅙ'
};

const parts = (s: string): SyllableParts[] | null => {
	const out: SyllableParts[] = [];
	for (const ch of s) {
		const p = decomposeSyllable(ch);
		if (p === null) return null;
		out.push(p);
	}
	return out.length === 0 ? null : out;
};

const join = (ps: readonly SyllableParts[]): string | null => {
	let out = '';
	for (const p of ps) {
		const ch = composeSyllable(p.initial, p.medial, p.final);
		if (ch === null) return null;
		out += ch;
	}
	return out;
};

/** The stem's syllables (the dictionary form without -다), or null. */
function stemOf(verb: string): SyllableParts[] | null {
	if (!verb.endsWith('다') || verb.length < 2) return null;
	return parts(verb.slice(0, -1));
}

const ending = (medial: string, flip: boolean): string => (BRIGHT.has(medial) !== flip ? '아' : '어');

/** A consonant-final or uncontracting stem + 아/어, the vowel by the stem's last vowel. */
function plain(stem: readonly SyllableParts[], flip: boolean): string | null {
	const s = join(stem);
	return s === null ? null : s + ending(stem[stem.length - 1].medial, flip);
}

/** The regular 아/어 form: a consonant-final stem takes 아/어, a vowel-final one contracts (가, 와, 배워, 마셔, 돼). */
function regular(stem: readonly SyllableParts[], flip: boolean): string | null {
	const last = stem[stem.length - 1];
	if (last.final !== '') return plain(stem, flip);
	if (last.medial === 'ㅟ' || last.medial === 'ㅢ') return flip ? null : plain(stem, false);
	// The vowels that take no other ending: 가 is never 거; only ㅜ (배워, 배와) has a learner's other vowel.
	if (flip && last.medial !== 'ㅜ') return null;
	const medial = flip ? 'ㅘ' : CONTRACT[last.medial];
	if (medial === undefined) return null;
	return join([...stem.slice(0, -1), { ...last, medial }]);
}

/**
 * infinitive: the 아/어 form of a verb of a class (`flip` takes the other vowel, a learner's mistake), or null where the
 * verb does not fit the class or the class has no such mistake.
 */
export function infinitive(verb: string, cls: VerbClass, flip = false): string | null {
	const stem = stemOf(verb);
	if (stem === null) return null;
	const last = stem[stem.length - 1];
	const before = stem.slice(0, -1);
	switch (cls) {
		case 'regular':
			// A stem in ㅡ is the 으 class, in 르 the 르 class, in ㅂ, ㄷ, ㅅ or ㅎ said to be regular only by the data.
			if (last.medial === 'ㅡ' && last.final === '') return null;
			return regular(stem, flip);
		case 'ㄹ':
			return last.final === 'ㄹ' ? plain(stem, flip) : null;
		case '하':
			if (flip || last.initial !== 'ㅎ' || last.medial !== 'ㅏ' || last.final !== '') return null;
			return join([...before, { ...last, medial: 'ㅐ' }]);
		case 'ㅂ': {
			if (last.final !== 'ㅂ') return null;
			const open = join([...before, { ...last, final: '' }]);
			// 돕다 and 곱다 (one syllable in ㅗ) take 와; every other ㅂ verb 워.
			const wa = stem.length === 1 && last.medial === 'ㅗ';
			// 가까와요, 고마와요 (a longer stem in ㅏ or ㅗ with 와) was the standard spelling before 1988 and is still
			// seen on old signs, so it is no mistake to offer (mistakes() has 가깝어요 instead).
			if (flip && stem.length > 1 && (last.medial === 'ㅏ' || last.medial === 'ㅗ')) return null;
			return open === null ? null : open + (wa !== flip ? '와' : '워');
		}
		case 'ㄷ':
			return last.final === 'ㄷ' ? plain([...before, { ...last, final: 'ㄹ' }], flip) : null;
		case 'ㅅ': {
			if (last.final !== 'ㅅ') return null;
			const open = join([...before, { ...last, final: '' }]);
			return open === null ? null : open + ending(last.medial, flip);
		}
		case '르': {
			if (last.initial !== 'ㄹ' || last.medial !== 'ㅡ' || last.final !== '' || before.length === 0) return null;
			const prev = before[before.length - 1];
			if (prev.final !== '') return null;
			const head = join([...before.slice(0, -1), { ...prev, final: 'ㄹ' }]);
			return head === null ? null : head + (ending(prev.medial, flip) === '아' ? '라' : '러');
		}
		case 'ㅎ': {
			if (flip || last.final !== 'ㅎ') return null;
			const medial = last.medial === 'ㅑ' ? 'ㅒ' : last.medial === 'ㅏ' || last.medial === 'ㅓ' ? 'ㅐ' : '';
			return medial === '' ? null : join([...before, { ...last, medial, final: '' }]);
		}
		case '으': {
			if (last.medial !== 'ㅡ' || last.final !== '') return null;
			// One syllable (쓰다, 크다) takes 어 and has no other vowel a learner picks; after ㅏ or ㅗ the other vowel
			// (바뻐요, 아퍼요) is common in casual speech, so it is no mistake to offer (mistakes() has 바쁘아요 instead).
			const prev = before.at(-1);
			if (flip && (prev === undefined || BRIGHT.has(prev.medial))) return null;
			const medial = prev !== undefined && BRIGHT.has(prev.medial) !== flip ? 'ㅏ' : 'ㅓ';
			return join([...before, { ...last, medial }]);
		}
	}
}

/** The polite present of an 아/어 form: 먹어 → 먹어요. */
export const presentOf = (inf: string): string => `${inf}요`;

/** The polite past of an 아/어 form: 먹어 → 먹었어요, 가 → 갔어요 (its last syllable takes ㅆ). */
export function pastOf(inf: string): string | null {
	const ps = parts(inf);
	if (ps === null) return null;
	const last = ps[ps.length - 1];
	if (last.final !== '') return null;
	const s = join([...ps.slice(0, -1), { ...last, final: 'ㅆ' }]);
	return s === null ? null : `${s}어요`;
}

/** The polite form of a verb of a class in a tense, or null where the verb does not fit the class. */
export function politeForm(verb: string, cls: VerbClass, tense: PoliteTense): string | null {
	const inf = infinitive(verb, cls);
	if (inf === null) return null;
	return tense === 'present' ? presentOf(inf) : pastOf(inf);
}

const inTense = (inf: string | null, tense: PoliteTense): string | null =>
	inf === null ? null : tense === 'present' ? presentOf(inf) : pastOf(inf);

/** The stem with ㅆ and -어요, as if it took no vowel (됬어요, 마싰어요). */
function stemPast(stem: readonly SyllableParts[]): string | null {
	const last = stem[stem.length - 1];
	if (last.final !== '') return null;
	const s = join([...stem.slice(0, -1), { ...last, final: 'ㅆ' }]);
	return s === null ? null : `${s}어요`;
}

/**
 * The mistakes of a verb's form in a tense, most telling first (not yet filtered against the right form): the verb
 * as a regular one, the other vowel, the stem with -요, the uncontracted vowel, and a half-irregular form (ㅎ dropped
 * without the vowel change: 빨가요; ㅅ dropped and contracted: 져요).
 */
export function mistakes(verb: string, cls: VerbClass, tense: PoliteTense): string[] {
	const stem = stemOf(verb);
	if (stem === null) return [];
	const last = stem[stem.length - 1];
	const before = stem.slice(0, -1);
	const out: (string | null)[] = [];
	const regularised = (): string | null => {
		if (cls === '하') return join(stem);
		if (cls === '르') {
			// 으 dropped, but no second ㄹ: 모르다 → 모라요, 부르다 → 부러요.
			const prev = before.at(-1);
			const head = join(before);
			if (prev === undefined || head === null) return null;
			return head + (BRIGHT.has(prev.medial) ? '라' : '러');
		}
		// ㅂ, ㄷ, ㅅ, ㅎ, 으: the stem as it is, with 아/어 by its last vowel (덥어, 듣어, 짓어, 그렇어, 쓰어).
		return plain(stem, false);
	};
	if (cls !== 'regular' && cls !== 'ㄹ') {
		const r = regularised();
		// 하다 as a regular verb: 공부하요 (its past, 공부핬어요, is no learner's form).
		if (cls === '하') out.push(r === null || tense === 'past' ? null : `${r}요`);
		else out.push(inTense(r, tense));
	}
	if (cls === 'regular' && (last.final === 'ㅂ' || last.final === 'ㄷ' || last.final === 'ㅅ')) {
		// A regular verb in ㅂ, ㄷ or ㅅ conjugated as an irregular one: 입다 → 이워요, 닫다 → 달아요, 웃다 → 우어요.
		out.push(inTense(infinitive(verb, last.final), tense));
	}
	if (cls === 'ㅎ') {
		// ㅎ dropped, the vowel contracted as a regular stem's: 빨갛다 → 빨가요, 그렇다 → 그러요.
		out.push(inTense(join([...before, { ...last, final: '' }]), tense));
	}
	if (cls === 'ㅅ') {
		// ㅅ dropped and the vowels contracted: 짓다 → 져요, 낫다 → 나요.
		out.push(inTense(regular([...before, { ...last, final: '' }], false), tense));
	}
	if (cls === '으' && before.length > 0 && BRIGHT.has(before[before.length - 1].medial)) {
		// The ㅡ left uncontracted with the 아 of the vowel before it: 바쁘아요, 아프았어요.
		const s = join(stem);
		out.push(s === null ? null : inTense(`${s}아`, tense));
	}
	out.push(inTense(infinitive(verb, cls, true), tense));
	if (cls === 'ㅂ') {
		// The ㅂ kept with the other vowel: 가깝어요, 덥아요 (where 가까와요 is not offered).
		out.push(inTense(plain(stem, true), tense));
	}
	const vowelFinal = last.final === '';
	if (tense === 'present') {
		// The stem with -요 alone: 먹요, 되요, 마시요, 쓰요 (not a stem in ㅏ, ㅓ, ㅕ, ㅐ or ㅔ, where it is right).
		const bare =
			(cls === 'regular' || cls === 'ㄹ' || cls === '으') && !(vowelFinal && 'ㅏㅓㅕㅐㅔ'.includes(last.medial));
		if (bare) out.push(`${join(stem)}요`);
	} else if (cls === 'regular' && vowelFinal && last.medial === 'ㅚ') {
		// 됬어요 for 됐어요.
		out.push(stemPast(stem));
	}
	if (cls === 'regular' && vowelFinal && 'ㅏㅓㅕ'.includes(last.medial)) {
		// 가아요, 서어요, 켜어요: Korean always contracts these.
		out.push(inTense(plain(stem, false), tense));
	}
	if (tense === 'past') {
		// The past without its -어: 먹었요.
		const past = politeForm(verb, cls, 'past');
		if (past !== null) out.push(`${past.slice(0, -2)}요`);
	}
	return out.filter((m): m is string => m !== null);
}
