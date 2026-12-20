import { describe, expect, it } from 'vitest';
import contract from '../../../../../../../docs/contracts/version/update-check.json';
import {
	CHECK_EVERY_MS,
	MAX_ANSWER_BYTES,
	addonVersion,
	checkDue,
	compareVersions,
	parseLatestRelease,
	readUpdateCheck,
	readUpdateStatus,
	releaseRelation,
	updateNotice,
	updatesItself
} from './update';

// The add-on's own update rules (#754): the server's version comparison, the bounded read of GitHub's answer, the
// once-a-day rule, the notice and which build updates itself (plan 2026-12-20-754-addon-updates.md, rulings 8-11).

describe('releaseRelation (docs/contracts/version/update-check.json relation, the server’s rule)', () => {
	for (const row of contract.relation) {
		it(`${row.installed || '""'} against ${row.latest || '""'} is ${row.update}`, () => {
			expect(releaseRelation(row.installed, row.latest)).toBe(row.update);
		});
	}
});

describe('compareVersions', () => {
	it('orders by semantic version precedence, as server/internal/update/semver.go', () => {
		const ordered = [
			'1.0.0-alpha',
			'1.0.0-alpha.1',
			'1.0.0-alpha.beta',
			'1.0.0-beta',
			'1.0.0-beta.2',
			'1.0.0-beta.11',
			'1.0.0-rc.1',
			'1.0.0',
			'1.0.1',
			'1.2.0',
			'1.10.0',
			'2.0.0'
		];
		for (let i = 0; i + 1 < ordered.length; i++) {
			expect(compareVersions(ordered[i], ordered[i + 1]), `${ordered[i]} < ${ordered[i + 1]}`).toBe(-1);
			expect(compareVersions(ordered[i + 1], ordered[i])).toBe(1);
		}
		expect(compareVersions('v1.2.3+build.5', '1.2.3')).toBe(0);
	});
	it('is null for anything that is not a semantic version', () => {
		for (const bad of [
			'',
			'dev',
			'1.2',
			'1.2.3.4',
			'01.2.3',
			'1.2.3-01',
			'1.2.3-',
			'1.2.3+',
			'v',
			'1.2.x',
			' 1.2.3'
		]) {
			expect(compareVersions(bad, '1.0.0'), bad).toBeNull();
		}
	});
});

const release = (over: Record<string, unknown> = {}) =>
	JSON.stringify({
		tag_name: 'v0.15.0',
		name: 'qinqin v0.15.0',
		draft: false,
		prerelease: false,
		html_url: 'https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0',
		body: 'Notes',
		assets: [],
		...over
	});

describe('parseLatestRelease (GitHub’s answer is untrusted)', () => {
	it('takes the version and builds the release page from the tag itself', () => {
		expect(parseLatestRelease(release())).toEqual({
			version: '0.15.0',
			page: 'https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0'
		});
	});
	it('never takes the answer’s own link', () => {
		const out = parseLatestRelease(release({ html_url: 'https://evil.example/download' }));
		expect(out?.page).toBe('https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0');
	});
	it('refuses drafts, pre-releases and pre-release tags', () => {
		expect(parseLatestRelease(release({ draft: true }))).toBeNull();
		expect(parseLatestRelease(release({ prerelease: true }))).toBeNull();
		expect(parseLatestRelease(release({ prerelease: 'no' }))).toBeNull();
		expect(parseLatestRelease(release({ tag_name: 'v0.15.0-rc.1' }))).toBeNull();
	});
	it('refuses tags that are not v and a semantic version', () => {
		for (const tag of [
			'0.15.0',
			'v0.15',
			'v0.15.0/../../x',
			'v0.15.0+build',
			'v00.15.0',
			'v0.15.0 ',
			'latest',
			'v1.2.3?x=1'
		]) {
			expect(parseLatestRelease(release({ tag_name: tag })), tag).toBeNull();
		}
		expect(parseLatestRelease(release({ tag_name: 15 }))).toBeNull();
		expect(parseLatestRelease(release({ tag_name: `v${'9'.repeat(40)}.0.0` }))).toBeNull();
	});
	it('refuses what is not one JSON object, and anything over the size limit', () => {
		for (const bad of ['', 'not json', '[]', 'null', '"v1.0.0"', '{"tag_name":', '[{"tag_name":"v1.0.0"}]']) {
			expect(parseLatestRelease(bad), bad).toBeNull();
		}
		expect(parseLatestRelease(release({ body: 'x'.repeat(MAX_ANSWER_BYTES) }))).toBeNull();
	});
	it('ignores everything else in the answer, however odd', () => {
		const odd = release({
			body: '<script>alert(1)</script>',
			assets: [{ name: 'x', browser_download_url: 'javascript:1' }]
		});
		expect(parseLatestRelease(odd)?.version).toBe('0.15.0');
		expect(
			parseLatestRelease(
				`{"__proto__": {"draft": true}, "tag_name": "v1.0.0", "draft": false, "prerelease": false}`
			)?.version
		).toBe('1.0.0');
	});
});

