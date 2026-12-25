// The items of the similar-words drill: one per group, the example asked in turn by the group's answers so far, the
// choices in an order fixed by the item and that count, the traditional forms for a traditional workspace, and the
// groups an entry page shows for a word.
import { describe, expect, it } from 'vitest';
import type { DrillAnswer } from '#lib/studycore/drills.ts';
import { loadSimilarWords } from './data';
import { groupName, groupsWith, questionOf, rightWord, sentenceOf, SIMILAR_WORDS_DRILL, similarItems } from './items';

const answer = (item: string, drill = SIMILAR_WORDS_DRILL): DrillAnswer =>
	({ drill, item, mode: 'choose', grade: 3, ts: 't', id: item }) as unknown as DrillAnswer;

describe('similarItems', () => {
	it("gives one item per group, labelled by its words, starting at each group's first example", async () => {
		const de = (await loadSimilarWords('de'))!;
		const items = similarItems(de, []);
		expect(items.map((i) => i.key)).toEqual(de.groups.map((g) => g.id));
		expect(items[0].data).toMatchObject({ name: 'wissen · kennen', example: 0 });
		expect(rightWord(items[0].data!)).toBe('wissen');
	});

	it("asks the next example after each answer of the group, and only this drill's answers count", async () => {
		const de = (await loadSimilarWords('de'))!;
		const id = de.groups[0].id;
		const items = similarItems(de, [answer(id), answer(id), answer(id, 'sound-pairs')]);
		expect(items[0].data!.example).toBe(2);
		const g = de.groups[0];
		expect(questionOf(g, 'de', g.examples.length).example).toBe(0);
	});

	it('keeps the order of the choices for one question and holds every word of the group', async () => {
		const g = (await loadSimilarWords('ja'))!.groups.find((x) => x.words.length === 3)!;
		expect(questionOf(g, 'ja', 4).order).toEqual(questionOf(g, 'ja', 4).order);
		expect([...questionOf(g, 'ja', 4).order].sort()).toEqual(g.words.map((w) => w.text).sort());
	});
});

describe('sentenceOf', () => {
	it('splits the sentence at its gap and fills it with the form the example names', async () => {
		const g = (await loadSimilarWords('de'))!.groups[0];
		expect(sentenceOf(g, 0, 'de')).toEqual({ before: 'Ich ', after: ' nicht, wo er wohnt.', fill: 'weiß' });
	});

	it('writes Chinese in traditional characters for a traditional workspace', async () => {
		const g = (await loadSimilarWords('zh'))!.groups[0];
		expect(sentenceOf(g, 1, 'zh-Hant')).toEqual({ before: '我', after: '他，他是我的同學。', fill: '認識' });
		expect(sentenceOf(g, 1, 'zh')).toEqual({ before: '我', after: '他，他是我的同学。', fill: '认识' });
		expect(groupName(g, 'zh-TW')).toBe('知道 · 認識');
	});
});

describe('groupsWith', () => {
	it('finds the groups of a word, as written or in its traditional form', async () => {
		const zh = (await loadSimilarWords('zh'))!;
		expect(groupsWith(zh, '认识').map((g) => g.id)).toEqual(['zhidao-renshi']);
		expect(groupsWith(zh, '認識').map((g) => g.id)).toEqual(['zhidao-renshi']);
		expect(groupsWith(zh, '朋友')).toEqual([]);
	});
});
