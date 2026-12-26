// Minimal pairs of European Portuguese (#735; Portuguese plan ruling 8.6): words that differ only in their accents,
// tilde or cedilla, where the marks make another word, chosen and reviewed by agents acting as native European
// Portuguese teachers (docs/contracts/languages/REVIEW.md). A typed answer must keep the marks that tell these apart
// (typedSpelling.ts typedSlip), even when the dictionary lists only one of them as a headword: most of these are
// inflected forms (está, têm, pôde, dê) that the dictionary's headwords do not show; the form index (plan P3, #741)
// adds forms of frequent words, and these stay for a device offline or a server without a frequency pack.
// Spellings from before 1990 (pára, pêlo) are left out: today they are the same word. The project's own selection,
// CC BY-SA 4.0.
import { primaryLanguage } from './primary';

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
	['ate', 'até'],
	// #741 (teacher review): the plurals of pairs above, and verb forms that collide with common nouns.
	['duvidas', 'dúvidas'],
	['praticas', 'práticas'],
	['fabricas', 'fábricas'],
	['publicas', 'públicas'],
	['secretarias', 'secretárias'],
	['inicio', 'início'],
	['anuncio', 'anúncio'],
	['negocio', 'negócio'],
	['critica', 'crítica'],
	['analise', 'análise'],
	['copia', 'cópia'],
	['pronuncia', 'pronúncia'],
	['calculo', 'cálculo'],
	['habito', 'hábito'],
	['sabia', 'sábia'],
	['formula', 'fórmula']
];

const PAIRS: Readonly<Record<string, readonly (readonly string[])[]>> = { pt: PT };

/**
 * pairPartners: the words of `language`'s minimal pairs that differ from `word` (lower case) only in their marks;
 * empty for a word in no pair or a language without a list.
 */
export function pairPartners(language: string, word: string): string[] {
	const list = PAIRS[primaryLanguage(language)] ?? [];
	return list.filter((group) => group.includes(word)).flatMap((group) => group.filter((w) => w !== word));
}

/**
 * Accents the 1990 agreement leaves optional where they tell two words apart (#741, the P1 teachers' conditions; Base
 * IX): fôrma (a mould) and forma, dêmos (present subjunctive) and demos (preterite). Portugal writes them, so a typed
 * answer works as -ámos does: the form without the accent for the one with it is right with a correction, the one with
 * it for the one without is wrong. Each pair is [with the accent, without].
 */
const OPTIONAL_PT: readonly (readonly [string, string])[] = [
	['fôrma', 'forma'],
	['fôrmas', 'formas'],
	['dêmos', 'demos']
];

const OPTIONAL: Readonly<Record<string, readonly (readonly [string, string])[]>> = { pt: OPTIONAL_PT };

/**
 * optionalAccent: how typed relates to answer (both lower case) through an optional accent of `language`: 'dropped'
 * when typed is the answer without its optional accent (forma for fôrma), 'added' when typed is the answer with an
 * accent the answer leaves out (fôrma for forma), null otherwise.
 */
export function optionalAccent(language: string, typed: string, answer: string): 'dropped' | 'added' | null {
	const list = OPTIONAL[primaryLanguage(language)] ?? [];
	for (const [marked, plain] of list) {
		if (answer === marked && typed === plain) return 'dropped';
		if (answer === plain && typed === marked) return 'added';
	}
	return null;
}
