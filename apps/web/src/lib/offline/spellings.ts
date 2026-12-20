// The written spellings of a search query in an alphabetic language, ported from the server's lang.WrittenSpellings
// and lang.WrittenPrefixes (server/internal/lang/spelling.go) for the device's search. A dictionary stores Haus and
// Straße; a learner types haus, or Strasse on a keyboard without ß; in Russian еще for ещё and молоко́ for молоко.
// docs/contracts/offline/search.json "spellings" holds the cases the Go functions produce; search.test.ts checks this
// port against them.

import { folds, profileOf } from '#lib/languages/profiles.ts';
import { stripStress } from '#lib/languages/stress.ts';

const MAX_SPELLINGS = 32;
const MAX_PREFIXES = 8;
/** The fewest code points a query needs before search also finds the words it begins. */
export const MIN_WRITTEN_PREFIX = 2;

/** The spellings of е and ё as each other (Russian writes ё as е in most texts, #709). */
const YO_TRANSCRIPTIONS: readonly (readonly [string, string])[] = [
	['е', 'ё'],
	['ё', 'е'],
	['Е', 'Ё'],
	['Ё', 'Е']
];

/** The spellings of the letters German writes without them, in the order they are tried. */
const GERMAN_TRANSCRIPTIONS: readonly (readonly [string, string])[] = [
	['ae', 'ä'],
	['oe', 'ö'],
	['ue', 'ü'],
	['Ae', 'Ä'],
	['Oe', 'Ö'],
	['Ue', 'Ü'],
	['ss', 'ß'],
	['ß', 'ss']
];

/** alphabetic: a language with a profile of its own that is not Han (de, es, ko, ru), as the server's lang.alphabetic. */
function alphabetic(language: string): boolean {
	const p = profileOf(language);
	return p.code !== '*' && p.script !== 'han';
}

/** capitalise: the first letter upper-cased, as Go's unicode.ToUpper (one code point for one: ß stays ß). */
function capitalise(s: string): string {
	const first = s.codePointAt(0);
	if (first === undefined) return s;
	const ch = String.fromCodePoint(first);
	const upper = ch.toUpperCase();
	return ([...upper].length === 1 ? upper : ch) + s.slice(ch.length);
}

/** transcribe: every spelling of s with any of its transcriptions (German, or е/ё) replaced, s itself first. */
function transcribe(
	s: string,
	transcriptions: readonly (readonly [string, string])[] = GERMAN_TRANSCRIPTIONS
): string[] {
	let out = [''];
	for (let i = 0; i < s.length;) {
		const tr = transcriptions.find(([from]) => s.startsWith(from, i));
		if (tr === undefined) {
			const ch = String.fromCodePoint(s.codePointAt(i)!);
			out = out.map((o) => o + ch);
			i += ch.length;
			continue;
		}
		out = out.flatMap((o) => [o + tr[0], o + tr[1]]).slice(0, MAX_SPELLINGS);
		i += tr[0].length;
	}
	return out;
}

/** transcribeAll: s with every German transcription replaced. */
function transcribeAll(s: string): string {
	let out = '';
	for (let i = 0; i < s.length;) {
		const tr = GERMAN_TRANSCRIPTIONS.find(([from]) => s.startsWith(from, i));
		if (tr === undefined) {
			const ch = String.fromCodePoint(s.codePointAt(i)!);
			out += ch;
			i += ch.length;
		} else {
			out += tr[1];
			i += tr[0].length;
		}
	}
	return out;
}

/**
 * goLower: lower case one code point at a time, as Go's strings.ToLower: İ is i (JavaScript writes i̇), a final Σ is
 * σ (JavaScript writes ς in context).
 */
function goLower(s: string): string {
	let out = '';
	for (const ch of s) out += String.fromCodePoint(ch.toLowerCase().codePointAt(0)!);
	return out;
}

/** writtenSpellings: the other spellings a query may mean as a written form, best first, without the query itself. */
export function writtenSpellings(language: string, query: string): string[] {
	if (!alphabetic(language) || query === '') return [];
	const lower = goLower(query);
	const out: string[] = [];
	const add = (s: string) => {
		if (s !== query && !out.includes(s) && out.length < MAX_SPELLINGS) out.push(s);
	};
	let cased = [query, lower, capitalise(lower)];
	// The written forms carry no stress marks: each case form without them (Russian).
	if (folds(language, 'stress')) cased = cased.map(stripStress);
	cased.forEach(add);
	if (folds(language, 'umlauts')) {
		// Each case form fully spelled out first (fussgaengerue is Fußgängerü), then the mixes.
		for (const s of cased) add(transcribeAll(s));
		for (const s of cased) transcribe(s).forEach(add);
	}
	if (folds(language, 'yo')) for (const s of cased) transcribe(s, YO_TRANSCRIPTIONS).forEach(add);
	return out;
}

/** writtenPrefixes: the spellings whose written forms a query begins (none for a Han language or a short query). */
export function writtenPrefixes(language: string, query: string): string[] {
	if (!alphabetic(language) || [...query].length < MIN_WRITTEN_PREFIX) return [];
	return [query, ...writtenSpellings(language, query)].slice(0, MAX_PREFIXES);
}
