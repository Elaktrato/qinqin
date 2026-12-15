import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/user-overview/overview.json';
import {
	overviewSearch,
	type OverviewDetail,
	type OverviewMembersPage,
	type OverviewUsersPage
} from '#lib/api/overview.ts';
import {
	ADMIN_SORTS,
	CSV_COLUMNS,
	GROUP_SORTS,
	allPages,
	chartBars,
	csvCell,
	csvFileName,
	inactiveOptions,
	overviewCsv,
	reviewsLine,
	sinceLabel,
	sortOptions,
	twoStepLabel
} from './overviewView';

// docs/contracts/user-overview/overview.json: the answers and bounds the server sends.
const adminPage = fixture.adminPage.answer as unknown as OverviewUsersPage;
const detail = fixture.adminDetail.answer as unknown as OverviewDetail;
const groupPage = fixture.groupPage.answer as unknown as OverviewMembersPage;

describe('the contract', () => {
	it('sorts by exactly the server keys of each view', () => {
		expect([...ADMIN_SORTS]).toEqual(fixture.query.adminSorts);
		expect([...GROUP_SORTS]).toEqual(fixture.query.groupSorts);
		for (const o of sortOptions(ADMIN_SORTS)) expect(o.label).not.toBe('');
	});
	it('reads the fixture answers', () => {
		expect(Object.keys(adminPage.users[0]).sort()).toEqual(fixture.fields.serverAdmin.row);
		expect(Object.keys(groupPage.members[0]).sort()).toEqual(fixture.fields.groupAdmin.row);
		expect(Object.keys(adminPage.users[0].security).sort()).toEqual(fixture.fields.serverAdmin.security);
		expect(detail.days[0]).toEqual({ day: '2026-11-29', reviews: 30, active: true });
	});
	it('exports every row field of the server admin view', () => {
		const flat = [
			...fixture.fields.serverAdmin.row.filter((k) => !['activity', 'security'].includes(k)),
			...fixture.fields.serverAdmin.activity,
			...fixture.fields.serverAdmin.security
		];
		expect([...CSV_COLUMNS].sort()).toEqual(flat.sort());
	});
	it('offers inactive filters inside the server bounds', () => {
		for (const o of inactiveOptions().slice(1)) {
			expect(Number(o.value)).toBeGreaterThanOrEqual(fixture.query.inactiveDays.min);
			expect(Number(o.value)).toBeLessThanOrEqual(fixture.query.inactiveDays.max);
		}
	});
});

describe('labels', () => {
	it('says when someone was last active in whole days', () => {
		expect(sinceLabel({ daysSinceActive: null, reviews7: 0, reviews30: 0 })).toBe('Never studied');
		expect(sinceLabel({ daysSinceActive: 0, reviews7: 0, reviews30: 0 })).toBe('Studied in the last 24 hours');
		expect(sinceLabel({ daysSinceActive: 1, reviews7: 0, reviews30: 0 })).toBe('Last studied 1 day ago');
		expect(sinceLabel({ daysSinceActive: 12, reviews7: 0, reviews30: 0 })).toBe('Last studied 12 days ago');
	});
	it('counts reviews', () => {
		expect(reviewsLine(adminPage.users[0].activity)).toBe('Reviews: 140 in 7 days, 512 in 30 days');
	});
	it('names the second factors', () => {
		expect(twoStepLabel(adminPage.users[0].security)).toBe('Two-step sign-in: authenticator app and 1 passkey');
		expect(twoStepLabel(adminPage.users[1].security)).toBe('No two-step sign-in');
	});
});

describe('overviewSearch', () => {
	it('sends only what is set', () => {
		expect(overviewSearch({})).toBe('');
		expect(overviewSearch({ sort: 'username', order: 'asc', q: '  ' })).toBe('');
		expect(
			overviewSearch({
				offset: 50,
				limit: 50,
				sort: 'reviews7',
				order: 'desc',
				inactiveDays: 7,
				group: 3,
				noTwoStep: true,
				q: ' ann '
			})
		).toBe('?offset=50&limit=50&sort=reviews7&order=desc&inactiveDays=7&group=3&noTwoStep=1&q=ann');
	});
});

describe('the CSV export', () => {
	it('writes field names and one line per user', () => {
		const csv = overviewCsv(adminPage.users);
		const lines = csv.split('\r\n');
		expect(lines[0]).toBe(CSV_COLUMNS.join(','));
		expect(lines[1]).toBe(
			'3,ben,ben@example.test,Class 3B,false,false,false,2026-10-01T09:00:00Z,0,140,512,3145728,true,true,false,1,2,2026-12-01T08:10:00Z,2026-12-02T11:40:00Z,1,2026-12-30T00:00:00Z'
		);
		expect(lines[2]).toBe('4,cat,,,false,true,true,2026-11-20T09:00:00Z,,0,0,,false,false,false,0,0,,,0,');
		expect(lines[3]).toBe('');
	});
	it('quotes and defuses formulas', () => {
		expect(csvCell('plain')).toBe('plain');
		expect(csvCell('a, b')).toBe('"a, b"');
		expect(csvCell('say "hi"')).toBe('"say ""hi"""');
		expect(csvCell('=HYPERLINK("x")')).toBe(`"'=HYPERLINK(""x"")"`);
		expect(csvCell('+1')).toBe("'+1");
		expect(csvCell('@me')).toBe("'@me");
		expect(csvCell(-1)).toBe('-1');
		expect(csvCell(null)).toBe('');
		expect(csvCell(true)).toBe('true');
	});
	it('names the file by day', () => {
		expect(csvFileName(new Date(2026, 11, 2, 23))).toBe('qinqin-users-2026-12-02.csv');
	});
	it('walks every page', async () => {
		const all = Array.from({ length: 450 }, (_, i) => i);
		const seen: number[] = [];
		const got = await allPages(async (offset, limit) => {
			seen.push(offset);
			return { total: all.length, rows: all.slice(offset, offset + limit) };
		});
		expect(got).toEqual(all);
		expect(seen).toEqual([0, 200, 400]);
	});
});

describe('chartBars', () => {
	it('scales to the busiest day', () => {
		const bars = chartBars(detail.days);
		expect(bars.map((b) => b.height)).toEqual([1, 0, 0]);
		expect(bars[1].active).toBe(true);
		expect(bars[0].label).toContain('30 reviews');
		expect(chartBars([{ day: '2026-12-01', reviews: 0, active: false }])[0].height).toBe(0);
	});
});
