// docs/contracts/studyplan/row.json: the exam target's keyed row (#226).

import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/studyplan/row.json';
import { STUDY_PLAN_KEY, parseStudyPlanRow, planTargetEdit, type TargetEdit } from './row';

describe('studyplan/row', () => {
	it('names the key', () => {
		expect(STUDY_PLAN_KEY).toBe(fixture.key);
	});

	for (const c of fixture.parse) {
		it(`parse: ${c.name}`, () => {
			const parsed = parseStudyPlanRow(c.data);
			if (parsed === null || parsed === 'newer') expect(parsed).toEqual(c.expect);
			else
				expect({ scheme: parsed.scheme, level: parsed.level, date: parsed.date, setOn: parsed.setOn }).toEqual(
					c.expect
				);
		});
	}

	for (const c of fixture.edit) {
		it(`edit: ${c.name}`, () => {
			expect(planTargetEdit(c.row, c.edit as TargetEdit | null, c.today)).toEqual(c.expect);
		});
	}
});
