// The tag order (docs/contracts/themes/tags.json, #355): the shared fixture first, then the web's own edges.
import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/themes/tags.json';
import { TAG_KINDS, TAG_MAX, orderTags, type TagKind } from './tags';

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
		const out = orderTags(toTags([['level', 'HSK 1'], ['own', 'A'], ['own', 'B']]), 2);
		expect(out.shown.map((t) => t.label)).toEqual(['HSK 1']);
		expect(out.more).toBe(2);
	});

	it('does not change its input', () => {
		const input = toTags([['own', 'A'], ['level', 'HSK 1']]);
		orderTags(input);
		expect(input.map((t) => t.label)).toEqual(['A', 'HSK 1']);
	});
});
