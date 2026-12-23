// The search query normalisation of the server's language packs (server/internal/lang: Zh.SearchPlain, Ja.SearchPlain,
// Generic.SearchPlain), ported for the device's search (#455). docs/contracts/offline/search.json "plain" holds the
// cases the Go functions produce; search.test.ts checks this port against them.

import { stripAccents } from '#lib/languages/accents.ts';
import { folds } from '#lib/languages/profiles.ts';
import { foldYo, stripStress } from '#lib/languages/stress.ts';

/**
 * foldPlain: the generic pack's folding by the profile (lang.FoldPlain, #709): Russian stress marks, Lithuanian accents
 * (#206) and ё as е.
 */
export function foldPlain(lang: string, s: string): string {
	let out = s;
	if (folds(lang, 'stress')) out = stripStress(out);
	if (folds(lang, 'accents')) out = stripAccents(out);
	if (folds(lang, 'yo')) out = foldYo(out);
	return out;
}

// --- Chinese: pinyin.Plain ---

const MARKED: Record<string, string> = {
	a: 'āáǎà',
	e: 'ēéěè',
	i: 'īíǐì',
	o: 'ōóǒò',
	u: 'ūúǔù',
	ü: 'ǖǘǚǜ',
	n: 'ńňǹ',
	m: 'ḿ',
	ê: 'ếề'
};

const TONE_BASE: ReadonlyMap<string, string> = new Map(
	Object.entries(MARKED).flatMap(([base, marks]) => [...marks].map((m): [string, string] => [m, base]))
);

/** pinyinPlain: lower-case pinyin letters only; tones, spaces and apostrophes removed, ü, u: and v written v. */
export function pinyinPlain(s: string): string {
	let base = '';
	for (let r of s.toLowerCase()) {
		r = TONE_BASE.get(r) ?? r;
		if (r === 'ê') r = 'e';
		base += r;
	}
	base = base.replaceAll('u:', 'v').replaceAll('ü', 'v');
	let out = '';
	for (const r of base) if (r >= 'a' && r <= 'z') out += r;
	return out;
}

// --- Japanese: kana plain form and romaji ---

const KATAKANA_LO = 0x30a1;
const KATAKANA_HI = 0x30f6;
const FOLD = 0x60;
const OKURIGANA = '.-() ';

const KANA_ROMAJI: Record<string, string> = {
	あ: 'a',
	い: 'i',
	う: 'u',
	え: 'e',
	お: 'o',
	か: 'ka',
	き: 'ki',
	く: 'ku',
	け: 'ke',
	こ: 'ko',
	が: 'ga',
	ぎ: 'gi',
	ぐ: 'gu',
	げ: 'ge',
	ご: 'go',
	さ: 'sa',
	し: 'shi',
	す: 'su',
	せ: 'se',
	そ: 'so',
	ざ: 'za',
	じ: 'ji',
	ず: 'zu',
	ぜ: 'ze',
	ぞ: 'zo',
	た: 'ta',
	ち: 'chi',
	つ: 'tsu',
	て: 'te',
	と: 'to',
	だ: 'da',
	ぢ: 'ji',
	づ: 'zu',
	で: 'de',
	ど: 'do',
	な: 'na',
	に: 'ni',
	ぬ: 'nu',
	ね: 'ne',
	の: 'no',
	は: 'ha',
	ひ: 'hi',
	ふ: 'fu',
	へ: 'he',
	ほ: 'ho',
	ば: 'ba',
	び: 'bi',
	ぶ: 'bu',
	べ: 'be',
	ぼ: 'bo',
	ぱ: 'pa',
	ぴ: 'pi',
	ぷ: 'pu',
	ぺ: 'pe',
	ぽ: 'po',
	ま: 'ma',
	み: 'mi',
	む: 'mu',
	め: 'me',
	も: 'mo',
	や: 'ya',
	ゆ: 'yu',
	よ: 'yo',
	ら: 'ra',
	り: 'ri',
	る: 'ru',
	れ: 're',
	ろ: 'ro',
	わ: 'wa',
	ゐ: 'wi',
	ゑ: 'we',
	を: 'wo',
	ん: 'n',
	ゔ: 'vu',
	ぁ: 'a',
	ぃ: 'i',
	ぅ: 'u',
	ぇ: 'e',
	ぉ: 'o',
	ゃ: 'ya',
	ゅ: 'yu',
	ょ: 'yo'
};

const KANA_COMBOS: Record<string, string> = {
	きゃ: 'kya',
	きゅ: 'kyu',
	きょ: 'kyo',
	ぎゃ: 'gya',
	ぎゅ: 'gyu',
	ぎょ: 'gyo',
	しゃ: 'sha',
	しゅ: 'shu',
	しょ: 'sho',
	じゃ: 'ja',
	じゅ: 'ju',
	じょ: 'jo',
	ちゃ: 'cha',
	ちゅ: 'chu',
	ちょ: 'cho',
	にゃ: 'nya',
	にゅ: 'nyu',
	にょ: 'nyo',
	ひゃ: 'hya',
	ひゅ: 'hyu',
	ひょ: 'hyo',
	びゃ: 'bya',
	びゅ: 'byu',
	びょ: 'byo',
	ぴゃ: 'pya',
	ぴゅ: 'pyu',
	ぴょ: 'pyo',
	みゃ: 'mya',
	みゅ: 'myu',
	みょ: 'myo',
	りゃ: 'rya',
	りゅ: 'ryu',
	りょ: 'ryo',
	ふぁ: 'fa',
	ふぃ: 'fi',
	ふぇ: 'fe',
	ふぉ: 'fo'
};

