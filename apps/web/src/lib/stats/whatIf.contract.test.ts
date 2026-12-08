// docs/contracts/stats/what-if.json: the forecast's "new cards a day" what-if (#363).

import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/stats/what-if.json';
import { whatIf } from '#lib/stats/forecastView.ts';

interface Case {
	name: string;
	perDay: number;
	rates: { reviews: number; fresh: number };
	waiting: number;
	plan: { left: number; daysLeft: number } | null;
	expect: ReturnType<typeof whatIf>;
}

describe('stats/what-if.json', () => {
	it('is version 1 of the rule', () => {
		expect(fixture.version).toBe(1);
		expect(fixture.rule).toBe('stats/what-if');
	});

	for (const c of fixture.cases as Case[]) {
		it(c.name, () => {
			expect(whatIf({ perDay: c.perDay, rates: c.rates, waiting: c.waiting, plan: c.plan })).toEqual(c.expect);
		});
	}
});
