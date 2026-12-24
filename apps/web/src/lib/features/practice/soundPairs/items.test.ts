// The sound-pair items: one per contrast in the file's order, every set in turn, the word played and the order fixed
// by the item and its answer count.
import { describe, expect, it } from 'vitest';
import type { DrillAnswer } from '#lib/studycore/drills.ts';
import type { SoundPairData } from './data';
import { isRight, questionOf, soundPairItems, SOUND_PAIRS_DRILL } from './items';

const DATA: SoundPairData = {
	language: 'ko',
	contrasts: [
		{
			id: 'p-pp-ph',
			name: 'ㅂ · ㅃ · ㅍ',
			sets: [
				[{ text: '불' }, { text: '뿔' }, { text: '풀' }],
				[{ text: '방' }, { text: '빵' }]
			]
		},
		{ id: 's-ss', name: 'ㅅ · ㅆ', sets: [[{ text: '살' }, { text: '쌀' }]] }
	]
};

const answer = (item: string): DrillAnswer => ({ drill: SOUND_PAIRS_DRILL, item }) as DrillAnswer;

describe('soundPairItems', () => {
	it('gives one item per contrast, at its first set before any answer', () => {
		const items = soundPairItems(DATA, []);
		expect(items.map((i) => i.key)).toEqual(['p-pp-ph', 's-ss']);
		expect(items[0].data!.name).toBe('ㅂ · ㅃ · ㅍ');
		expect(items[0].data!.choices.map((w) => w.text).sort()).toEqual(['불', '뿔', '풀']);
		expect(items[0].data!.choices.map((w) => w.text)).toContain(items[0].data!.target.text);
	});

	it('moves to the next set after each answer of that contrast only', () => {
		const items = soundPairItems(DATA, [
			answer('p-pp-ph'),
			{ drill: 'hear-pitch', item: 'p-pp-ph' } as DrillAnswer
		]);
		expect(items[0].data!.choices.map((w) => w.text).sort()).toEqual(['방', '빵']);
		expect(items[0].data!.question).toBe('p-pp-ph#1');
		expect(items[1].data!.question).toBe('s-ss#0');
		const wrapped = soundPairItems(DATA, [answer('p-pp-ph'), answer('p-pp-ph')]);
		expect(wrapped[0].data!.choices).toHaveLength(3);
	});

	it('fixes the word and order by item and count, and plays every word of a set over the counts', () => {
		const sets = DATA.contrasts[0].sets;
		expect(questionOf('p-pp-ph', 'n', 'ko', sets, 4)).toEqual(questionOf('p-pp-ph', 'n', 'ko', sets, 4));
		const played = new Set<string>();
		for (let count = 0; count < 60; count += 2)
			played.add(questionOf('p-pp-ph', 'n', 'ko', sets, count).target.text);
		expect([...played].sort()).toEqual(['불', '뿔', '풀']);
	});

	it('leaves out a contrast of another region and keeps the workspace language for the voice', () => {
		const regional: SoundPairData = {
			language: 'es',
			contrasts: [
				{ id: 'r-rr', name: 'r · rr', sets: [[{ text: 'pero' }, { text: 'perro' }]] },
				{ id: 's-th', name: 's · z', sets: [[{ text: 'casa' }, { text: 'caza' }]], regions: ['ES'] }
			]
		};
		expect(soundPairItems(regional, []).map((i) => i.key)).toEqual(['r-rr', 's-th']);
		const latin = soundPairItems(regional, [], 'es-419');
		expect(latin.map((i) => i.key)).toEqual(['r-rr']);
		expect(latin[0].data!.language).toBe('es-419');
	});

	it('is right only for the word played', () => {
		const data = soundPairItems(DATA, [])[1].data!;
		expect(isRight(data, data.target)).toBe(true);
		expect(
			isRight(
				data,
				data.choices.find((w) => w.text !== data.target.text)!
			)
		).toBe(false);
	});
});
