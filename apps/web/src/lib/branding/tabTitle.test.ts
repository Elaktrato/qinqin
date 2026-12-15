import { describe, expect, it } from 'vitest';
import { brandTitle } from './tabTitle';

describe('brandTitle (#339)', () => {
	it('puts the server name before qinqin', () => {
		expect(brandTitle('Characters · Stats · qinqin', 'Acme', 'qinqin')).toBe('Characters · Stats · Acme · qinqin');
		expect(brandTitle('qinqin', 'Acme', 'qinqin')).toBe('Acme · qinqin');
	});

	it('leaves a branded title, a title of its own and an unbranded server alone', () => {
		expect(brandTitle('Stats · Acme · qinqin', 'Acme', 'qinqin')).toBe('Stats · Acme · qinqin');
		expect(brandTitle('Acme · qinqin', 'Acme', 'qinqin')).toBe('Acme · qinqin');
		expect(brandTitle('Something else', 'Acme', 'qinqin')).toBe('Something else');
		expect(brandTitle('Stats · qinqin', '  ', 'qinqin')).toBe('Stats · qinqin');
	});
});
