// docs/contracts/studyplan/progress.json: what counts as progress towards a target (#226).

import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/studyplan/progress.json';
import { studyDay } from '#lib/time/studyDay.ts';
import { planProgress, type ProgressInput } from './progress';

describe('studyplan/progress', () => {
	for (const c of fixture.cases) {
		it(c.name, () => {
			const { zone, ...rest } = c.input;
			const input = { ...rest, dayOf: studyDay([{ zone, from: null }]).dayOf } as unknown as ProgressInput;
			expect(planProgress(input)).toEqual(c.expect);
		});
	}
});
