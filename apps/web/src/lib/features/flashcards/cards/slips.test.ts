import { describe, expect, it } from 'vitest';
import { olderSpellings, slipOthers, type SlipSearch } from './slips';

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

describe('olderSpellings', () => {
	it('puts a silent c or p back after a vowel before c, ç or t', () => {
		expect(olderSpellings('pt', 'ação')).toEqual(['acção', 'apção']);
		expect(olderSpellings('pt', 'ótimo')).toEqual(['óctimo', 'óptimo']);
		expect(olderSpellings('pt', 'casa')).toEqual([]);
		expect(olderSpellings('de', 'ação')).toEqual([]);
	});
});
