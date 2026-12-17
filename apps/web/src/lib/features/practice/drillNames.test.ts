import { describe, expect, it } from 'vitest';
import { DRILL_IDS } from '#lib/studycore/drills.ts';
import { t } from '#lib/i18n/index.ts';
import { DRILLS } from './drills';
import { DRILL_NAMES } from './drillNames';

describe('DRILL_NAMES', () => {
	it('names every registered drill, and nothing else', () => {
		expect(Object.keys(DRILL_NAMES).sort()).toEqual([...DRILL_IDS].sort());
	});

	it('is each drill’s own title', () => {
		for (const drill of DRILLS) expect(t(DRILL_NAMES[drill.id]), drill.id).toBe(drill.title);
	});
});
