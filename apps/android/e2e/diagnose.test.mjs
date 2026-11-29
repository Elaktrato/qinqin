// The driver's reading of a page that never navigated (#352).
import { describe, expect, it } from 'vitest';
import { diagnose, PAGE_STATE } from './diagnose.mjs';

const ok = { status: 200, ms: 12 };
const base = {
	href: 'http://localhost:8085/',
	readyState: 'complete',
	visibility: 'visible',
	text: 'Good evening',
	token: true,
	controller: 'activated',
	worker: { active: 'activated', waiting: false, installing: false },
	probes: { shell: ok, api: ok, bypass: ok },
	targets: ['http://localhost:8085/']
};

describe('diagnose', () => {
	it('names a second page target first', () => {
		expect(diagnose({ ...base, targets: ['http://localhost:8085/', 'http://localhost:8085/login'] })).toMatch(/2 page targets/);
	});

	it('names a page that is not signed in', () => {
		expect(diagnose({ ...base, token: false })).toMatch(/not signed in/);
		expect(diagnose({ ...base, href: 'http://localhost:8085/login' })).toMatch(/not signed in/);
	});

	it('tells a stuck worker from a stuck origin by the bypassed probe', () => {
		expect(diagnose({ ...base, probes: { shell: { timeout: 5000 }, api: ok, bypass: ok } })).toMatch(/service worker does not answer/);
		expect(diagnose({ ...base, probes: { shell: ok, api: { timeout: 5000 }, bypass: ok } })).toMatch(/service worker does not answer/);
		expect(diagnose({ ...base, probes: { shell: { timeout: 5000 }, api: { timeout: 5000 }, bypass: { timeout: 5000 } } })).toMatch(/nothing answers/);
	});

	it('names an uncontrolled page and a document that is still loading', () => {
		expect(diagnose({ ...base, controller: null })).toMatch(/not controlled/);
		expect(diagnose({ ...base, readyState: 'interactive' })).toMatch(/still loading \(interactive\)/);
	});

	it('says when everything answers, and copes with no state', () => {
		expect(diagnose(base)).toMatch(/answer: look at the text/);
		expect(diagnose(null)).toBe('no page state');
		expect(diagnose({ ...base, probes: { shell: null, api: ok, bypass: ok } })).toMatch(/answer: look at the text/);
	});
});

describe('PAGE_STATE', () => {
	it('is one expression that parses', () => {
		// eslint-disable-next-line no-new-func
		expect(() => new Function(`return ${PAGE_STATE};`)).not.toThrow();
	});
});
