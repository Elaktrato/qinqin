import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/inflection/grammar.json';
import { wordGrammarOf } from './wordGrammar';

describe('inflection/grammar contract', () => {
	for (const c of fixture.cases) {
		it(c.name, () => {
			expect(wordGrammarOf(c.attrs as Record<string, string>)).toEqual(c.expect);
		});
	}
});
