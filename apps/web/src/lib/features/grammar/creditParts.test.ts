import { describe, expect, it } from 'vitest';
import { creditParts } from './creditParts';

describe('creditParts', () => {
	it('names a web address by its site', () => {
		expect(creditParts('After the syllabus, https://hsk.cn-bj.ufileos.com/3.0/%E6%96%B0.pdf.')).toEqual([
			{ text: 'After the syllabus, ' },
			{ href: 'https://hsk.cn-bj.ufileos.com/3.0/%E6%96%B0.pdf', label: 'hsk.cn-bj.ufileos.com' },
			{ text: '.' }
		]);
	});
	it('keeps text without an address', () => {
		expect(creditParts('qinqin contributors')).toEqual([{ text: 'qinqin contributors' }]);
	});
});
