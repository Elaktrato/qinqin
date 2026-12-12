// The tag order (docs/contracts/themes/tags.json, #355): the shared fixture first, then the web's own edges.
import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/themes/tags.json';
import { TAG_KINDS, TAG_MAX, orderTags, tagKey, type TagKind } from './tags';

type Pair = [string, string];
const toTags = (pairs: Pair[]) => pairs.map(([kind, label]) => ({ kind: kind as TagKind, label }));

describe('orderTags (contract fixture)', () => {
	it('uses the fixture order and maximum', () => {
		expect([...TAG_KINDS]).toEqual(fixture.order);
		expect(TAG_MAX).toBe(fixture.max);
	});

	it.each(fixture.cases)('$name', (c) => {
		const out = orderTags(toTags(c.tags as Pair[]));
		expect(out.shown.map((t) => [t.kind, t.label])).toEqual(c.shown);
		expect(out.more).toBe(c.more);
	});
});

describe('orderTags', () => {
	it('never draws more than max pills, the count included', () => {
		for (let n = 0; n < 9; n++) {
			const out = orderTags(Array.from({ length: n }, (_, i) => ({ kind: 'own' as const, label: `t${i}` })));
			expect(out.shown.length + (out.more > 0 ? 1 : 0)).toBeLessThanOrEqual(TAG_MAX);
			expect(out.shown.length + out.more).toBe(n);
		}
	});

	it('takes a smaller maximum', () => {
		const out = orderTags(
			toTags([
				['level', 'HSK 1'],
				['own', 'A'],
				['own', 'B']
			]),
			2
		);
		expect(out.shown.map((t) => t.label)).toEqual(['HSK 1']);
		expect(out.more).toBe(2);
	});

	it('does not change its input', () => {
		const input = toTags([
			['own', 'A'],
			['level', 'HSK 1']
		]);
		orderTags(input);
		expect(input.map((t) => t.label)).toEqual(['A', 'HSK 1']);
	});
});

describe('duplicate tags (#486)', () => {
	it('the deck named after the level shows once: the level tag stays, the deck goes', () => {
		const out = orderTags(
			toTags([
				['own', 'HSK 3.0 (characters) · HSK 1'],
				['level', 'HSK 3.0 (characters) HSK 1']
			])
		);
		expect(out.shown.map((t) => [t.kind, t.label])).toEqual([['level', 'HSK 3.0 (characters) HSK 1']]);
		expect(out.more).toBe(0);
	});

	it('case, width, spaces and punctuation do not make a tag different', () => {
		expect(tagKey('HSK 3.0 · HSK 1')).toBe(tagKey('hsk3.0 hsk1'));
		expect(tagKey('ＨＳＫ１')).toBe(tagKey('HSK 1'));
		expect(tagKey('JLPT N5')).toBe(tagKey('JLPT・N5'));
		expect(tagKey('HSK 1')).not.toBe(tagKey('HSK 2'));
		// A dot or comma between digits is part of the number: "HSK 3.0" is not "HSK 30".
		expect(tagKey('HSK 3.0')).not.toBe(tagKey('HSK 30'));
		expect(tagKey('Level 1,5')).not.toBe(tagKey('Level 15'));
		expect(tagKey('故乡')).not.toBe(tagKey('故事'));
	});

	it('a duplicate takes no place: the "+n" counts only different tags', () => {
		const out = orderTags(
			toTags([
				['level', 'HSK 1'],
				['own', 'HSK · 1'],
				['own', 'Travel'],
				['own', 'Food']
			])
		);
		expect(out.shown.map((t) => t.label)).toEqual(['HSK 1', 'Travel', 'Food']);
		expect(out.more).toBe(0);
	});

	it('a label of punctuation only is kept as it is', () => {
		const out = orderTags(
			toTags([
				['own', '·'],
				['own', '–']
			])
		);
		expect(out.shown.map((t) => t.label)).toEqual(['·', '–']);
	});
});
