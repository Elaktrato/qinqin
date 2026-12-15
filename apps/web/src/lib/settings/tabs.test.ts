import { describe, expect, it } from 'vitest';
import {
	ADMIN_SECTIONS,
	adminSectionHref,
	movedTabHref,
	parseAdminSection,
	SETTINGS_LIST,
	SETTINGS_SCREENS,
	parseSettingsScreen,
	screenLabel,
	screenParentHref,
	settingsHref,
	settingsTitleParts
} from './tabs';

// Settings is a list of rows, each opening a sub-screen at `/settings?tab=<id>` (#366, the Settings board).
describe('the Settings list', () => {
	it('has the board’s three sections in order; Server admin only for an admin', () => {
		expect(SETTINGS_LIST(false).map((s) => [s.id, s.screens])).toEqual([
			['workspace', ['study', 'display', 'sound', 'features', 'ai']],
			['app', ['appearance', 'notifications', 'keyboard', 'workspaces']],
			['data', ['data', 'about']]
		]);
		expect(SETTINGS_LIST(true)[2].screens).toEqual(['data', 'admin', 'about']);
	});

	it('labels the rows as the board does', () => {
		expect(
			SETTINGS_LIST(true)
				.flatMap((s) => s.screens)
				.map(screenLabel)
		).toEqual([
			'Study',
			'Reading aids',
			'Sound and speaking',
			'Features',
			'AI',
			'Appearance and layout',
			'Notifications',
			'Keyboard and lookup',
			'Workspaces',
			'Dictionaries and packs',
			'Server admin',
			'About and licences'
		]);
	});
});

describe('parseSettingsScreen', () => {
	it('no tab, an unknown one or one the viewer may not see is the list (null)', () => {
		expect(parseSettingsScreen(null)).toBeNull();
		expect(parseSettingsScreen('')).toBeNull();
		expect(parseSettingsScreen('nope')).toBeNull();
		expect(parseSettingsScreen('constructor')).toBeNull();
		expect(parseSettingsScreen('admin', false)).toBeNull();
		expect(parseSettingsScreen('admin', true)).toBe('admin');
	});

	it('every screen opens from its id; the old tab ids keep their links', () => {
		for (const screen of SETTINGS_SCREENS) expect(parseSettingsScreen(screen, true)).toBe(screen);
		for (const old of [
			'workspaces',
			'appearance',
			'study',
			'keyboard',
			'features',
			'notifications',
			'ai',
			'account',
			'privacy',
			'data'
		])
			expect(parseSettingsScreen(old)).toBe(old);
	});

	it('Home and navigation is no Settings screen any more (#493)', () => {
		expect(parseSettingsScreen('layout')).toBeNull();
		expect(parseSettingsScreen('home')).toBeNull();
		expect(SETTINGS_SCREENS).not.toContain('layout');
	});
});

describe('movedTabHref (#493)', () => {
	it('Home and navigation’s old addresses open Home in edit mode; #bottom-bar at the bottom bar', () => {
		expect(movedTabHref('layout')).toBe('/?edit');
		expect(movedTabHref('home')).toBe('/?edit');
		expect(movedTabHref('layout', '#bottom-bar')).toBe('/?edit=bar');
		expect(movedTabHref('home', '#bottom-bar')).toBe('/?edit=bar');
	});

	it('every other tab stays in Settings', () => {
		expect(movedTabHref(null)).toBeNull();
		expect(movedTabHref('appearance')).toBeNull();
		expect(movedTabHref('nope', '#bottom-bar')).toBeNull();
	});
});

describe('hrefs and the way back', () => {
	it('a screen’s address; the list is /settings', () => {
		expect(settingsHref('ai')).toBe('/settings?tab=ai');
		expect(settingsHref(null)).toBe('/settings');
		expect(settingsHref('dictionary', { id: '7' })).toBe('/settings?tab=dictionary&id=7');
	});

	it('back goes to the parent screen, else the list', () => {
		expect(screenParentHref('ai')).toBe('/settings');
		expect(screenParentHref('privacy')).toBe('/settings?tab=account');
		expect(screenParentHref('aids')).toBe('/settings?tab=display');
		expect(screenParentHref('studymore')).toBe('/settings?tab=study');
		expect(screenParentHref('dictionary')).toBe('/settings?tab=data');
		expect(screenParentHref('dictionary-add')).toBe('/settings?tab=data');
	});

	it('the account’s, appearance’s and study’s own screens go back to them (#366 part 2)', () => {
		for (const s of ['password', 'twostep', 'tokens', 'signin', 'files', 'yourdata'] as const)
			expect(screenParentHref(s)).toBe('/settings?tab=account');
		expect(screenParentHref('access')).toBe('/settings?tab=appearance');
		for (const s of ['known', 'timeoff', 'scheduling'] as const)
			expect(screenParentHref(s)).toBe('/settings?tab=study');
		expect(
			[
				'password',
				'twostep',
				'tokens',
				'signin',
				'files',
				'yourdata',
				'access',
				'known',
				'timeoff',
				'scheduling'
			].map((s) => screenLabel(s as never))
		).toEqual([
			'Password',
			'Two-step sign-in',
			'Access tokens',
			'Ways to sign in',
			'Your files',
			'Your data',
			'Easier reading',
			'What you already know',
			'Time off',
			'Scheduling and leeches'
		]);
	});
});

describe('the Admin sections', () => {
	it('re-exports the admin sections, the home first (#367, lib/admin/sections.test.ts has the rest)', () => {
		expect(ADMIN_SECTIONS[0]).toBe('home');
		expect(parseAdminSection(null)).toBe('home');
		expect(parseAdminSection('health')).toBe('health');
		expect(adminSectionHref('security')).toBe('/settings?tab=admin&section=security');
	});
});

describe('settingsTitleParts', () => {
	it('the list is Settings; a screen names itself, then Settings', () => {
		expect(settingsTitleParts(null, null)).toEqual(['Settings']);
		expect(settingsTitleParts('workspaces', null)).toEqual(['Workspaces', 'Settings']);
		expect(settingsTitleParts('ai', 'users')).toEqual(['AI', 'Settings']);
	});

	it('puts the admin section first (#367)', () => {
		expect(settingsTitleParts('admin', 'users')).toEqual(['Accounts', 'Server admin', 'Settings']);
		expect(settingsTitleParts('admin', 'backup')).toEqual(['Backups', 'Server admin', 'Settings']);
	});

	it('reads a missing or unknown admin section as the admin home', () => {
		expect(settingsTitleParts('admin', null)).toEqual(['Server admin', 'Settings']);
		expect(settingsTitleParts('admin', 'nope')).toEqual(['Server admin', 'Settings']);
	});
});
