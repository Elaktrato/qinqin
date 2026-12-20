// Minimal pairs of European Portuguese (#735; Portuguese plan ruling 8.6): words that differ only in their accents,
// tilde or cedilla, where the marks make another word, chosen and reviewed by agents acting as native European
// Portuguese teachers (docs/contracts/languages/REVIEW.md). A typed answer must keep the marks that tell these apart
// (typedSpelling.ts typedSlip), even when the dictionary lists only one of them as a headword: most of these are
// inflected forms (está, têm, pôde, dê) that the dictionary's headwords do not show until the form index (plan P3).
// Spellings from before 1990 (pára, pêlo) are left out: today they are the same word. The project's own selection,
// CC BY 4.0.

const PT: readonly (readonly string[])[] = [
	['a', 'à'],
	['as', 'às'],
	['aquele', 'àquele'],
	['aquela', 'àquela'],
	['aqueles', 'àqueles'],
	['aquelas', 'àquelas'],
	['aquilo', 'àquilo'],
	['e', 'é'],
	['esta', 'está'],
	['estas', 'estás'],
	['por', 'pôr'],
	['pode', 'pôde'],
	['tem', 'têm'],
	['vem', 'vêm'],
	['contem', 'contém', 'contêm'],
	['obtém', 'obtêm'],
	['mantém', 'mantêm'],
	['detém', 'detêm'],
	['pais', 'país'],
	['nos', 'nós'],
	['vos', 'vós'],
	['da', 'dá'],
	['das', 'dás'],
	['de', 'dê'],
	['se', 'sé', 'sê'],
	['mas', 'más'],
	['porque', 'porquê'],
	['que', 'quê'],
	['avó', 'avô'],
	['bebe', 'bebé'],
	['pratica', 'prática'],
	['publico', 'público'],
	['duvida', 'dúvida'],
	['fabrica', 'fábrica'],
	['secretaria', 'secretária'],
	['maca', 'maça', 'maçã'],
	['caca', 'caça'],
	['faca', 'faça'],
	['manha', 'manhã'],
	['saia', 'saía'],
	['sai', 'saí'],
	['la', 'lá'],
	['ate', 'até']
];

const PAIRS: Readonly<Record<string, readonly (readonly string[])[]>> = { pt: PT };

/**
 * pairPartners: the words of `language`'s minimal pairs that differ from `word` (lower case) only in their marks;
 * empty for a word in no pair or a language without a list.
 */
export function pairPartners(language: string, word: string): string[] {
	const list = PAIRS[language.toLowerCase().split(/[-_]/)[0]] ?? [];
	return list.filter((group) => group.includes(word)).flatMap((group) => group.filter((w) => w !== word));
}
