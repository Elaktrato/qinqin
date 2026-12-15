import { describe, expect, it } from 'vitest';
import {
	DEFAULT_SETTINGS,
	lookupsActive,
	normalizeServer,
	pageSettingsOf,
	readEnabled,
	readSettings,
	sameConnection,
	triggerHeld,
	TRIGGER_KEYS
} from './settings';

describe('normalizeServer', () => {
	it.each([
		['https://qinqin.example.org', 'https://qinqin.example.org'],
		['https://qinqin.example.org/', 'https://qinqin.example.org'],
		['  https://qinqin.example.org/study/decks  ', 'https://qinqin.example.org'],
		['http://192.168.1.20:8080', 'http://192.168.1.20:8080'],
		['HTTPS://QinQin.Example.org:443/', 'https://qinqin.example.org'],
		['qinqin.example.org', 'https://qinqin.example.org']
	])('%s -> %s', (input, want) => {
		expect(normalizeServer(input)).toBe(want);
	});
	it.each([
		'',
		'   ',
		'ftp://example.org',
		'javascript:alert(1)',
		'https://',
		'https://user:pass@example.org',
		'http://exa mple.org'
	])('refuses %s', (input) => {
		expect(normalizeServer(input)).toBeNull();
	});
});

describe('readSettings', () => {
	it('gives the defaults for nothing stored', () => {
		expect(readSettings(undefined)).toEqual(DEFAULT_SETTINGS);
		expect(readSettings(null)).toEqual(DEFAULT_SETTINGS);
		expect(readSettings('junk')).toEqual(DEFAULT_SETTINGS);
		expect(DEFAULT_SETTINGS.trigger).toBe('shift');
	});
	it('keeps valid members and drops the rest one by one', () => {
		expect(
			readSettings({ server: 'https://a.example/', token: ' qq_pat_x ', workspaceId: 3, trigger: 'alt' })
		).toEqual({
			server: 'https://a.example',
			token: 'qq_pat_x',
			workspaceId: 3,
			trigger: 'alt'
		});
		expect(readSettings({ server: 'ftp://x', token: 5, workspaceId: -1, trigger: 'meta' })).toEqual(
			DEFAULT_SETTINGS
		);
		expect(readSettings({ workspaceId: 2.5 }).workspaceId).toBeNull();
	});
});

describe('triggerHeld', () => {
	const ev = (m: Partial<Record<'shiftKey' | 'altKey' | 'ctrlKey' | 'metaKey', boolean>>) => ({
		shiftKey: false,
		altKey: false,
		ctrlKey: false,
		metaKey: false,
		...m
	});
	it('needs the chosen key', () => {
		expect(triggerHeld('shift', ev({ shiftKey: true }))).toBe(true);
		expect(triggerHeld('shift', ev({}))).toBe(false);
		expect(triggerHeld('alt', ev({ altKey: true }))).toBe(true);
		expect(triggerHeld('alt', ev({ shiftKey: true }))).toBe(false);
		expect(triggerHeld('ctrl', ev({ ctrlKey: true }))).toBe(true);
	});
	it('plain hover needs no key, but a held Ctrl or Meta (a shortcut) is not a hover', () => {
		expect(triggerHeld('none', ev({}))).toBe(true);
		expect(triggerHeld('none', ev({ shiftKey: true }))).toBe(true);
		expect(triggerHeld('none', ev({ ctrlKey: true }))).toBe(false);
		expect(triggerHeld('none', ev({ metaKey: true }))).toBe(false);
	});
	it('lists the keys the options page offers', () => {
		expect([...TRIGGER_KEYS]).toEqual(['shift', 'alt', 'ctrl', 'none']);
	});
});

describe('the on/off switch (#372)', () => {
	it('is on unless false is stored: nothing stored, or junk, is on', () => {
		expect(readEnabled(undefined)).toBe(true);
		expect(readEnabled(true)).toBe(true);
		expect(readEnabled(false)).toBe(false);
		expect(readEnabled('false')).toBe(true);
		expect(readEnabled(0)).toBe(true);
	});
	it('the page settings carry it, and lookups run only when set up and on', () => {
		const s = readSettings({ server: 'https://a.example', token: 'qq_pat_x', workspaceId: 3, trigger: 'alt' });
		expect(pageSettingsOf(s, false)).toEqual({ configured: true, enabled: false, trigger: 'alt' });
		expect(pageSettingsOf(s, true)).toEqual({ configured: true, enabled: true, trigger: 'alt' });
		expect(lookupsActive({ configured: true, enabled: true, trigger: 'shift' })).toBe(true);
		expect(lookupsActive({ configured: true, enabled: false, trigger: 'shift' })).toBe(false);
		expect(lookupsActive({ configured: false, enabled: true, trigger: 'shift' })).toBe(false);
	});
});

describe('sameConnection', () => {
	const base = { server: 'https://qinqin.example', token: 'qq_fake', workspaceId: 3, trigger: 'shift' } as const;
	it('ignores the trigger key', () => {
		expect(sameConnection(base, { ...base, trigger: 'none' })).toBe(true);
	});
	it.each([{ server: 'https://other.example' }, { token: 'qq_other' }, { workspaceId: 4 }, { workspaceId: null }])(
		'differs on %o',
		(change) => {
			expect(sameConnection(base, { ...base, ...change })).toBe(false);
		}
	);
});
