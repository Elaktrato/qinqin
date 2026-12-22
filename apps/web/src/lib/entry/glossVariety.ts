// The variety label of one sense (#745, Portuguese plan P8): pt-words' meaning packs keep Wiktionary's labels as text
// at the start of a gloss ("(Brazil) bus", "(Brasilien, abwertend) Prostituierte"; plan ruling P2.5). A leading note
// that names Brazil marks the sense as Brazilian: the word page shows a "Brazil" label in the interface language and
// the gloss without that word (its other labels stay: "(derogatory) prostitute"). A note of Portugal stays text (the
// norm taught needs no label), and so does a note elsewhere in the gloss.

const LEADING = /^\s*\(([^()]*)\)\s*/u;
/** The words of a note that name Brazil, lower case: English and German Wiktionary's. */
const BRAZIL = new Set(['brazil', 'brazilian', 'brasilien', 'brasilianisch']);

/** glossVariety: whether a gloss's leading note names Brazil, and the gloss without that word. */
export function glossVariety(gloss: string): { brazil: boolean; text: string } {
	const m = LEADING.exec(gloss);
	if (m === null) return { brazil: false, text: gloss };
	const items = m[1].split(/([,;])/u);
	const kept: string[] = [];
	let brazil = false;
	for (let i = 0; i < items.length; i += 2) {
		const item = items[i].trim();
		if (BRAZIL.has(item.toLowerCase())) brazil = true;
		else if (item !== '') kept.push(item);
	}
	if (!brazil) return { brazil: false, text: gloss };
	const rest = gloss.slice(m[0].length);
	return { brazil: true, text: kept.length === 0 ? rest : `(${kept.join(', ')}) ${rest}` };
}
