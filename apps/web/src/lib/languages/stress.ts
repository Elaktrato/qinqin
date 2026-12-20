// Russian stress marks (#709, docs/contracts/languages/stress.json; plan ruling 8.4): the stressed form is Russian's
// reading, written in the word with a combining acute (U+0301) after the stressed vowel. Search and typed answers
// ignore the marks and take е for ё (foldStressYo). The Go side is server/internal/lang/stress.go; both read the
// fixture.

const ACUTE = '\u0301';
const GRAVE = '\u0300';
const VOWELS = 'аеёиоуыэюяАЕЁИОУЫЭЮЯ';
const COMBINING = /^\p{Mn}$/u;
const LETTER = /^\p{L}$/u;
const CYRILLIC = /^\p{Script=Cyrillic}$/u;

const isMark = (c: string) => COMBINING.test(c);
const inWord = (c: string) => LETTER.test(c) || isMark(c) || c === "'" || c === '-';

/** markWord: one word of markStress. */
function markWord(word: readonly string[]): string {
	const out: string[] = [];
	const marked = new Set<number>();
	let vowels = 0;
	let last = -1;
	for (const c of word) {
		if ((c === "'" || c === ACUTE) && last >= 0) marked.add(last);
		else if (isMark(c)) out.push(c);
		else {
			last = -1;
			if (VOWELS.includes(c)) {
				vowels++;
				last = out.length;
			}
			out.push(c);
		}
	}
	return out.map((c, i) => (marked.has(i) && vowels > 1 && c !== 'ё' && c !== 'Ё' ? c + ACUTE : c)).join('');
}

/**
 * markStress: a source's stress notation as marks: an apostrophe after the stressed vowel (OpenRussian's молоко')
 * becomes U+0301 after it, and a mark already given counts the same. Per word, a word of one vowel and ё get no mark,
 * two marks stay (variant stress), and a vowel marked twice gets one. An apostrophe after anything but a vowel stays
 * (д'Артаньян). The result is NFC.
 */
export function markStress(s: string): string {
	const chars = [...s.normalize('NFC')];
	let out = '';
	for (let i = 0; i < chars.length;) {
		if (!inWord(chars[i])) {
			out += chars[i++];
			continue;
		}
		let j = i;
		while (j < chars.length && inWord(chars[j])) j++;
		out += markWord(chars.slice(i, j));
		i = j;
	}
	return out;
}

/**
 * stripStress: the stress marks removed: U+0301 and U+0300 on a Cyrillic letter, also inside a composed letter (ѐ is
 * е). ё and й stay; marks on another script stay (café). The result is NFC.
 */
export function stripStress(s: string): string {
	let out = '';
	let base = '';
	for (const c of s.normalize('NFD')) {
		if (c === ACUTE || c === GRAVE) {
			if (base !== '' && CYRILLIC.test(base)) continue;
		} else if (!isMark(c)) base = c;
		out += c;
	}
	return out.normalize('NFC');
}

/** foldYo: ё written е, Ё written Е. */
export function foldYo(s: string): string {
	return s.replace(/ё/gu, 'е').replace(/Ё/gu, 'Е');
}

/** foldStressYo: what Russian search and typed answers compare: no stress marks, ё as е. Case is unchanged. */
export function foldStressYo(s: string): string {
	return foldYo(stripStress(s));
}
