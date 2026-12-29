import { describe, expect, it } from 'vitest';
import {
	screenSub,
	searchAdmin,
	searchSettings,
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
	it('is grouped by what a person wants to do (the designer review); Server only for an admin', () => {
		expect(SETTINGS_LIST(false).map((s) => [s.id, s.screens])).toEqual([
			['learning', ['study', 'studymore', 'display', 'sound', 'known', 'timeoff', 'scheduling']],
			['app', ['appearance', 'language', 'notifications', 'features', 'keyboard']],
			['content', ['workspaces', 'data', 'ai']],
			['account', ['privacy', 'yourdata', 'tokens']],
			['help', ['report', 'about']]
		]);
		expect(SETTINGS_LIST(true).at(-1)).toEqual({ id: 'server', screens: ['admin'] });
	});

	it('labels the rows as the board does', () => {
		expect(
			SETTINGS_LIST(true)
				.flatMap((s) => s.screens)
				.map(screenLabel)
		).toEqual([
			'Daily study',
			'Cards and hints',
			'Reading aids',
			'Sound and speaking',
			'What you already know',
			'Time off',
			'Scheduling',
			'Look and feel',
			'Language',
			'Notifications',
			'Parts of the app',
			'Keyboard shortcuts',
			'Workspaces',
			'Dictionaries',
			'AI',
			'Privacy and blocked people',
			'Your data',
			'Developer access',
			'Report a problem',
			'About',
			'Server admin'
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
		expect(screenParentHref('privacy')).toBe('/settings');
		expect(screenParentHref('aids')).toBe('/settings?tab=display');
		expect(screenParentHref('studymore')).toBe('/settings');
		expect(screenParentHref('files')).toBe('/settings?tab=yourdata');
		expect(screenParentHref('dictionary')).toBe('/settings?tab=data');
		expect(screenParentHref('dictionary-add')).toBe('/settings?tab=data');
	});

	it('the account’s, appearance’s and study’s own screens go back to them (#366 part 2)', () => {
		for (const s of ['password', 'twostep', 'signin'] as const)
			expect(screenParentHref(s)).toBe('/settings?tab=account');
		expect(screenParentHref('access')).toBe('/settings?tab=appearance');
		// The designer review: these are rows of the list itself now.
		for (const s of [
			'known',
			'timeoff',
			'scheduling',
			'studymore',
			'tokens',
			'yourdata',
			'privacy',
			'report'
		] as const)
			expect(screenParentHref(s)).toBe('/settings');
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
			'Developer access',
			'Ways to sign in',
			'Storage used',
			'Your data',
			'Easier reading',
			'What you already know',
			'Time off',
			'Scheduling'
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

describe('the list lines and Search settings (the settings clean-up)', () => {
	it('gives every row of the list a line saying what its screen holds', () => {
		for (const section of SETTINGS_LIST(true))
			for (const screen of section.screens) expect(screenSub(screen), screen).toBeTruthy();
	});

	it('finds a screen by its name, its line or a search word, names first, any letter case or accent', () => {
		expect(searchSettings('', false)).toEqual([]);
		expect(searchSettings('   ', false)).toEqual([]);
		expect(searchSettings('time off', false)[0]).toBe('timeoff');
		expect(searchSettings('PINYIN', false)).toContain('display');
		expect(searchSettings('vacation', false)).toEqual(['timeoff']);
		expect(searchSettings('vac', false)).toEqual(['timeoff']);
		expect(searchSettings('interface language', false)).toContain('language');
		expect(searchSettings('dark mode', false)).toContain('appearance');
		expect(searchSettings('zzzz-nothing', false)).toEqual([]);
		// The designer review's misses: download, furigana, community.
		expect(searchSettings('download', false)).toContain('yourdata');
		expect(searchSettings('furigana', false)).toContain('display');
		expect(searchSettings('community', false)).toContain('features');
	});

	it('finds the places of Server admin by their name or line', () => {
		expect(searchAdmin('smtp')).toEqual(['email']);
		expect(searchAdmin('budget')).toEqual(['ai']);
		expect(searchAdmin('invite')[0]).toBe('signups');
		expect(searchAdmin('')).toEqual([]);
	});

	it('needs every word; Server admin only for an administrator; never a dictionary page (it needs an id)', () => {
		expect(searchSettings('backup restore', false)).toContain('yourdata');
		expect(searchSettings('backup nowhere', false)).toEqual([]);
		expect(searchSettings('invites', false)).not.toContain('admin');
		expect(searchSettings('invites', true)).toContain('admin');
		const all = SETTINGS_SCREENS.flatMap((s) => searchSettings(s, true));
		expect(all).not.toContain('dictionary');
	});
});
