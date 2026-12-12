import { describe, expect, it } from 'vitest';
import { ADMIN_CONFIRM_KEY, keepAdminConfirmation, safeAdminBack, takeAdminConfirmation } from './providerReturn';

function memory(): Storage & { data: Map<string, string> } {
	const data = new Map<string, string>();
	return {
		data,
		getItem: (k: string) => data.get(k) ?? null,
		setItem: (k: string, v: string) => void data.set(k, v),
		removeItem: (k: string) => void data.delete(k)
	} as unknown as Storage & { data: Map<string, string> };
}

const back = '/settings?tab=admin&section=user&id=7';

describe('safeAdminBack', () => {
	it('allows the admin pages of Settings only', () => {
		expect(safeAdminBack(back)).toBe(back);
		expect(safeAdminBack('/settings?tab=admin')).toBe('/settings?tab=admin');
		expect(safeAdminBack('/settings?tab=account')).toBeNull();
		expect(safeAdminBack('https://evil.example/settings?tab=admin')).toBeNull();
		expect(safeAdminBack('//evil.example/settings?tab=admin')).toBeNull();
		expect(safeAdminBack('/study')).toBeNull();
	});
});

describe('keep and take', () => {
	const kept = { back, action: 'disable', provider: 'Google', confirmation: 'c1' };

	it('hands the confirmation back once, to the same page', () => {
		const s = memory();
		expect(keepAdminConfirmation(s, kept)).toBe(true);
		expect(takeAdminConfirmation(s, back)).toEqual(kept);
		expect(takeAdminConfirmation(s, back)).toBeNull();
	});

	it('leaves it for another part of the same page that knows the action (#367)', () => {
		const s = memory();
		keepAdminConfirmation(s, kept);
		expect(takeAdminConfirmation(s, back, () => false)).toBeNull();
		expect(s.data.has(ADMIN_CONFIRM_KEY)).toBe(true);
		expect(takeAdminConfirmation(s, back, (a) => a === kept.action)).toEqual(kept);
		expect(s.data.has(ADMIN_CONFIRM_KEY)).toBe(false);
	});

	it('drops it on another page', () => {
		const s = memory();
		keepAdminConfirmation(s, kept);
		expect(takeAdminConfirmation(s, '/settings?tab=admin&section=user&id=8')).toBeNull();
		expect(s.data.has(ADMIN_CONFIRM_KEY)).toBe(false);
	});

	it('refuses a page outside the admin area and broken entries', () => {
		const s = memory();
		expect(keepAdminConfirmation(s, { ...kept, back: '/settings?tab=account' })).toBe(false);
		s.setItem(ADMIN_CONFIRM_KEY, '{nope');
		expect(takeAdminConfirmation(s, back)).toBeNull();
		s.setItem(ADMIN_CONFIRM_KEY, JSON.stringify({ ...kept, confirmation: '' }));
		expect(takeAdminConfirmation(s, back)).toBeNull();
	});

	it('survives a storage that refuses', () => {
		const broken = {
			getItem: () => {
				throw new Error('x');
			},
			setItem: () => {
				throw new Error('x');
			},
			removeItem: () => undefined
		};
		expect(keepAdminConfirmation(broken, kept)).toBe(false);
		expect(takeAdminConfirmation(broken, back)).toBeNull();
	});
});
