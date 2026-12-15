// Client error reports (#490, docs/contracts/client-errors/): the scrub cases both sides pass, a report's fields in
// the forms the server takes (reports.json), and the reporter: only signed in, the same error once, a cap a page.
import { describe, expect, it, vi } from 'vitest';
import scrub from '../../../../../docs/contracts/client-errors/scrub.json';
import reports from '../../../../../docs/contracts/client-errors/reports.json';
import {
	MAX_MESSAGE,
	MAX_PER_PAGE,
	UNKNOWN_ROUTE,
	buildReport,
	createReporter,
	scrubMessage,
	type ClientErrorReport
} from './report';

describe('scrubMessage (scrub.json)', () => {
	it('has the contract maximum', () => {
		expect(scrub.maxMessage).toBe(MAX_MESSAGE);
	});
	for (const c of scrub.cases) {
		it(c.name, () => {
			expect(scrubMessage(c.in)).toBe(c.out);
			expect(scrubMessage(c.out)).toBe(c.out);
		});
	}
	it('bounds a message of any length', () => {
		expect(scrubMessage('a '.repeat(100_000))).toHaveLength(MAX_MESSAGE - 1);
	});
});

describe('buildReport', () => {
	it('the route id, the name, the scrubbed message, the version and the client', () => {
		expect(
			buildReport(
				new TypeError('No lesson 42 for 私 at https://x.example/grammar/a/b?ws=3'),
				'/grammar/[...rest]',
				'8701c119.mio2k3x1',
				'android'
			)
		).toEqual({
			route: '/grammar/[...rest]',
			name: 'TypeError',
			message: 'No lesson # for … at <url>',
			version: '8701c119.mio2k3x1',
			client: 'android'
		});
	});
	it('never an address or an odd name or version: the fallbacks', () => {
		const r = buildReport({ name: 'Weird name!', message: 7 }, '/entry/42?q=水', 'a b', 'web');
		expect(r).toEqual({ route: UNKNOWN_ROUTE, name: 'Error', message: '', version: 'unknown', client: 'web' });
		expect(buildReport(new Error('x'), '/', undefined as unknown as string, 'web').version).toBe('unknown');
		expect(buildReport('a thrown string with 私の名前', null, '1', 'web')).toEqual({
			route: UNKNOWN_ROUTE,
			name: 'NonError',
			message: '',
			version: '1',
			client: 'web'
		});
	});
	it("builds only bodies of the server's form (reports.json accepted)", () => {
		const keys = Object.keys(reports.accepted[0].body).sort();
		for (const c of reports.accepted) expect(Object.keys(c.body).sort()).toEqual(keys);
		const built = buildReport(new RangeError('x'), '/(app)/study', 'nogit.1', 'web');
		expect(Object.keys(built).sort()).toEqual(keys);
	});
});

function reporter(signedIn = true, send = vi.fn((_r: ClientErrorReport) => Promise.resolve())) {
	const report = createReporter({ signedIn: () => signedIn, send, version: 'v1', client: () => 'web' });
	return { report, send };
}

describe('createReporter', () => {
	it('sends one report for an error', () => {
		const { report, send } = reporter();
		expect(report(new TypeError('boom'), '/study')).toBe(true);
		expect(send).toHaveBeenCalledTimes(1);
		expect(send).toHaveBeenCalledWith({
			route: '/study',
			name: 'TypeError',
			message: 'boom',
			version: 'v1',
			client: 'web'
		});
	});
	it('sends nothing while signed out', () => {
		const { report, send } = reporter(false);
		expect(report(new TypeError('boom'), '/study')).toBe(false);
		expect(send).not.toHaveBeenCalled();
	});
	it('the same error once, and at most a few a page', () => {
		const { report, send } = reporter();
		report(new TypeError('boom'), '/study');
		report(new TypeError('boom'), '/study');
		expect(send).toHaveBeenCalledTimes(1);
		for (let i = 0; i < 20; i++) report(new TypeError(`boom ${'x'.repeat(i)}`), '/study');
		expect(send).toHaveBeenCalledTimes(MAX_PER_PAGE);
	});
	it('a failed send is dropped, never thrown', async () => {
		const send = vi.fn(() => Promise.reject(new Error('offline')));
		const { report } = reporter(true, send);
		expect(report(new Error('boom'), '/')).toBe(true);
		await Promise.resolve();
		expect(send).toHaveBeenCalledTimes(1);
	});
});
