import { describe, expect, it } from 'vitest';
import { startModeOf } from './searchStart';

const params = (q: string) => new URLSearchParams(q);

describe('startModeOf', () => {
	it('reads the widget’s and the shortcuts’ start', () => {
		expect(startModeOf(params('start=lookup'))).toBe('lookup');
		expect(startModeOf(params('start=add'))).toBe('add');
	});
	it('is null for anything else', () => {
		expect(startModeOf(params(''))).toBeNull();
		expect(startModeOf(params('q=x'))).toBeNull();
		expect(startModeOf(params('start=ADD'))).toBeNull();
		expect(startModeOf(params('start=other'))).toBeNull();
	});
});