const VOWELS = 'aeiou';
const VOWEL_KANA: Record<string, string> = { a: 'あ', e: 'え', i: 'い', o: 'お', u: 'う' };

function lastVowel(romaji: string): string {
	for (let i = romaji.length - 1; i >= 0; i--) if (VOWELS.includes(romaji[i])) return romaji[i];
	return '';
}

const PROLONGED: ReadonlyMap<string, string> = new Map(
	Object.entries(KANA_ROMAJI).flatMap(([kana, romaji]): [string, string][] => {
		const v = VOWEL_KANA[lastVowel(romaji)];
		return v === undefined ? [] : [[kana, v]];
	})
);

/** kanaPlain: katakana folded to hiragana, okurigana punctuation dropped, ー written as the vowel before it. */
export function kanaPlain(s: string): string {
	let out = '';
	let prev = '';
	for (const ch of s) {
		if (OKURIGANA.includes(ch)) continue;
		const cp = ch.codePointAt(0)!;
		const r = cp >= KATAKANA_LO && cp <= KATAKANA_HI ? String.fromCodePoint(cp - FOLD) : ch;
		if (r === 'ー') {
			const v = PROLONGED.get(prev);
			if (v !== undefined) {
				out += v;
				prev = v;
			}
			continue;
		}
		out += r;
		prev = r;
	}
	return out;
}

function containsKana(s: string): boolean {
	for (const ch of s) {
		const cp = ch.codePointAt(0)!;
		if ((cp >= 0x3041 && cp <= 0x309f) || (cp >= 0x30a1 && cp <= 0x30ff)) return true;
	}
	return false;
}

const UNINVERTIBLE = new Set(['ぁ', 'ぃ', 'ぅ', 'ぇ', 'ぉ', 'ゃ', 'ゅ', 'ょ', 'っ', 'ー', 'ゐ', 'ゑ', 'ぢ', 'づ']);

/** The romaji syllables and their kana, longest first (the inverse of the tables, as the Go pack builds it). */
const ROMAJI_SYLLABLES: [string, string][] = (() => {
	const m = new Map<string, string>();
	for (const [kana, romaji] of Object.entries(KANA_ROMAJI))
		if (!UNINVERTIBLE.has(kana) && !m.has(romaji)) m.set(romaji, kana);
	for (const [pair, romaji] of Object.entries(KANA_COMBOS)) if (!m.has(romaji)) m.set(romaji, pair);
	return [...m.entries()].sort((a, b) => b[0].length - a[0].length);
})();

const isConsonant = (c: string): boolean => c >= 'a' && c <= 'z' && !VOWELS.includes(c);

function nCloses(s: string, i: number): boolean {
	if (i + 1 === s.length) return true;
	const next = s[i + 1];
	return next === 'n' || next === "'" || (isConsonant(next) && next !== 'y');
}

/** romajiToKana: a lower-case romaji query as kana (the Go pack's rules); a query that is not romaji stays as written. */
export function romajiToKana(s: string): string {
	let out = '';
	let i = 0;
	while (i < s.length) {
		if (i + 1 < s.length && s[i] === s[i + 1] && s[i] !== 'n' && s[i] !== 'm' && isConsonant(s[i])) {
			out += 'っ';
			i++;
			continue;
		}
		if (s[i] === 'm' && i + 1 < s.length && 'bpm'.includes(s[i + 1])) {
			out += 'ん';
			i++;
			continue;
		}
		if (s.startsWith('tch', i)) {
			out += 'っ';
			i++;
			continue;
		}
		if (s[i] === 'n' && nCloses(s, i)) {
			out += 'ん';
			i++;
			if (i < s.length && s[i] === "'") i++;
			continue;
		}
		const sy = ROMAJI_SYLLABLES.find(([romaji]) => s.startsWith(romaji, i));
		if (sy === undefined) return s;
		out += sy[1];
		i += sy[0].length;
	}
	return out;
}

const PARTICLE_GREETINGS: Record<string, string> = { konnichiwa: 'こんにちは', konbanwa: 'こんばんは' };

/** jaSearchPlain: a kana query in its hiragana plain form, a romaji query in kana. */
export function jaSearchPlain(query: string): string {
	const q = query.trim().toLowerCase();
	const greeting = PARTICLE_GREETINGS[q];
	if (greeting !== undefined) return greeting;
	if (containsKana(q)) return kanaPlain(q);
	return romajiToKana(q);
}

/** jaNormalizeReading: Ja.NormalizeReading (kana, on and kun readings take the plain form; others lower case). */
export function jaNormalizeReading(type: string, value: string): string {
	return type === 'kana' || type === 'on' || type === 'kun' ? kanaPlain(value.toLowerCase()) : value.toLowerCase();
}

/** searchPlain: the language pack's SearchPlain (zh, ja; every other language lower-cases and folds: foldPlain). */
export function searchPlain(lang: string, query: string): string {
	switch (lang.toLowerCase()) {
		case 'zh':
			return pinyinPlain(query);
		case 'ja':
			return jaSearchPlain(query);
		default:
			return foldPlain(lang, query.toLowerCase());
	}
}

/** normalizeReading: the language pack's NormalizeReading (the form a reading's `plain` takes). */
export function normalizeReading(lang: string, type: string, value: string): string {
	switch (lang.toLowerCase()) {
		case 'zh':
			return type === 'pinyin' ? pinyinPlain(value) : value.toLowerCase();
		case 'ja':
			return jaNormalizeReading(type, value);
		default:
			return foldPlain(lang, value.toLowerCase());
	}
}
