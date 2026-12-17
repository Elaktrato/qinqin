import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/milestones/community.json';
import { enabledFamilies, FAMILIES } from './catalogue';
import { communityReached } from './community';

const day = { dayOf: (ms: number) => new Date(ms).toISOString().slice(0, 10) };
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
		const got = communityReached(c.instants, all, day);
		expect(got.reached.map((r) => [r.id, r.day])).toEqual(c.reached);
		expect(got.totals).toEqual(c.totals);
	});

	it('is off without the social permission', () => {
		const off = enabledFamilies({ flashcards: true, reader: true, journal: true, han: false });
		expect([...off].some((f) => FAMILIES.find((d) => d.family === f)?.source === 'social')).toBe(false);
		expect(communityReached(fixture.cases[0]!.instants, off, day)).toEqual({ reached: [], totals: {} });
	});
});
