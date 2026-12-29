// CC-CEDICT's in-gloss markup as a learner reads it: a reference "個|个[ge4]" (traditional|simplified[pinyin]) or
// "本[ben3]" shows its simplified form only, and a gloss that is only a measure-word note ("CL:個|个[ge4],份[fen4]")
// becomes its measure words, for the caller to label. The stored gloss is never changed (docs/contracts/senses
// units keep the dictionary's text); this is display only.

// trad|simp[pinyin] or word[pinyin]: Han characters, then numbered pinyin (every syllable carries its tone digit).
const REF = /([\p{Script=Han}·]+)(?:\|([\p{Script=Han}·]+))?\[[A-Za-z:]+[1-5](?: [A-Za-z:]+[1-5])*\]/gu;
const MEASURE_NOTE = /^CL:\s*(.+)$/u;
const INLINE_NOTE = /\s*\(CL:[^()]*\)/gu;

/** The gloss with each CEDICT reference shown as its simplified word; other text is left as it is. */
export function plainCedict(text: string): string {
	return text.replace(REF, (_m, first: string, second: string | undefined) => second ?? first);
}

/** The measure words of a gloss that is a CL note ("CL:個|个[ge4],份[fen4]" → ["个", "份"]), else null. */
export function measureNote(text: string): string[] | null {
	const m = MEASURE_NOTE.exec(text.trim());
	if (m === null) return null;
	const words = plainCedict(m[1])
		.split(/[,，]/u)
		.map((w) => w.trim())
		.filter((w) => w !== '');
	return words.length > 0 ? [...new Set(words)] : null;
}

/** A gloss as shown: an inline "(CL:…)" note dropped (the note line says it) and references made plain. */
export function shownGloss(text: string): string {
	return plainCedict(text.replace(INLINE_NOTE, ''));
}
