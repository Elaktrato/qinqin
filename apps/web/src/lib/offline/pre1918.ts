// Russian spelling from before the 1918 reform in the device's search, ported from the server's
// lang.PreReformSearchSpellings and russianModernSpellings (server/internal/lang/pre1918.go). Most Russian books in
// public-domain libraries were printed before it: they write хлѣбъ for хлеб, міръ for мир, новаго for нового,
// разсказъ for рассказ. A query no tier finds as typed tries today's spellings (offline/search.ts).
// docs/contracts/offline/search.json "preReform" holds the cases the Go function produces; search.test.ts checks this
// port against them.

import { folds } from '#lib/languages/profiles.ts';
import { stripStress } from '#lib/languages/stress.ts';
import { goLower } from '#lib/languages/diacritics.ts';
import { writtenSpellings } from './spellings';

/** The spellings of one word at most (the Go side's maxOlderSpellings). */
const MAX_OLDER_SPELLINGS = 8;
/** The spellings of one query at most (the Go side's maxSpellings). */
const MAX_SPELLINGS = 32;

/** The letters the reform replaced, by today's letter. */
const PRE_REFORM_LETTERS: Readonly<Record<string, string>> = {
	ѣ: 'е',
	Ѣ: 'Е',
	і: 'и',
	І: 'И',
	ѳ: 'ф',
	Ѳ: 'Ф',
	ѵ: 'и',
	Ѵ: 'И'
};

/** The words whose ѣ became и, or whose ending the reform wrote otherwise. */
const PRE_REFORM_WORDS: Readonly<Record<string, string>> = {
	онѣ: 'они',
	однѣ: 'одни',
	однѣхъ: 'одних',
	однѣмъ: 'одним',
	однѣми: 'одними',
	ея: 'её',
	нея: 'неё'
};

/** The adjective and pronoun endings the reform wrote otherwise, each with today's endings in the order tried. */
const PRE_REFORM_ENDINGS: readonly { old: string; current: readonly string[] }[] = [
	{ old: 'аго', current: ['ого', 'его'] },
	{ old: 'яго', current: ['его'] },
	{ old: 'ыя', current: ['ые'] },
	{ old: 'ия', current: ['ие'] }
];

/** The prefixes the older spelling wrote with з before every voiceless consonant. */
const Z_PREFIXES = ['обез', 'без', 'чрез', 'через'];
const VOICELESS = 'кпстфхцчшщ';

const CYRILLIC = /^\p{Script=Cyrillic}$/u;
const LETTER = /^\p{L}$/u;
const UPPER = /^\p{Lu}$/u;

function isUpper(ch: string | undefined): boolean {
	return ch !== undefined && UPPER.test(ch);
}

/** withCase: the letter lower in the case of like, as Go's unicode.ToUpper (one code point for one). */
function withCase(lower: string, like: string): string {
	if (!isUpper(like)) return lower;
	const up = lower.toUpperCase();
	return [...up].length === 1 ? up : lower;
}

function hasCyrillic(s: string): boolean {
	return [...s].some((ch) => CYRILLIC.test(ch));
}

function joiner(ch: string | undefined): boolean {
	return ch === '-' || ch === '\u2011';
}

/** latinIInCyrillic: the letter at i stands beside a Cyrillic letter, before and after it or at a word's edge. */
function latinIInCyrillic(runes: readonly string[], i: number): boolean {
	const cyr = (j: number) => j >= 0 && j < runes.length && CYRILLIC.test(runes[j]);
	const edge = (j: number) => j < 0 || j >= runes.length || !LETTER.test(runes[j]);
	return (cyr(i - 1) && (cyr(i + 1) || edge(i + 1))) || (edge(i - 1) && cyr(i + 1));
}

/** modernLetters: ѣ і ѳ ѵ written as today, a Latin i in a Cyrillic word as и, a ъ ending the word or a part dropped. */
function modernLetters(s: string): string {
	const runes = [...s];
	let out = '';
	runes.forEach((r, i) => {
		const m = PRE_REFORM_LETTERS[r];
		if (m !== undefined) out += m;
		else if ((r === 'i' || r === 'I') && latinIInCyrillic(runes, i)) out += withCase('и', r);
		else if ((r === 'ъ' || r === 'Ъ') && i > 0 && (i + 1 === runes.length || joiner(runes[i + 1]))) return;
		else out += r;
	});
	return out;
}

