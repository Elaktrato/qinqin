// docs/contracts/readnext/target.json: the workspace-settings key readNext {target}.
import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/readnext/target.json';
import settingsFixture from '../../../../../../../docs/contracts/settings/workspace-settings.json';
import {
	READ_NEXT_KEY,
	TARGET_DEFAULT,
	TARGET_MAX,
	TARGET_MIN,
	TARGETS,
	oneNewWordIn,
	readTarget,
	targetPatch
} from './target';

describe('read next target (contract)', () => {
	it('uses the fixture key and bounds', () => {
		expect(fixture.rule).toBe('readnext/target');
		expect(READ_NEXT_KEY).toBe(fixture.key);
		expect([TARGET_DEFAULT, TARGET_MIN, TARGET_MAX]).toEqual([fixture.default, fixture.min, fixture.max]);
		expect(TARGETS).toEqual([90, 91, 92, 93, 94, 95, 96, 97, 98]);
	});
	it('is a workspace-settings key', () => {
		expect(settingsFixture.keys.some((k) => k.key === READ_NEXT_KEY)).toBe(true);
	});
	for (const c of fixture.parse) {
		it(`parse: ${c.name}`, () => expect(readTarget(c.settings as Record<string, unknown> | null)).toBe(c.expect));
	}
	for (const c of fixture.patch) {
		it(`patch: ${c.target}`, () => expect(targetPatch(c.target)).toEqual(c.expect));
	}
	for (const c of fixture.oneIn) {
		it(`one new word in: ${c.target}`, () => expect(oneNewWordIn(c.target)).toBe(c.expect));
	}
});
