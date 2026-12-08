import { describe, expect, it } from 'vitest';
import { partsTreeOf } from './partsTreeOf';

const components = { 故: ['古', '攵'], 古: ['十', '口'], 十: ['一', '丨'] };
const universe = [
	{ i: 1, c: '故', m: 'old; former' },
	{ i: 2, c: '古', m: 'old' },
	{ i: 3, c: '十', m: 'ten' }
];

describe('partsTreeOf', () => {
	it('draws two levels: the parts and their parts, each linked to its entry or to find by parts', () => {
		const tree = partsTreeOf('故', components, universe);
		expect(tree.map((p) => p.glyph)).toEqual(['古', '攵']);
		expect(tree[0]).toMatchObject({ meaning: 'old', href: '/entry/2' });
		expect(tree[0].parts!.map((p) => [p.glyph, p.href])).toEqual([
			['十', '/entry/3'],
			['口', '/search/parts?p=%E5%8F%A3']
		]);
		// The third level is not drawn.
		expect(tree[0].parts![0].parts).toBeUndefined();
		expect(tree[1]).toMatchObject({ meaning: null, href: '/search/parts?p=%E6%94%B5', parts: [] });
	});

	it('a character without parts has an empty tree', () => {
		expect(partsTreeOf('口', components, universe)).toEqual([]);
	});
});
