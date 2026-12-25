import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/collocations/answer.json';
import { decodeCollocations, splitAtPartner } from './collocations';

describe('decodeCollocations (docs/contracts/collocations/answer.json, decode)', () => {
	it.each(fixture.decode.map((c) => [c.name, c] as const))('%s', (_name, c) => {
		expect(decodeCollocations(c.raw)).toEqual(c.kept);
	});
});

describe('splitAtPartner', () => {
	it('cuts around the partner', () => {
		expect(
			splitAtPartner({ phrase: 'eine Entscheidung treffen', partner: 'treffen', reading: '', meaning: '' })
		).toEqual(['eine Entscheidung ', 'treffen', '']);
		expect(splitAtPartner({ phrase: '打电话', partner: '打', reading: '', meaning: '' })).toEqual([
			'',
			'打',
			'电话'
		]);
	});
});
