import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/families/answer.json';
import { decodeFamilies } from './families';

describe('decodeFamilies (docs/contracts/families/answer.json, decode)', () => {
	it.each(fixture.decode.map((c) => [c.name, c] as const))('%s', (_name, c) => {
		const got = decodeFamilies(c.raw).map((f) => ({
			root: f.root,
			words: f.words.map(({ word, entryId, gloss }) => ({ word, entryId, gloss })),
			total: f.total,
			source: f.source,
			license: f.license
		}));
		expect(got).toEqual(c.families);
	});
});
