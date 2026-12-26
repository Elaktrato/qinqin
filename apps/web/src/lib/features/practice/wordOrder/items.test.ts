import { describe, expect, it } from 'vitest';
import de from '../grammarData/de.json';
import { parseGermanDrillData } from '../grammarData/german';
import { isRight, sentenceText, wordOrderItems, type WordOrderItemData } from './items';

const data = parseGermanDrillData(de)!;
const items = wordOrderItems(data.wordOrder, []);
const byKey = new Map(items.map((i) => [i.key, i.data as WordOrderItemData]));

describe('wordOrderItems', () => {
	it('has every sentence, A1 first with the topics in turn', () => {
		expect(items).toHaveLength(data.wordOrder.length);
		expect(items.slice(0, 3).map((i) => (i.data as WordOrderItemData).rule)).toEqual([
			'verb-second',
			'question',
			'yes-no'
		]);
		const levels = items.map((i) => data.wordOrder.find((s) => s.id === i.key)!.level);
		expect(levels).toEqual([...levels].sort());
	});

	it('fixes the first block, leaves commas out of the blocks, and never shows them in a right order', () => {
		const d = byKey.get('zu-hause-weil')!;
		expect(d.fixed).toEqual(['ich']);
		expect(d.tiles).not.toContain(',');
		expect([...d.tiles].sort()).toEqual(['bleibe', 'es', 'regnet', 'weil', 'zu Hause'].sort());
		for (const i of items) {
			const x = i.data as WordOrderItemData;
			expect(isRight(x, x.tiles)).toBe(false);
		}
	});

	it('accepts the sentence order and the other accepted orders', () => {
		const d = byKey.get('glaube-dass')!;
		expect(isRight(d, ['glaube', 'dass', 'er', 'heute', 'nicht', 'kommt'])).toBe(true);
		expect(isRight(d, ['glaube', 'nicht', 'dass', 'er', 'heute', 'kommt'])).toBe(true);
		expect(isRight(d, ['glaube', 'dass', 'er', 'heute', 'kommt', 'nicht'])).toBe(false);
	});

	it('writes the whole sentence with its commas, capitalised', () => {
		expect(byKey.get('zu-hause-weil')!.sentence).toBe('Ich bleibe zu Hause, weil es regnet.');
		expect(sentenceText(['wo', 'wohnst', 'du'], '?')).toBe('Wo wohnst du?');
	});

	it('shuffles again after an answer', () => {
		const answers = [{ drill: 'word-order', item: 'heute-kino' }] as never;
		const next = wordOrderItems(data.wordOrder, answers).find((i) => i.key === 'heute-kino')!
			.data as WordOrderItemData;
		expect(next.question).not.toBe(byKey.get('heute-kino')!.question);
	});
});
