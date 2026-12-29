import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/health/report.json';
import type { HealthAnswer, HealthFinding } from '#lib/api/adminHealth.ts';
import {
	AREA_LABELS,
	FINDING_KEYS,
	REPAIR_LABELS,
	areas,
	findingText,
	fixOf,
	keptLine,
	summaryLine
} from './healthView';

// docs/contracts/health/report.json: the checks, codes and answers the server sends.
const answer = fixture.answer as unknown as HealthAnswer;

/** Codes only the command line gives (the web runs the quick checks with a request): their English line is shown. */
const CLI_ONLY = ['settings.proxy.cliOnly', 'seed.pins.ok', 'seed.pins.missingFile', 'seed.pins.mismatch'];

describe('the contract', () => {
	it('words every code the web can meet', () => {
		const want: string[] = [];
		for (const c of fixture.checks) for (const code of Object.keys(c.codes)) want.push(`${c.id}.${code}`);
		expect(Object.keys(FINDING_KEYS).sort()).toEqual(want.filter((k) => !CLI_ONLY.includes(k)).sort());
	});
	it('labels every area and repair', () => {
		const ids = [...new Set(fixture.checks.map((c) => c.id.split('.')[0]))];
		expect(Object.keys(AREA_LABELS)).toEqual(ids);
		expect(Object.keys(REPAIR_LABELS)).toEqual(fixture.repairs);
	});
	it('words every finding of the fixture answer with its params', () => {
		for (const f of answer.report.findings) {
			expect(FINDING_KEYS[`${f.check}.${f.code}`]).toBeDefined();
			expect(findingText(f)).not.toBe('');
		}
		const disk = answer.report.findings.find((f) => f.check === 'storage.disk')!;
		expect(findingText(disk)).toBe('40 GB of 100 GB is free on the data volume.');
	});
});

describe('findingText', () => {
	const base: HealthFinding = {
		check: 'storage.disk',
		code: 'low',
		level: 'warning',
		params: { freeBytes: 1500000000, totalBytes: 100000000000 },
		message: 'x',
		fix: null
	};
	it('formats sizes and counts', () => {
		expect(findingText(base)).toBe('Only 1.5 GB of 100 GB is free on the data volume.');
		expect(findingText({ ...base, check: 'search.index', code: 'missing', params: { count: 1 } })).toBe(
			'1 journal entry or sentence is missing from the search index.'
		);
	});
	it("falls back to the server's line for an unknown code or missing params", () => {
		expect(findingText({ ...base, code: 'newThing', message: 'Something new.' })).toBe('Something new.');
		expect(findingText({ ...base, params: {}, message: 'Server line.' })).toBe('Server line.');
		expect(findingText({ ...base, check: 'settings.proxy', code: 'cliOnly', message: 'CLI line.' })).toBe(
			'CLI line.'
		);
	});
});

describe('areas', () => {
	it('groups the findings by area in report order, problems and warnings apart from the passed checks', () => {
		const got = areas(answer.report);
		expect(got.map((a) => a.id)).toEqual([
			'database',
			'packs',
			'packages',
			'search',
			'settings',
			'storage',
			'seed'
		]);
		const packs = got.find((a) => a.id === 'packs')!;
		expect(packs.attention.map((f) => f.code)).toEqual(['missing']);
		expect(packs.passed).toHaveLength(3);
		expect(packs.level).toBe('warning');
		expect(got.find((a) => a.id === 'packages')!.level).toBe('problem');
		expect(got.find((a) => a.id === 'database')!.level).toBe('ok');
	});
});

describe('fixOf and summaryLine', () => {
	it('reads a command, a Settings link or a repair; nothing for a passed check', () => {
		const [, , , , , licence, , , stale] = answer.report.findings;
		expect(fixOf(licence)).toEqual({ command: 'qinqin seed' });
		expect(fixOf(stale)).toEqual({ repair: 'rebuildPackages' });
		expect(fixOf({ ...licence, fix: { command: '', settings: 'email', repair: '' } })).toEqual({
			href: '/settings?tab=admin&section=email',
			section: 'Email'
		});
		expect(fixOf(answer.report.findings[0])).toEqual({});
		expect(fixOf({ ...licence, level: 'ok' })).toEqual({});
		expect(fixOf({ ...licence, fix: { command: '', settings: 'nowhere', repair: '' } })).toEqual({});
	});
	it('counts the levels', () => {
		expect(summaryLine(answer.report)).toBe('18 checks passed, 3 warnings, 1 problem');
	});
});

describe('the post-quantum check (#449)', () => {
	const pq = answer.report.findings.find((f) => f.check === 'settings.postQuantum')!;
	const guide = 'https://github.com/Elaktrato/qinqin/wiki/Admin-hardening#post-quantum-key-exchange-at-the-proxy';
	it('words the classical exchange and links the proxy guidance', () => {
		expect(findingText(pq)).toBe(
			'The reverse proxy at qq.example.org uses only the classical key exchange X25519. Traffic recorded today could be decrypted by a future quantum computer.'
		);
		expect(fixOf(pq)).toEqual({ docs: guide });
	});
	it('words TLS 1.2 and a failed connection with its reason', () => {
		expect(
			findingText({
				...pq,
				code: 'oldTls',
				params: { host: 'qq.example.org', version: 'TLS 1.2', group: 'X25519' }
			})
		).toBe(
			'The reverse proxy at qq.example.org uses TLS 1.2, which has no post-quantum key exchange. Turn on TLS 1.3.'
		);
		const failed: HealthFinding = {
			...pq,
			code: 'unreachable',
			level: 'warning',
			params: { host: 'qq.example.org', reason: 'certificate' },
			fix: null
		};
		expect(findingText(failed)).toBe(
			'The server could not connect to qq.example.org to check its key exchange: the certificate is not trusted.'
		);
		expect(
			findingText({
				...failed,
				params: { host: 'qq.example.org', reason: 'somethingNew' },
				message: 'Server line.'
			})
		).toBe('Server line.');
		expect(
			findingText({ ...pq, code: 'privateAddress', level: 'ok', params: { host: 'qinqin.lan' }, fix: null })
		).toBe(
			'Not checked: qinqin.lan is a local or private address, and the server does not connect to such addresses.'
		);
	});
	it('links only a wiki page, and nothing for a passed check', () => {
		expect(
			fixOf({ ...pq, fix: { command: '', settings: '', repair: '', docs: 'https://evil.example/x' } })
		).toEqual({});
		expect(fixOf({ ...pq, fix: { command: '', settings: '', repair: '', docs: '../x' } })).toEqual({});
		expect(fixOf({ ...pq, level: 'ok' })).toEqual({});
		expect(fixOf({ ...pq, fix: { command: '', settings: '', repair: '' } })).toEqual({}); // an older server
	});
});

describe('keptLine', () => {
	it('names the age of slow checks kept from an earlier run', () => {
		expect(keptLine('2026-12-01T07:00:00Z', '2026-12-01T10:00:00Z')).toBe('3 hours ago');
		expect(keptLine('2026-11-30T10:00:00Z', '2026-12-01T09:00:00Z')).toBe('23 hours ago');
	});

	it('says nothing for this run, a run seconds ago or a missing time', () => {
		expect(keptLine('2026-12-01T10:00:00Z', '2026-12-01T10:00:00Z')).toBe('');
		expect(keptLine('2026-12-01T09:59:30Z', '2026-12-01T10:00:00Z')).toBe('');
		expect(keptLine('', '2026-12-01T10:00:00Z')).toBe('');
	});
});
