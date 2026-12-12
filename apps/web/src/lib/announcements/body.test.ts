import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/announcements/body.json';
import { splitBody } from './body';

describe('body.json: the announcement body is text with http(s) links only', () => {
	for (const c of fx.cases.filter((c) => c.valid)) {
		it(c.name, () => {
			expect(splitBody(c.text)).toEqual(c.segments);
		});
	}
	it('never makes a link of another scheme', () => {
		for (const s of splitBody('javascript:alert(1) vbscript:x data:x file:///etc/passwd'))
			expect('link' in s).toBe(false);
	});
	it('a very long address stays text', () => {
		const long = 'https://example.org/' + 'a'.repeat(2100);
		expect(splitBody(long)).toEqual([{ text: long }]);
	});
});
