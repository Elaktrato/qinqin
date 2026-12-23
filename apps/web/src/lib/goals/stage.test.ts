import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/goals/flower-stages.json';
import type { GoalDay } from './progress';
import { FLOWER_STAGES, flowerStage, strengthStage } from './stage';

// docs/contracts/goals/flower-stages.json: the stage a goal day shows.
describe('flower-stages.json', () => {
	it('names the stages in order', () => {
		expect([...FLOWER_STAGES]).toEqual(fixture.stages);
	});

	it.each(fixture.cases.map((c) => [c.name, c] as const))('%s', (_n, c) => {
		expect(flowerStage(c.day as GoalDay)).toBe(c.expect);
	});
});

describe('strengthStage', () => {
	it.each([
		[0, 'soil'],
		[0.05, 'sprout'],
		[1 / 3, 'bud'],
		[2 / 3, 'opening'],
		[1, 'bloom']
	] as const)('a day %d full is %s', (strength, stage) => {
		expect(strengthStage(strength, false)).toBe(stage);
	});

	it('a vacation day rests, however full', () => {
		expect(strengthStage(1, true)).toBe('resting');
	});
});
