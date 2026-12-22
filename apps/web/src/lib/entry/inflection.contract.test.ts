import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/inflection/tables.json';
import { inflectionOf } from './inflection';

describe('inflection/tables contract', () => {
	for (const c of fixture.cases) {
		it(c.name, () => {
			expect(inflectionOf(c.attrs as Record<string, string>)).toEqual(c.expect);
		});
	}
});
