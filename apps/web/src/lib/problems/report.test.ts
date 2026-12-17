// A problem report's diagnostics and body (docs/contracts/problem-reports/reports.json): the app builds only bodies in
// the forms the server takes, the platform is a few words and never the user agent string, and a draft becomes a body
// only with a summary.
import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/problem-reports/reports.json';
import { PROBLEM_KINDS, PROBLEM_STATUSES } from '#lib/api/problems.ts';
import { isClientErrorReport } from '#lib/errors/report.ts';
import { MAX_RECENT_ERRORS } from '#lib/errors/recent.ts';
import {
	buildDiagnostics,
	isIssueUrl,
	MAX_DETAILS,
	MAX_ISSUE_URL,
	MAX_NOTE,
	MAX_SUMMARY,
	platformOf,
	problemInput,
	screenOf,
	type DiagnosticsEnv
} from './report';

const PLATFORM = /^[A-Za-z0-9 ._()/-]{0,64}$/;

const env: DiagnosticsEnv = {
	version: '8701c119.mio2k3x1',
	client: 'android',
	userAgent:
		'Mozilla/5.0 (Linux; Android 15; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.6778.39 Mobile Safari/537.36',
	width: 390.4,
	height: 844,
	language: 'en',
	studyLanguage: 'zh',
	online: true,
	installed: true,
	errors: [{ at: '2026-12-17T09:00:00Z', route: '/grammar/[...rest]', name: 'TypeError', message: 'x' }]
};

describe('the contract', () => {
	it('shares the kinds, statuses and limits', () => {
		expect([...PROBLEM_KINDS]).toEqual(fixture.kinds);
		expect([...PROBLEM_STATUSES]).toEqual(fixture.statuses);
		expect({
			summary: MAX_SUMMARY,
			details: MAX_DETAILS,
			note: MAX_NOTE,
			issueUrl: MAX_ISSUE_URL,
			errors: MAX_RECENT_ERRORS
		}).toEqual({
			summary: fixture.limits.summary,
			details: fixture.limits.details,
			note: fixture.limits.note,
			issueUrl: fixture.limits.issueUrl,
			errors: fixture.limits.errors
		});
	});

	it('builds diagnostics of the accepted shape', () => {
		const d = buildDiagnostics(env);
		const accepted = fixture.accepted[0].body.diagnostics as Record<string, unknown>;
		expect(Object.keys(d).sort()).toEqual(Object.keys(accepted).sort());
		expect(d).toEqual({
			version: '8701c119.mio2k3x1',
			client: 'android',
			platform: 'Chrome 131 / Android',
			screen: '390x844',
			language: 'en',
			studyLanguage: 'zh',
			online: true,
			installed: true,
			errors: env.errors
		});
		for (const e of d.errors)
			expect(isClientErrorReport({ ...e, version: d.version, client: d.client })).toBe(true);
	});
});

describe('platformOf', () => {
	it.each([
		[env.userAgent, 'Chrome 131 / Android'],
		[
			'Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1',
			'Safari 18 / iOS'
		],
		['Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:133.0) Gecko/20100101 Firefox/133.0', 'Firefox 133 / Windows'],
		[
			'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0',
			'Edge 131 / macOS'
		],
		['', ''],
		['curl/8.0', '']
	])('%s', (ua, want) => {
		const got = platformOf(ua);
		expect(got).toBe(want);
		expect(got).toMatch(PLATFORM);
	});
});

describe('the rest of the diagnostics', () => {
	it('gives the unknowns for values out of their form', () => {
		const d = buildDiagnostics({ ...env, version: 'a b', language: 'EN!', studyLanguage: 'zh_CN', width: NaN });
		expect(d.version).toBe('unknown');
		expect(d.language).toBe('en');
		expect(d.studyLanguage).toBe('');
		expect(d.screen).toBe('');
	});

	it('keeps the last ten errors', () => {
		const errors = Array.from({ length: 12 }, (_, i) => ({ ...env.errors[0], message: String(i) }));
		const d = buildDiagnostics({ ...env, errors });
		expect(d.errors.map((e) => e.message)).toEqual(['2', '3', '4', '5', '6', '7', '8', '9', '10', '11']);
	});

	it('sizes the window', () => {
		expect(screenOf(1280, 720)).toBe('1280x720');
		expect(screenOf(0, 720)).toBe('');
	});
});

describe('problemInput', () => {
	const diagnostics = () => buildDiagnostics(env);

	it('needs a summary and attaches the diagnostics only when asked', () => {
		expect(problemInput({ kind: 'bug', summary: '  ', details: '', attach: true }, diagnostics)).toBeNull();
		expect(
			problemInput({ kind: 'idea', summary: ' Dark\n mode ', details: ' x ', attach: false }, diagnostics)
		).toEqual({ kind: 'idea', summary: 'Dark mode', details: 'x', diagnostics: null });
		expect(
			problemInput({ kind: 'bug', summary: 'a', details: '', attach: true }, diagnostics)?.diagnostics
		).toEqual(diagnostics());
	});

	it('drops the control characters the server refuses, keeping line breaks and tabs', () => {
		expect(
			problemInput(
				{ kind: 'bug', summary: 'a\fb\u2028c', details: 'one\rtwo\r\nthree\v\tfour\u0000', attach: false },
				diagnostics
			)
		).toEqual({ kind: 'bug', summary: 'abc', details: 'one\ntwo\nthree\tfour', diagnostics: null });
	});

	it('refuses texts over their limits', () => {
		expect(
			problemInput({ kind: 'bug', summary: 'x'.repeat(121), details: '', attach: false }, diagnostics)
		).toBeNull();
		expect(
			problemInput({ kind: 'bug', summary: 'x', details: 'x'.repeat(4001), attach: false }, diagnostics)
		).toBeNull();
	});
});

describe('isIssueUrl', () => {
	it.each([
		['https://github.com/o/r/issues/1', true],
		['', true],
		['http://github.com/o/r/issues/1', false],
		['javascript:alert(1)', false],
		['https://user@github.com/x', false],
		['https://github.com/a b', false],
		['https://example.com/<img/src=x/onerror=alert(1)>', false],
		['https://a.b/x"><script>', false],
		['https://github.com/o/r/issues/1#](javascript:x(1))', false]
	])('%s', (raw, ok) => {
		expect(isIssueUrl(raw)).toBe(ok);
	});
});
