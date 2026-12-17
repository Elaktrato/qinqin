import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { drillsPatch, hiddenDrills, shownDrills } from './drillSwitches';

interface Fixture {
	read: { settings: unknown; hidden: string[] }[];
	patch: { shown: Record<string, boolean>; patch: Record<string, unknown> }[];
}

const fixture = JSON.parse(
	readFileSync(resolve(__dirname, '../../../../../../docs/contracts/drills/switches.json'), 'utf8')
) as Fixture;

describe('practiceDrills (docs/contracts/drills/switches.json)', () => {
	it.each(fixture.read)('reads $settings', ({ settings, hidden }) => {
		expect([...hiddenDrills(settings)].sort()).toEqual([...hidden].sort());
	});

	it.each(fixture.patch)('patches $shown', ({ shown, patch }) => {
		expect(drillsPatch(shown)).toEqual(patch);
	});

	it('keeps the order of the drills it shows', () => {
		const drills = [{ id: 'a' }, { id: 'b' }, { id: 'c' }];
		expect(shownDrills(drills, { practiceDrills: { b: false } }).map((d) => d.id)).toEqual(['a', 'c']);
		expect(shownDrills(drills, {})).toEqual(drills);
	});

	it('with the AI switch off the AI drills hide too, whatever the workspace says', () => {
		const drills = [{ id: 'tone-pairs' }, { id: 'translation' }];
		expect(shownDrills(drills, {}, false).map((d) => d.id)).toEqual(['tone-pairs']);
		expect([...hiddenDrills({ practiceDrills: { translation: true, 'tone-pairs': false } }, false)].sort()).toEqual(
			['tone-pairs', 'translation']
		);
		expect(shownDrills(drills, {}, true)).toEqual(drills);
	});
});
