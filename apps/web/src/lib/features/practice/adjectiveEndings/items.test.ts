import { describe, expect, it } from 'vitest';
import de from '../grammarData/de.json';
import { parseGermanDrillData } from '../grammarData/german';
import { adjectiveItems, isRight, type AdjectiveItemData } from './items';

const data = parseGermanDrillData(de)!;
const items = adjectiveItems(data, []);
const byKey = new Map(items.map((i) => [i.key, i.data as AdjectiveItemData]));

describe('adjectiveItems', () => {
	it('has every slot: der and ein with every gender and the plural, no article with mass nouns and the plural', () => {
		expect(items).toHaveLength(36);
		expect(items[0].key).toBe('definite:nominative:m');
		expect(items.at(-1)!.key).toBe('none:dative:pl');
	});

	it('builds the right form from the slot', () => {
		const ein = byKey.get('indefinite:dative:m')!;
		expect(ein.determiner).toBe('einem');
		expect(ein.answer.endsWith('en')).toBe(true);
		expect(ein.choices).toHaveLength(5);
		const strong = byKey.get('none:nominative:m')!;
		expect(strong.determiner).toBe('');
		expect(strong.answer.endsWith('er')).toBe(true);
		expect(['Kaffee', 'Tee', 'Saft']).toContain(strong.form);
		const plural = byKey.get('indefinite:nominative:pl')!;
		expect(plural.determiner).toBe('meine');
		expect(plural.answer.endsWith('en')).toBe(true);
	});

	it('leaves phrases marked possessive: false out of the plural after meine', () => {
		const odd = new Set(data.phrases.filter((p) => !p.possessive).map((p) => p.plural));
		expect(odd.size).toBeGreaterThan(0);
		for (const c of ['nominative', 'accusative', 'dative']) {
			const key = `indefinite:${c}:pl`;
			for (let n = 0; n < data.phrases.length; n++) {
				const answers = Array.from({ length: n }, () => ({ drill: 'adjective-endings', item: key })) as never;
				const plural = adjectiveItems(data, answers).find((i) => i.key === key)!.data as AdjectiveItemData;
				expect(odd.has(plural.form) || odd.has(plural.form.replace(/n$/u, ''))).toBe(false);
			}
		}
	});

	it('uses the stem of teuer and dunkel, and the dative plural with -n', () => {
		const teuer = data.phrases.find((p) => p.adjective === 'teuer')!;
		expect(teuer.stem).toBe('teur');
		const dat = adjectiveItems(data, []).find((i) => i.key === 'none:dative:pl')!.data as AdjectiveItemData;
		expect(/[ns]$/u.test(dat.form)).toBe(true);
		expect(dat.before).toBe('Was ist mit ');
	});

	it('takes the mass frame for a mass noun in the accusative', () => {
		expect(byKey.get('none:accusative:n')!.before).toBe('Ich möchte ');
		expect(byKey.get('definite:accusative:n')!.before).toBe('Ich sehe ');
	});

	it('moves to another phrase after an answer', () => {
		const answers = [{ drill: 'adjective-endings', item: 'definite:nominative:m' }] as never;
		const next = adjectiveItems(data, answers)[0].data as AdjectiveItemData;
		expect(next.noun).not.toBe(byKey.get('definite:nominative:m')!.noun);
	});

	it('is right for the slot form only', () => {
		const d = byKey.get('definite:nominative:f')!;
		expect(isRight(d, d.answer)).toBe(true);
		expect(isRight(d, `${d.answer}n`)).toBe(false);
	});
});