/** modernEndings: s with its older ending written as today (-ия only when marked, none in an unmarked capital). */
function modernEndings(s: string, marked: boolean, capital: boolean): string[] {
	if (capital && !marked) return [];
	const runes = [...s];
	const lower = [...goLower(s)];
	for (const e of PRE_REFORM_ENDINGS) {
		if (e.old === 'ия' && !marked) continue;
		const old = [...e.old];
		if (lower.length < old.length + 2 || lower.slice(lower.length - old.length).join('') !== e.old) continue;
		const stem = runes.slice(0, runes.length - old.length);
		return e.current.map((c) => stem.join('') + [...c].map((r, j) => withCase(r, runes[stem.length + j])).join(''));
	}
	return [];
}

/** modernPrefix: each зс written сс, and a prefix's з (at the start or after не) as с before a voiceless consonant. */
function modernPrefix(s: string): string {
	const runes = [...s];
	const lower = [...goLower(s)];
	const out = [...runes];
	for (let i = 0; i + 1 < lower.length; i++)
		if (lower[i] === 'з' && lower[i + 1] === 'с') out[i] = withCase('с', runes[i]);
	const starts = lower.join('').startsWith('не') ? [0, 2] : [0];
	for (const at of starts) {
		const rest = lower.slice(at).join('');
		for (const p of Z_PREFIXES) {
			const n = [...p].length;
			if (rest.startsWith(p) && lower.length > at + n + 1 && VOICELESS.includes(lower[at + n])) {
				out[at + n - 1] = withCase('с', runes[at + n - 1]);
				return out.join('');
			}
		}
	}
	return out.join('');
}

/** likeCase: w with each letter in the case of like's letter at its place. */
function likeCase(w: string, like: string): string {
	const lr = [...like];
	return [...w].map((r, i) => (i < lr.length ? withCase(r, lr[i]) : r)).join('');
}

/** russianModernSpellings: the spellings of today a word printed before the 1918 reform may stand for. */
function russianModernSpellings(s: string): string[] {
	if (!hasCyrillic(s) || /[їєґў]/u.test(goLower(s))) return [];
	const out: string[] = [];
	const add = (c: string) => {
		if (c !== '' && c !== s && !c.includes(' ') && !out.includes(c) && out.length < MAX_OLDER_SPELLINGS)
			out.push(c);
	};
	const word = PRE_REFORM_WORDS[goLower(s)];
	if (word !== undefined) add(likeCase(word, s));
	const base = modernLetters(s);
	add(base);
	const ended = modernEndings(base, base !== s, isUpper([...s][0]));
	ended.forEach(add);
	for (const c of [base, ...ended]) add(modernPrefix(c));
	return out;
}

/**
 * preReformSearchSpellings: in a language whose profile folds pre1918 (Russian), the spellings of today a search
 * query printed before the 1918 reform may stand for: those of the query without stress marks and in lower case,
 * then each with its other written spellings. Never the query itself, at most MAX_SPELLINGS; none in another language.
 */
export function preReformSearchSpellings(language: string, query: string): string[] {
	if (!folds(language, 'pre1918') || query === '') return [];
	const plain = stripStress(query);
	const bases: string[] = [];
	for (const s of [plain, goLower(plain)])
		for (const c of russianModernSpellings(s)) if (!bases.includes(c)) bases.push(c);
	const out: string[] = [];
	const add = (c: string) => {
		if (c !== query && !out.includes(c) && out.length < MAX_SPELLINGS) out.push(c);
	};
	bases.forEach(add);
	// In turns, as the Go side: a first spelling that is no word (обезпечение) leaves room for the next one's (Обеспечение).
	const written = bases.map((c) => writtenSpellings(language, c));
	for (let turn = 0; written.some((ws) => turn < ws.length); turn++)
		for (const ws of written) if (turn < ws.length) add(ws[turn]);
	return out;
}
