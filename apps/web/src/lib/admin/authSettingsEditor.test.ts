import { describe, expect, it } from 'vitest';
import { patchFromId, savedText } from './authSettingsEditor.svelte.ts';

describe('the sign-in settings editor (#367)', () => {
	it('reads a kept patch back from its action id, known keys only', () => {
		expect(patchFromId('settings:{"mfaEnforced":false}')).toEqual({ mfaEnforced: false });
		expect(patchFromId('settings:{"registration":"open"}')).toEqual({ registration: 'open' });
		expect(patchFromId('settings:{"admin":true}')).toBeNull();
		expect(patchFromId('settings:{}')).toBeNull();
		expect(patchFromId('settings:[1]')).toBeNull();
		expect(patchFromId('settings:not json')).toBeNull();
		expect(patchFromId('delete')).toBeNull();
	});

	it('says what was saved', () => {
		expect(savedText({ registration: 'closed' })).toBe('Registration is now closed.');
		expect(savedText({ emailPolicy: 'required' })).toBe('Email addresses are now required.');
		expect(savedText({ mfaEnforced: true, signOutOthers: true })).toBe('Two-factor policy saved.');
		expect(savedText({ passwordMinLength: 14 })).toBe('Password rules saved.');
	});
});
