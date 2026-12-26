// Hangul syllables and conjoining jamo (Unicode §3.12) for the lemmatizer's jamo tables (format 3, Korean #209;
// docs/contracts/lemma/README.md "Jamo tables"): server/internal/lemma/jamo.go, the same functions.

const S_BASE = 0xac00;
const L_BASE = 0x1100;
const V_BASE = 0x1161;
const T_BASE = 0x11a7;
const L_COUNT = 19;
const V_COUNT = 21;
const T_COUNT = 28;
const S_COUNT = L_COUNT * V_COUNT * T_COUNT;

/** decompose takes every precomposed Hangul syllable apart into its conjoining jamo (갔 → ᄀ ᅡ ᆻ). */
export function decompose(s: string): string {
	let out = '';
	for (const ch of s) {
		const c = ch.codePointAt(0)!;
		if (c < S_BASE || c >= S_BASE + S_COUNT) {
			out += ch;
			continue;
		}
		const i = c - S_BASE;
		out += String.fromCharCode(
			L_BASE + Math.floor(i / (V_COUNT * T_COUNT)),
			V_BASE + Math.floor((i % (V_COUNT * T_COUNT)) / T_COUNT)
		);
		if (i % T_COUNT !== 0) out += String.fromCharCode(T_BASE + (i % T_COUNT));
	}
	return out;
}

/** compose joins a leading consonant and a vowel, and a trailing consonant after them, into the syllable (ᄀ ᅡ ᆻ → 갔). */
export function compose(s: string): string {
	const cs = [...s].map((ch) => ch.codePointAt(0)!);
	let out = '';
	for (let i = 0; i < cs.length; i++) {
		const l = cs[i];
		const v = cs[i + 1];
		if (l < L_BASE || l >= L_BASE + L_COUNT || v === undefined || v < V_BASE || v >= V_BASE + V_COUNT) {
			out += String.fromCodePoint(l);
			continue;
		}
		let syl = S_BASE + ((l - L_BASE) * V_COUNT + (v - V_BASE)) * T_COUNT;
		i++;
		const t = cs[i + 1];
		if (t !== undefined && t > T_BASE && t < T_BASE + T_COUNT) {
			syl += t - T_BASE;
			i++;
		}
		out += String.fromCharCode(syl);
	}
	return out;
}
