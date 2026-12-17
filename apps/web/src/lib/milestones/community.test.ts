import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/milestones/community.json';
import { enabledFamilies, FAMILIES } from './catalogue';
import { communityReached } from './community';

type Days = Readonly<Record<string, readonly string[]>>;
const day = { dayStart: (d: string) => Date.parse(`${d}T00:00:00Z`) };
const all = enabledFamilies({ flashcards: true, reader: true, journal: true, social: true, han: false });

describe('milestones/community.json: the Community families', () => {
	it('names the social families, in catalogue order, with the server caps at their highest tier', () => {
		const social = FAMILIES.filter((f) => f.source === 'social');
		expect(fixture.families.map((f) => f.family)).toEqual(social.map((f) => f.family));
		for (const f of fixture.families) {
			expect(f.cap).toBe(Math.max(...(social.find((s) => s.family === f.family)?.thresholds ?? [])));
		}
	});

	it.each(fixture.cases)('$name', (c) => {
		const got = communityReached(c.days as Days, all, day);
		expect(got.reached.map((r) => [r.id, r.day])).toEqual(c.reached);
		expect(got.totals).toEqual(c.totals);
	});

	it('is off without the social permission', () => {
		const off = enabledFamilies({ flashcards: true, reader: true, journal: true, han: false });
		expect([...off].some((f) => FAMILIES.find((d) => d.family === f)?.source === 'social')).toBe(false);
		expect(communityReached(fixture.cases[0]!.days as Days, off, day)).toEqual({ reached: [], totals: {} });
	});
});
