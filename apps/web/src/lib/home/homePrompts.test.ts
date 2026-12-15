import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { rowFamilyOf } from '#lib/sync/keyed.ts';
import {
	HOME_PROMPTS_KEY,
	LEVEL_CHECK_SNOOZE_DAYS,
	isLevelCheckSnoozed,
	mergeHomePrompts,
	parseHomePrompts,
	shownAfterHide,
	withHomePrompts
} from './homePrompts';

// docs/contracts/settings/home-prompts.json: the user-global keyed row "home-prompts".
const fixture = JSON.parse(
	readFileSync(resolve(__dirname, '../../../../../docs/contracts/settings/home-prompts.json'), 'utf8')
) as {
	key: string;
	scope: string;
	row: unknown;
	snoozeDays: number;
	parse: { name: string; value: unknown; expect: unknown }[];
	write: {
		name: string;
		stored: unknown;
		change: { levelCheck?: Record<string, string>; milestonesHiddenAt?: string };
		expect: unknown;
	}[];
	snooze: { name: string; levelCheck: Record<string, string>; language: string; now: string; snoozed: boolean }[];
	card: { name: string; milestonesHiddenAt: string | null; reachedAt: string[]; expect: string[] }[];
};

describe('docs/contracts/settings/home-prompts.json', () => {
	it('names a user-global keyed family and the snooze period', () => {
		expect(HOME_PROMPTS_KEY).toBe(fixture.key);
		expect(rowFamilyOf(fixture.key)?.scope).toBe(fixture.scope);
		expect(LEVEL_CHECK_SNOOZE_DAYS).toBe(fixture.snoozeDays);
		expect(parseHomePrompts(fixture.row)).toEqual(fixture.parse[0].expect);
	});

	for (const c of fixture.parse) {
		it(`parse: ${c.name}`, () => expect(parseHomePrompts(c.value)).toEqual(c.expect));
	}
	for (const c of fixture.write) {
		it(`write: ${c.name}`, () => expect(withHomePrompts(c.stored, c.change)).toEqual(c.expect));
	}
	for (const c of fixture.snooze) {
		it(`snooze: ${c.name}`, () => {
			const prompts = { levelCheck: c.levelCheck, milestonesHiddenAt: null };
			expect(isLevelCheckSnoozed(prompts, c.language, Date.parse(c.now))).toBe(c.snoozed);
		});
	}
	for (const c of fixture.card) {
		it(`card: ${c.name}`, () => {
			const reached = c.reachedAt.map((at, i) => ({ id: `m${i}`, at: Date.parse(at) }));
			const shown = shownAfterHide(reached, { levelCheck: {}, milestonesHiddenAt: c.milestonesHiddenAt });
			expect(shown.map((r) => new Date(r.at).toISOString().replace('.000Z', 'Z'))).toEqual(c.expect);
		});
	}
});

describe('mergeHomePrompts', () => {
	it('keeps the later stamp of each member', () => {
		expect(
			mergeHomePrompts(
				{
					levelCheck: { zh: '2026-12-01T00:00:00Z', ja: '2026-12-05T00:00:00Z' },
					milestonesHiddenAt: '2026-12-07T00:00:00Z'
				},
				{ levelCheck: { zh: '2026-12-03T00:00:00Z' }, milestonesHiddenAt: null }
			)
		).toEqual({
			levelCheck: { zh: '2026-12-03T00:00:00Z', ja: '2026-12-05T00:00:00Z' },
			milestonesHiddenAt: '2026-12-07T00:00:00Z'
		});
	});
});
