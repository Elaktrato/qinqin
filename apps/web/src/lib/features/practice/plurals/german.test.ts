import { describe, expect, it } from 'vitest';
import de from '../grammarData/de.json';
import { parseGermanDrillData } from '../grammarData/german';
import { deBase } from '../grammarData/testing/deBase';
import { germanPluralCandidates, germanPluralItems, umlauted } from './german';
import type { PluralItemData } from './items';

const data = parseGermanDrillData(de)!;

describe('umlauted', () => {
	it('puts the umlaut on the stem vowel', () => {
		expect(umlauted('Hund')).toBe('Hünd');
		expect(umlauted('Haus')).toBe('Häus');
		expect(umlauted('Bahnhof')).toBe('Bahnhöf');
		expect(umlauted('Garten')).toBe('Gärten');
		expect(umlauted('Mutter')).toBe('Mütter');
		expect(umlauted('Stadt')).toBe('Städt');
	});
	it('gives none where the stem vowel takes none', () => {
		expect(umlauted('Tisch')).toBeNull();
		expect(umlauted('Lehrer')).toBeNull();
		expect(umlauted('Auto')).toBeNull();
		expect(umlauted('Frau')).toBeNull();
		expect(umlauted('Freund')).toBeNull();
	});
});

describe('germanPluralCandidates', () => {
	it('orders the patterns by gender and ending', () => {
		expect(germanPluralCandidates('Hund', 'm').slice(0, 3)).toEqual(['Hunde', 'Hünde', 'Hunden']);
		expect(germanPluralCandidates('Lampe', 'f').slice(0, 2)).toEqual(['Lampen', 'Lampes']);
		expect(germanPluralCandidates('Lehrerin', 'f')[0]).toBe('Lehrerinnen');
		expect(germanPluralCandidates('Garten', 'm').slice(0, 3)).toEqual(['Garten', 'Gärten', 'Gartens']);
		expect(germanPluralCandidates('Kind', 'n').slice(0, 3)).toEqual(['Kinde', 'Kinder', 'Kinds']);
	});
});

describe('germanPluralItems', () => {
	const bases = new Map(
		[
			deBase(1, 'Hund', 'der Hund, die Hunde', { glosses: ['dog'] }),
			deBase(2, 'Reis', 'der Reis, die Reise'),
			deBase(3, 'Milch', 'die Milch'),
			deBase(4, 'Haus', 'das Haus, die Häuser'),
			deBase(5, 'Staat', 'der Staat, die Staaten', {
				declension: { plural: { nominative: ['die Staaten', 'die Staate'] } }
			})
		].map((b) => [b.id, b])
	);
	const items = germanPluralItems([1, 2, 3, 4, 5], bases, data);

	it('asks the nouns with one plural, not the no-plural list or a noun without a plural', () => {
		expect(items.map((i) => i.key)).toEqual(['1', '4', '5']);
		expect(items[0].data).toMatchObject({ written: 'Hund', article: 'der', pluralArticle: 'die', answer: 'Hunde' });
		expect((items[0].data as PluralItemData).choices).toHaveLength(4);
		expect((items[1].data as PluralItemData).choices).toContain('Häuser');
	});

	it('never offers the table own plurals as wrong', () => {
		expect((items[2].data as PluralItemData).choices).not.toContain('Staate');
	});

	it('offers no likely second plural without a table, and skips adjectival and same-plural feminine nouns', () => {
		const more = new Map(
			[
				deBase(6, 'Pizza', 'die Pizza, die Pizzen'),
				deBase(7, 'Schal', 'der Schal, die Schals'),
				deBase(8, 'Erwachsener', 'der Erwachsener, die Erwachsene'),
				deBase(9, 'Kriminelle', 'die Kriminelle, die Kriminelle')
			].map((b) => [b.id, b])
		);
		const got = germanPluralItems([6, 7, 8, 9], more, data);
		expect(got.map((i) => i.key)).toEqual(['6', '7']);
		expect((got[0].data as PluralItemData).choices).not.toContain('Pizzas');
		expect((got[1].data as PluralItemData).choices).not.toContain('Schale');
	});
});
