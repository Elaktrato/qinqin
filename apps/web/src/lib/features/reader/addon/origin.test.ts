import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/addon/origins.json';
import { isExtensionOrigin, ownOrigin } from './origin';

// docs/contracts/addon/origins.json: one item of QINQIN_EXTENSION_ORIGINS is an origin the add-on can have.
describe('addon/origins.json', () => {
	const single = fixture.cases.filter(
		(c) => !c.value.includes(',') && c.value.trim() !== '' && c.value.trim().toLowerCase() !== 'none'
	);
	it('has single-item cases of both kinds', () => {
		expect(single.some((c) => c.error)).toBe(true);
		expect(single.some((c) => !c.error)).toBe(true);
	});
	it.each(single)('$name', (c) => {
		expect(isExtensionOrigin(c.value.trim())).toBe(!c.error);
	});
	it('the default is an add-on origin', () => {
		for (const o of fixture.default) expect(isExtensionOrigin(o)).toBe(true);
	});
});

describe('ownOrigin', () => {
	it('takes the origin of an extension page', () => {
		expect(ownOrigin('chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg/')).toBe(
			'chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg'
		);
		expect(ownOrigin('moz-extension://0b5c9a4e-8f1d-4c2b-9e3a-7d6f5e4c3b2a/options.html')).toBe(
			'moz-extension://0b5c9a4e-8f1d-4c2b-9e3a-7d6f5e4c3b2a'
		);
	});
	it('is null for a web page or junk', () => {
		expect(ownOrigin('https://example.com/')).toBeNull();
		expect(ownOrigin('not a url')).toBeNull();
	});
});
