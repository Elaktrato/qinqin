import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/health/report.json';
import type { HealthAnswer, HealthFinding } from '#lib/api/adminHealth.ts';
import { AREA_LABELS, FINDING_KEYS, REPAIR_LABELS, areas, findingText, fixOf, summaryLine } from './healthView';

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
	const base: HealthFinding = { check: 'storage.disk', code: 'low', level: 'warning', params: { freeBytes: 1500000000, totalBytes: 100000000000 }, message: 'x', fix: null };
	it('formats sizes and counts', () => {
		expect(findingText(base)).toBe('Only 1.5 GB of 100 GB is free on the data volume.');
		expect(findingText({ ...base, check: 'search.index', code: 'missing', params: { count: 1 } })).toBe(
			'1 journal entry or sentence is missing from the search index.'
		);
	});
	it("falls back to the server's line for an unknown code or missing params", () => {
		expect(findingText({ ...base, code: 'newThing', message: 'Something new.' })).toBe('Something new.');
		expect(findingText({ ...base, params: {}, message: 'Server line.' })).toBe('Server line.');
		expect(findingText({ ...base, check: 'settings.proxy', code: 'cliOnly', message: 'CLI line.' })).toBe('CLI line.');
	});
});

describe('areas', () => {
	it('groups the findings by area in report order, problems and warnings apart from the passed checks', () => {
		const got = areas(answer.report);
		expect(got.map((a) => a.id)).toEqual(['database', 'packs', 'packages', 'search', 'settings', 'storage', 'seed']);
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
		expect(summaryLine(answer.report)).toBe('18 checks passed, 2 warnings, 1 problem');
	});
});
