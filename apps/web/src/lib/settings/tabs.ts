// The Settings screens and their `?tab=` deep links (#366, the Settings board): `/settings` is the list, every row
// opens a sub-screen at `/settings?tab=<id>` with a back link to its parent. The ids of the old tabs (v0.10) are kept,
// so every link to them still lands; Home and navigation (`?tab=layout`, before it `?tab=home`, #188) moved onto Home
// itself (#493): those addresses open Home in edit mode (movedTabHref).

import { t } from '#lib/i18n/index.ts';
import { homeEditHref } from '#lib/widgets/edit/editRequest.svelte.ts';

export const SETTINGS_SCREENS = [
	'account',
	'password',
	'twostep',
	'tokens',
	'signin',
	'files',
	'yourdata',
	'privacy',
	'study',
	'known',
	'timeoff',
	'scheduling',
	'studymore',
	'display',
	'aids',
	'sound',
	'features',
	'ai',
	'appearance',
	'access',
	'notifications',
	'keyboard',
	'workspaces',
	'data',
	'dictionary',
	'dictionary-add',
	'admin',
	'about',
	'report'
] as const;
export type SettingsScreen = (typeof SETTINGS_SCREENS)[number];

/** Each screen's parent: its back link goes there (null: the list). */
const PARENT: Readonly<Record<SettingsScreen, SettingsScreen | null>> = {
	account: null,
	password: 'account',
	twostep: 'account',
	tokens: 'account',
	signin: 'account',
	files: 'account',
	yourdata: 'account',
	privacy: 'account',
	study: null,
	known: 'study',
	timeoff: 'study',
	scheduling: 'study',
	studymore: 'study',
	display: null,
	aids: 'display',
	sound: null,
	features: null,
	ai: null,
	appearance: null,
	access: 'appearance',
	notifications: null,
	keyboard: null,
	workspaces: null,
	data: null,
	dictionary: 'data',
	'dictionary-add': 'data',
	admin: null,
	about: null,
	report: 'about'
};

const ADMIN_ONLY: readonly SettingsScreen[] = ['admin'];

/** The Account screen's own screens: the list marks the account row while one of them is open. */
export const ACCOUNT_SCREENS: readonly SettingsScreen[] = SETTINGS_SCREENS.filter((s) => PARENT[s] === 'account');

/** screenLabel: the screen's name — its row in the list and its head. */
export function screenLabel(screen: SettingsScreen): string {
	switch (screen) {
		case 'account':
			return t('settings.screens.account');
		case 'password':
			return t('settings.screens.password');
		case 'twostep':
			return t('settings.screens.twostep');
		case 'tokens':
			return t('settings.screens.tokens');
		case 'signin':
			return t('settings.screens.signin');
		case 'files':
			return t('settings.screens.files');
		case 'yourdata':
			return t('settings.screens.yourdata');
		case 'privacy':
			return t('settings.screens.privacy');
		case 'known':
			return t('settings.screens.known');
		case 'timeoff':
			return t('settings.screens.timeoff');
		case 'scheduling':
			return t('settings.screens.scheduling');
		case 'study':
			return t('settings.screens.study');
		case 'studymore':
			return t('settings.screens.studymore');
		case 'display':
			return t('settings.screens.display');
		case 'aids':
			return t('settings.screens.aids');
		case 'sound':
			return t('settings.screens.sound');
		case 'features':
			return t('settings.screens.features');
		case 'ai':
			return t('settings.screens.ai');
		case 'appearance':
			return t('settings.screens.appearance');
		case 'access':
			return t('settings.screens.access');
		case 'notifications':
			return t('settings.screens.notifications');
		case 'keyboard':
			return t('settings.screens.keyboard');
		case 'workspaces':
			return t('settings.screens.workspaces');
		case 'data':
			return t('settings.screens.data');
		case 'dictionary':
			return t('settings.screens.dictionary');
		case 'dictionary-add':
			return t('settings.screens.dictionaryAdd');
		case 'admin':
			return t('settings.screens.admin');
		case 'about':
			return t('settings.screens.about');
		case 'report':
			return t('settings.screens.report');
	}
}

export interface SettingsListSection {
	id: 'workspace' | 'app' | 'data';
	screens: SettingsScreen[];
}

/** SETTINGS_LIST: the list's sections below the account row (the Settings board); Server admin for admins only. */
export function SETTINGS_LIST(admin: boolean): SettingsListSection[] {
	return [
		{ id: 'workspace', screens: ['study', 'display', 'sound', 'features', 'ai'] },
		{ id: 'app', screens: ['appearance', 'notifications', 'keyboard', 'workspaces'] },
		{ id: 'data', screens: admin ? ['data', 'admin', 'about'] : ['data', 'about'] }
	];
}

/**
 * movedTabHref: where an old `?tab=` that is no longer a Settings screen goes, or null. Home and navigation
 * (`?tab=layout`, and `?tab=home` before #188) is Home's edit mode now (#493); its `#bottom-bar` opens the bottom bar.
 */
export function movedTabHref(tab: string | null, hash = ''): string | null {
	if (tab !== 'layout' && tab !== 'home') return null;
	return homeEditHref(hash === '#bottom-bar' ? 'bar' : 'widgets');
}

/** parseSettingsScreen reads `?tab=`: the screen, or null for the list (none, unknown, or not the viewer's). */
export function parseSettingsScreen(value: string | null, admin = false): SettingsScreen | null {
	if (value === null || !(SETTINGS_SCREENS as readonly string[]).includes(value)) return null;
	const screen = value as SettingsScreen;
	return admin || !ADMIN_ONLY.includes(screen) ? screen : null;
}

/** settingsHref: a screen's address (null: the list), with extra query members (`{id: '7'}`). */
export function settingsHref(screen: SettingsScreen | null, extra: Record<string, string> = {}): string {
	if (screen === null) return '/settings';
	const q = new URLSearchParams({ tab: screen, ...extra });
	return `/settings?${q.toString()}`;
}

/** screenParentHref: where a screen's back link goes. */
export function screenParentHref(screen: SettingsScreen): string {
	return settingsHref(PARENT[screen]);
}

// The admin area's sections and addresses live with the admin screens (#367).
export {
	ADMIN_SECTIONS,
	ADMIN_SECTION_LABELS,
	adminSectionHref,
	parseAdminSection,
	type AdminSection
} from '#lib/admin/sections.ts';
import { adminTitleParts, parseAdminSection } from '#lib/admin/sections.ts';

/**
 * settingsTitleParts is the document title of a Settings view, most specific first: "Users · Server admin ·
 * Settings", "AI · Settings", "Settings" for the list (pageTitle adds the app name). `section` is `?section=`.
 */
export function settingsTitleParts(screen: SettingsScreen | null, section: string | null): string[] {
	if (screen === null) return [t('settings.title')];
	// The admin area brings its own section names (#367): "Accounts · Server admin", or "Server admin" at its home.
	if (screen === 'admin') return [...adminTitleParts(parseAdminSection(section)), t('settings.title')];
	return [screenLabel(screen), t('settings.title')];
}
