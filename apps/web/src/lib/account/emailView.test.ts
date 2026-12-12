import { describe, expect, it } from 'vitest';
import { emailSection, maskEmail } from './emailView';

describe('emailSection', () => {
	it('is hidden while the policy is off or unknown', () => {
		expect(emailSection('off', 'a@b.c').visible).toBe(false);
		expect(emailSection(null, null).visible).toBe(false);
		expect(emailSection('off', null).banner).toBe(false);
	});
	it('is optional and clearable under optional', () => {
		expect(emailSection('optional', 'a@b.c')).toMatchObject({
			visible: true,
			canClear: true,
			label: 'Email (optional)',
			banner: false
		});
		expect(emailSection('optional', null).canClear).toBe(false);
	});
	it('is required, not clearable, and bannered when missing under required', () => {
		expect(emailSection('required', 'a@b.c')).toMatchObject({
			visible: true,
			canClear: false,
			label: 'Email',
			banner: false
		});
		expect(emailSection('required', null).banner).toBe(true);
	});
});

// The Account list shows the address shortened (#366 part 2, SettingsAccount board "el…@example.org"): the more
// private choice for a row anyone near the screen, or a screenshot, sees.
describe('maskEmail', () => {
	it('keeps two letters of the name and the whole domain', () => {
		expect(maskEmail('elak@example.org')).toBe('el…@example.org');
		expect(maskEmail('ab@example.org')).toBe('a…@example.org');
		expect(maskEmail('a@example.org')).toBe('a…@example.org');
	});
	it('anything without one @ is shortened as a whole', () => {
		expect(maskEmail('nonsense')).toBe('no…');
		expect(maskEmail('')).toBe('');
	});
});
