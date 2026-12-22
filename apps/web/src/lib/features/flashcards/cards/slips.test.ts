import { describe, expect, it } from 'vitest';
import { olderSpellings, slipOthers, type SlipForms, type SlipSearch } from './slips';

const words = [
	{ id: 1, written: 'avó' },
	{ id: 2, written: 'avô' },
	{ id: 3, written: 'fato' },
	{ id: 4, written: 'facto' },
	{ id: 5, written: 'ação' },
	{ id: 6, written: 'acção', attrs: { variety: 'pre1990' } },
	{ id: 7, written: 'económico' },
	{ id: 8, written: 'econômico', attrs: { variety: 'BR' } },
	{ id: 9, written: 'café' }
];
const fold = (s: string) =>
	s
		.normalize('NFD')
		.replace(/[\u0300-\u036f]/g, '')
		.toLowerCase();
/** A dictionary search over `words` by key, as the fold tier answers. */
const search: SlipSearch = async (_lang, q) => words.filter((w) => fold(w.written) === fold(q));

describe('slipOthers (#735)', () => {
	it('names the word that differs from the answer only in its marks', async () => {
		expect(await slipOthers('pt', 'avó', 1, search)).toEqual(new Set(['avô']));
	});

	it('names a word that looks like an older spelling of the answer', async () => {
		expect(await slipOthers('pt', 'fato', 3, search)).toEqual(new Set(['facto']));
	});

	it('adds the curated pairs of the teacher review (dúvidas, crítica)', async () => {
		expect(await slipOthers('pt', 'dúvidas', 80, search)).toEqual(new Set(['duvidas']));
		expect(await slipOthers('pt', 'crítica', 81, search)).toEqual(new Set(['critica']));
	});

	it('pins today: a pre-1990 spelling linked to the same written word is no other word (pêlo, pára)', async () => {
		// The check compares the spelling the variant names, not its part of speech (P8 has the card's): pêlo, the noun
		// pelo before 1990, does not block the contraction pelo; pára linked to para does not block the preposition.
		const variants: SlipSearch = async (_lang, q) =>
			[
				{ id: 90, written: 'pêlo', attrs: { variety: 'pre1990', spelling: 'pelo' } },
				{ id: 91, written: 'pára', attrs: { variety: 'pre1990', spelling: 'para' } }
			].filter((w) => fold(w.written) === fold(q));
		expect(await slipOthers('pt', 'pelo', 92, variants)).toEqual(new Set());
		expect(await slipOthers('pt', 'para', 93, variants)).toEqual(new Set());
	});

	it('counts a Brazilian or pre-1990 spelling of another word as another word', async () => {
		const withPara: SlipSearch = async (_lang, q) =>
			[{ id: 70, written: 'pára', attrs: { variety: 'pre1990', spelling: 'parar' } }].filter(
				(w) => fold(w.written) === fold(q)
			);
		expect(await slipOthers('pt', 'para', 71, withPara)).toEqual(new Set(['pára']));
	});

	it('leaves out the Brazilian and pre-1990 spellings of the answer itself', async () => {
		expect(await slipOthers('pt', 'ação', 5, search)).toEqual(new Set());
		expect(await slipOthers('pt', 'económico', 7, search)).toEqual(new Set());
	});

	it('adds the curated minimal pairs the headwords do not show (está, têm)', async () => {
		expect(await slipOthers('pt', 'esta', 50, search)).toEqual(new Set(['está']));
		expect(await slipOthers('pt', 'Têm', 51, search)).toEqual(new Set(['tem']));
		expect(await slipOthers('pt', 'maçã', 52, search)).toEqual(new Set(['maca', 'maça']));
	});

	it('is empty for an answer without others, and in another language without asking', async () => {
		expect(await slipOthers('pt', 'café', 9, search)).toEqual(new Set());
		const never: SlipSearch = () => Promise.reject(new Error('asked'));
		expect(await slipOthers('de', 'Straße', 1, never)).toEqual(new Set());
	});

	it('leaves out what a failed search would have named', async () => {
		const failing: SlipSearch = () => Promise.reject(new TypeError('offline'));
		expect(await slipOthers('pt', 'fato', 3, failing)).toEqual(new Set());
		// The curated pairs need no search.
		expect(await slipOthers('pt', 'avó', 1, failing)).toEqual(new Set(['avô']));
	});
});

describe('slipOthers with the form index (#741)', () => {
	// GET /api/lemma-forms/others: the inflected forms that differ only in their marks and may block (frequent lemmas).
	// (Not curated pairs: the server is the only source of these.)
	const forms: SlipForms = async (_lang, q) => ({
		others: ({ músicas: ['musicas'], páginas: ['paginas'] } as Record<string, string[]>)[q] ?? [],
		known: q === 'pedia'
	});

	it('names an inflected form the server says is another word (musicas of musicar for músicas)', async () => {
		expect(await slipOthers('pt', 'músicas', 60, search, forms)).toEqual(new Set(['musicas']));
		expect(await slipOthers('pt', 'páginas', 61, search, forms)).toEqual(new Set(['paginas']));
	});

	it('names nothing the server leaves out (numero of the rare numerar for número)', async () => {
		expect(await slipOthers('pt', 'número', 62, search, forms)).toEqual(new Set());
	});

	it('names the answer written as one word when that is a form (pedia for pedi-a), not otherwise', async () => {
		expect(await slipOthers('pt', 'pedi-a', 63, search, forms)).toEqual(new Set(['pedia']));
		expect(await slipOthers('pt', 'chama-se', 64, search, forms)).toEqual(new Set());
	});

	it('leaves the forms out when the server cannot be asked, and asks nothing in another language', async () => {
		const failing: SlipForms = () => Promise.reject(new TypeError('offline'));
		expect(await slipOthers('pt', 'músicas', 60, search, failing)).toEqual(new Set());
		const never: SlipForms = () => Promise.reject(new Error('asked'));
		expect(await slipOthers('de', 'Praxis', 1, search, never)).toEqual(new Set());
	});
});

describe('olderSpellings', () => {
	it('puts a silent c or p back after a vowel before c, ç or t', () => {
		expect(olderSpellings('pt', 'ação')).toEqual(['acção', 'apção']);
		expect(olderSpellings('pt', 'ótimo')).toEqual(['óctimo', 'óptimo']);
		expect(olderSpellings('pt', 'casa')).toEqual([]);
		expect(olderSpellings('de', 'ação')).toEqual([]);
	});
});
