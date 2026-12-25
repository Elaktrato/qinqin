import { describe, expect, it } from 'vitest';
import de from '../grammarData/de.json';
import { parseGermanDrillData, type GermanVerb } from '../grammarData/german';
import { isRight, sentencesOf, separableItems, type SeparableItemData } from './items';

const data = parseGermanDrillData(de)!;
const verb = (v: string) => data.verbs.find((x) => x.verb === v) as GermanVerb;

describe('sentencesOf', () => {
	it('splits a separable verb and makes the usual mistakes', () => {
		expect(sentencesOf(verb('anrufen'), 'present')).toEqual([
			'Ich rufe dich morgen an.',
			'Ich anrufe dich morgen.',
			'Ich rufe an dich morgen.'
		]);
		expect(sentencesOf(verb('anrufen'), 'subordinate')).toEqual([
			'Ich glaube, dass ich dich morgen anrufe.',
			'Ich glaube, dass ich dich morgen rufe an.',
			'Ich glaube, dass ich anrufe dich morgen.'
		]);
		expect(sentencesOf(verb('anrufen'), 'perfect')).toEqual([
			'Ich habe dich gestern angerufen.',
			'Ich habe dich gestern geanrufen.',
			'Ich habe dich gestern anrufen.'
		]);
		expect(sentencesOf(verb('einkaufen'), 'perfect')[2]).toBe('Wir haben gestern einkauft.');
	});

	it('keeps an inseparable verb whole and offers it split or with ge-', () => {
		expect(sentencesOf(verb('verstehen'), 'present')).toEqual([
			'Ich verstehe dich gut.',
			'Ich stehe dich gut ver.',
			'Ich stehe ver dich gut.'
		]);
		expect(sentencesOf(verb('verstehen'), 'perfect').slice(1)).toEqual([
			'Ich habe dich gut geverstanden.',
			'Ich habe dich gut vergestanden.'
		]);
	});
});

describe('separableItems', () => {
	it('has three kinds per verb, the studied verbs first, spread over the kinds', () => {
		const items = separableItems(data.verbs, ['verstehen']);
		expect(items).toHaveLength(data.verbs.length * 3);
		expect(items[0].key).toBe('verstehen:present');
		expect(items[1].key.endsWith(':subordinate')).toBe(true);
		const d = items[0].data as SeparableItemData;
		expect(d.choices).toHaveLength(3);
		expect(isRight(d, 'Ich verstehe dich gut.')).toBe(true);
		expect(isRight(d, 'Ich stehe dich gut ver.')).toBe(false);
	});

	it('never offers the right sentence twice: every verb has three different sentences', () => {
		for (const v of data.verbs)
			for (const kind of ['present', 'subordinate', 'perfect'] as const)
				expect(new Set(sentencesOf(v, kind)).size).toBe(3);
	});
});
