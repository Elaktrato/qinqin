import { describe, expect, it } from 'vitest';
import { formError, fromLocalInput, localInputValue, messageLength, startChange, statusLine } from './maintenanceView';

describe('maintenanceView', () => {
	it('round-trips the expected end through the device zone', () => {
		const iso = '2026-12-02T12:30:00Z';
		expect(fromLocalInput(localInputValue(iso))).toBe(iso);
		expect(localInputValue(null)).toBe('');
		expect(localInputValue('nonsense')).toBe('');
		expect(fromLocalInput('')).toBeNull();
		expect(fromLocalInput('not a time')).toBeNull();
	});

	it('counts characters as code points, after trimming', () => {
		expect(messageLength('  字字  ')).toBe(2);
		expect(messageLength('😀')).toBe(1);
	});

	it('refuses a message over 500 characters and an end that is not ahead', () => {
		const now = Date.parse('2026-12-02T10:00:00Z');
		expect(formError({ message: 'a'.repeat(500), until: '' }, now)).toBe('');
		expect(formError({ message: 'a'.repeat(501), until: '' }, now)).not.toBe('');
		expect(formError({ message: '', until: localInputValue('2026-12-02T09:00:00Z') }, now)).not.toBe('');
		expect(formError({ message: '', until: localInputValue('2026-12-02T11:00:00Z') }, now)).toBe('');
	});

	it('builds the PUT body', () => {
		expect(startChange({ message: '  Back soon. ', until: '' })).toEqual({
			active: true,
			message: 'Back soon.',
			until: null
		});
		expect(startChange({ message: '', until: localInputValue('2026-12-02T12:00:00Z') }).until).toBe(
			'2026-12-02T12:00:00Z'
		);
	});

	it('says whether it is on', () => {
		const base = { message: '', until: null, forced: false, writesInFlight: 0 };
		expect(statusLine({ ...base, active: false, since: null })).not.toBe(
			statusLine({ ...base, active: true, since: null })
		);
		expect(statusLine({ ...base, active: true, since: '2026-12-02T10:00:00Z' })).toMatch(/\d/);
	});
});
