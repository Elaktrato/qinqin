import { describe, expect, it } from 'vitest';
import de from '../grammarData/de.json';
import { parseGermanDrillData } from '../grammarData/german';
import { deBase } from '../grammarData/testing/deBase';
import { casesItems, isRight, type CasesItemData } from './items';

const data = parseGermanDrillData(de)!;

const table = (singular: Record<string, string[]> | null, plural: Record<string, string[]>) => ({
	...(singular === null ? {} : { singular }),
	plural
});

const hund = deBase(1, 'Hund', 'der Hund, die Hunde', { glosses: ['dog'] });
const haus = deBase(2, 'Haus', 'das Haus, die Häuser', {
	declension: table(
		{
			nominative: ['das Haus'],
			accusative: ['das Haus'],
			dative: ['dem Haus', 'dem Hause'],
			genitive: ['des Hauses']
		},
		{ nominative: ['die Häuser'], dative: ['den Häusern'] }
	)
});
const junge = deBase(3, 'Junge', 'der Junge, die Jungen');
const jungeTable = deBase(4, 'Junge', 'der Junge, die Jungen', {
	declension: table(
		{ nominative: ['der Junge'], accusative: ['den Jungen'], dative: ['dem Jungen'], genitive: ['des Jungen'] },
		{ nominative: ['die Jungen'], dative: ['den Jungen'] }
	)
});
const milch = deBase(5, 'Milch', 'die Milch');
const leute = deBase(6, 'Leute', 'die Leute');
const auto = deBase(7, 'Auto', 'das Auto, die Autos');
const see = deBase(8, 'See', 'der/die See, die Seen');
const januar = deBase(9, 'Januar', 'der Januar, die Januare');
const reis = deBase(10, 'Reis', 'der Reis, die Reise');
const frau = deBase(11, 'Frau', 'die Frau, die Frauen');
const glaube = deBase(12, 'Glaube', 'der Glaube');
const tagebuch = deBase(13, 'Tagebuch', 'das Tagebuch, die Tagebücher', {
	declension: table(
		{ nominative: ['das Tagebuch'], dative: ['dem Tagebuche', 'dem Tagebuch'] },
		{ nominative: ['die Tagebücher'], dative: ['den Tagebüchern'] }
	)
});
const es = deBase(16, 'es', 'das es');
const nachbar = deBase(15, 'Nachbar', 'der Nachbar, die Nachbarn', {
	declension: table(
		{ nominative: ['der Nachbar'], dative: ['dem Nachbarn', 'dem Nachbar'] },
		{ nominative: ['die Nachbarn'], dative: ['den Nachbarn'] }
	)
});
// die Band (a group) with the table of das Band (a ribbon).
const band = deBase(14, 'Band', 'die Band, die Bands', {
	declension: table(
		{ nominative: ['das Band'], dative: ['dem Band'] },
		{ nominative: ['die Bänder'], dative: ['den Bändern'] }
	)
});

const bases = new Map(
	[
		hund,
		haus,
		junge,
		jungeTable,
		milch,
		leute,
		auto,
		see,
		januar,
		reis,
		frau,
		glaube,
		tagebuch,
		band,
		nachbar,
		es
	].map((b) => [b.id, b])
);
const items = (ids: number[]) => casesItems(ids, bases, data, []);
const byKey = (ids: number[]) => new Map(items(ids).map((i) => [i.key, i.data as CasesItemData]));

describe('casesItems', () => {
	it('asks a noun without a table in the accusative, dative and dative plural, never the genitive', () => {
		const got = byKey([1]);
		expect([...got.keys()].sort()).toEqual(['1:accusative', '1:dative', '1:dative-plural']);
		expect(got.get('1:accusative')).toMatchObject({ answer: 'den', form: 'Hund', article: 'der', gloss: 'dog' });
		expect(got.get('1:dative')).toMatchObject({ answer: 'dem', form: 'Hund' });
		expect(got.get('1:dative-plural')).toMatchObject({ answer: 'den', form: 'Hunden' });
		expect(byKey([7]).get('7:dative-plural')).toMatchObject({ form: 'Autos' });
		expect(byKey([11]).get('11:dative')).toMatchObject({ answer: 'der', form: 'Frau' });
	});

	it('takes the forms of the table, with the genitive', () => {
		const got = byKey([2]);
		expect(got.get('2:genitive')).toMatchObject({ answer: 'des', form: 'Hauses' });
		expect(got.get('2:dative')).toMatchObject({ answer: 'dem', form: 'Haus' });
		expect(got.get('2:dative-plural')).toMatchObject({ answer: 'den', form: 'Häusern' });
	});

	it('prefers the bare form to the dated -e and never takes a homograph table', () => {
		expect(byKey([13]).get('13:dative')).toMatchObject({ answer: 'dem', form: 'Tagebuch' });
		expect(byKey([15]).get('15:dative')).toMatchObject({ answer: 'dem', form: 'Nachbarn' });
		expect(items([16])).toEqual([]);
		expect(byKey([14]).get('14:dative-plural')).toMatchObject({ answer: 'den', form: 'Bands' });
		expect(byKey([14]).get('14:dative')).toMatchObject({ answer: 'der', form: 'Band' });
	});

	it('asks a noun that may take -n in the singular only with its table', () => {
		expect([...byKey([3]).keys()]).toEqual(['3:dative-plural']);
		expect(byKey([4]).get('4:accusative')).toMatchObject({ answer: 'den', form: 'Jungen' });
		// der Glaube names no plural, yet takes -n in the singular (dem Glauben).
		expect([...byKey([12]).keys()]).toEqual([]);
	});

	it('asks die nouns without a plural only in the accusative, plural-only nouns in the dative plural', () => {
		expect([...byKey([5]).keys()]).toEqual(['5:accusative']);
		expect([...byKey([6]).keys()]).toEqual(['6:dative-plural']);
		expect(byKey([6]).get('6:dative-plural')).toMatchObject({ form: 'Leuten' });
	});

	it('leaves out nouns of two genders, the skip list, and the plural of the no-plural list', () => {
		expect(items([8, 9])).toEqual([]);
		expect([...byKey([10]).keys()].sort()).toEqual(['10:accusative', '10:dative']);
	});

	it('spreads the cases: each noun starts one case further on', () => {
		expect(
			items([1, 2])
				.map((i) => i.key)
				.slice(0, 2)
		).toEqual(['1:accusative', '2:dative']);
	});

	it('takes the next frame of the case after each answer', () => {
		const first = casesItems([1], bases, data, [])[0].data as CasesItemData;
		const answers = [{ drill: 'cases', item: '1:accusative' }] as never;
		const next = casesItems([1], bases, data, answers).find((i) => i.key === '1:accusative')!.data as CasesItemData;
		expect(next.before).not.toBe(first.before);
	});

	it('is right only for the case article', () => {
		const d = byKey([1]).get('1:dative')!;
		expect(isRight(d, 'dem')).toBe(true);
		expect(isRight(d, 'den')).toBe(false);
	});
});
