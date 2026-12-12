import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/aids/word-map.json';
import { MAX_OPPOSITES, MAX_RELATED, buildWordMap, wordMapText, type CompoundGroup, type MapBranch } from './wordMap';

describe('aids/word-map contract: the map (#276)', () => {
	it('pins the caps', () => {
		expect(fixture.rule).toBe('aids/word-map');
		expect(MAX_RELATED).toBe(fixture.map.maxRelated);
		expect(MAX_OPPOSITES).toBe(fixture.map.maxOpposites);
	});

	for (const c of fixture.map.cases) {
		it(c.name, () => {
			const got = buildWordMap({
				entry: c.entry as Parameters<typeof buildWordMap>[0]['entry'],
				compounds: c.compounds as unknown as CompoundGroup[],
				confusions: c.confusions,
				hant: c.hant
			});
			expect(got).toEqual(c.expect);
		});
	}

	for (const c of fixture.map.text) {
		it(`text: ${c.name}`, () => {
			expect(wordMapText(c.map as MapBranch[], (type) => !(c.hidden as string[]).includes(type))).toEqual(
				c.expect
			);
		});
	}
});

describe('buildWordMap beyond the fixture', () => {
	it('drops an empty reference and keeps a malformed gloss plain', () => {
		const got = buildWordMap({
			entry: {
				written: '好',
				language: 'zh',
				senseGroups: [{ glosses: ['opposite:', 'see also []'], xrefs: [''], tags: ['ant:'] }]
			},
			compounds: [],
			confusions: [],
			hant: false
		});
		expect(got).toEqual([]);
	});
});