describe('checkDue (at most once a day)', () => {
	const now = Date.UTC(2026, 11, 20, 12);
	it('is due without an earlier request, and a day after the last one', () => {
		expect(checkDue({ checkedAt: null, latest: null }, now)).toBe(true);
		expect(checkDue({ checkedAt: now - CHECK_EVERY_MS + 1, latest: null }, now)).toBe(false);
		expect(checkDue({ checkedAt: now - CHECK_EVERY_MS, latest: null }, now)).toBe(true);
		expect(CHECK_EVERY_MS).toBe(24 * 60 * 60 * 1000);
	});
	it('a clock set back (the last request “in the future”) makes it due', () => {
		expect(checkDue({ checkedAt: now + 60_000, latest: null }, now)).toBe(true);
	});
});

describe('the stored state', () => {
	it('readUpdateCheck: only a stored false is off', () => {
		expect(readUpdateCheck(undefined)).toBe(true);
		expect(readUpdateCheck(true)).toBe(true);
		expect(readUpdateCheck('false')).toBe(true);
		expect(readUpdateCheck(false)).toBe(false);
	});
	it('readUpdateStatus keeps a time and a version, and nothing else', () => {
		expect(readUpdateStatus({ checkedAt: 5, latest: '0.15.0' })).toEqual({ checkedAt: 5, latest: '0.15.0' });
		expect(readUpdateStatus({ checkedAt: -1, latest: 'dev' })).toEqual({ checkedAt: null, latest: null });
		expect(readUpdateStatus({ checkedAt: 1.5, latest: '0.15.0-rc.1' })).toEqual({ checkedAt: null, latest: null });
		expect(readUpdateStatus('x')).toEqual({ checkedAt: null, latest: null });
	});
});

describe('updateNotice', () => {
	const base = {
		installed: '0.14.0',
		status: { checkedAt: 1, latest: '0.15.0' },
		dismissed: undefined,
		check: undefined
	};
	it('shows a newer release with its page', () => {
		expect(updateNotice(base)).toEqual({
			version: '0.15.0',
			page: 'https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0'
		});
	});
	it('says nothing for the same, an older or an unknown version, or none', () => {
		expect(updateNotice({ ...base, installed: '0.15.0' })).toBeNull();
		expect(updateNotice({ ...base, installed: '0.16.0' })).toBeNull();
		expect(updateNotice({ ...base, installed: 'dev' })).toBeNull();
		expect(updateNotice({ ...base, status: { checkedAt: 1, latest: null } })).toBeNull();
		expect(updateNotice({ ...base, status: 'junk' })).toBeNull();
	});
	it('Later hides it until a newer version', () => {
		expect(updateNotice({ ...base, dismissed: '0.15.0' })).toBeNull();
		expect(updateNotice({ ...base, dismissed: '0.16.0' })).toBeNull();
		expect(updateNotice({ ...base, dismissed: '0.14.5' })?.version).toBe('0.15.0');
		expect(updateNotice({ ...base, dismissed: 42 })?.version).toBe('0.15.0');
	});
	it('the switch off hides it', () => {
		expect(updateNotice({ ...base, check: false })).toBeNull();
	});
	it('a pre-release of the add-on sees the release it leads to', () => {
		expect(updateNotice({ ...base, installed: '0.15.0-rc.1' })?.version).toBe('0.15.0');
	});
});

describe('the manifest', () => {
	it('updatesItself: a manifest that names a Firefox update_url (Firefox updates it)', () => {
		expect(updatesItself({ version: '1.0.0' })).toBe(false);
		expect(updatesItself({ browser_specific_settings: { gecko: { id: 'x@y' } } })).toBe(false);
		expect(
			updatesItself({
				browser_specific_settings: { gecko: { id: 'x@y', update_url: 'https://example.org/u.json' } }
			})
		).toBe(true);
		expect(updatesItself(null)).toBe(false);
	});
	it('addonVersion: the version name of a pre-release, else the version', () => {
		expect(addonVersion({ version: '0.15.0' })).toBe('0.15.0');
		expect(addonVersion({ version: '0.15.0', version_name: '0.15.0-rc.1' })).toBe('0.15.0-rc.1');
		expect(addonVersion({})).toBe('');
		expect(addonVersion(undefined)).toBe('');
	});
});
