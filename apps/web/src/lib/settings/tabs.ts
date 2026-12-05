// The Settings screens and their `?tab=` deep links (#366, the Settings board): `/settings` is the list, every row
// opens a sub-screen at `/settings?tab=<id>` with a back link to its parent. The ids of the old tabs (v0.10) are kept,
// so every link to them still lands; `?tab=home` is Layout (#188).

import { t } from '#lib/i18n/index.ts';

export const SETTINGS_SCREENS = [
	'account',
	'privacy',
	'study',
	'studymore',
	'display',
	'aids',
	'sound',
	'features',
	'ai',
	'appearance',
	'layout',
	'notifications',
	'keyboard',
	'workspaces',
	'data',
	'dictionary',
	'dictionary-add',
	'admin',
	'about'
] as const;
export type SettingsScreen = (typeof SETTINGS_SCREENS)[number];

/** Each screen's parent: its back link goes there (null: the list). */
const PARENT: Readonly<Record<SettingsScreen, SettingsScreen | null>> = {
	account: null,
	privacy: 'account',
	study: null,
	studymore: 'study',
	display: null,
	aids: 'display',
	sound: null,
	features: null,
	ai: null,
	appearance: null,
	layout: 'appearance',
	notifications: null,
	keyboard: null,
	workspaces: null,
	data: null,
	dictionary: 'data',
	'dictionary-add': 'data',
	admin: null,
	about: null
};

const ADMIN_ONLY: readonly SettingsScreen[] = ['admin'];

/** screenLabel: the screen's name — its row in the list and its head. */
export function screenLabel(screen: SettingsScreen): string {
	switch (screen) {
		case 'account':
			return t('settings.screens.account');
		case 'privacy':
			return t('settings.screens.privacy');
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
		case 'layout':
			return t('settings.screens.layout');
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

/** Old `?tab=` values and the screen they are now (#188: Home became Layout). */
export const RENAMED_TABS: Readonly<Record<string, SettingsScreen>> = { home: 'layout' };

/** parseSettingsScreen reads `?tab=`: the screen, or null for the list (none, unknown, or not the viewer's). */
export function parseSettingsScreen(value: string | null, admin = false): SettingsScreen | null {
	if (value !== null && Object.hasOwn(RENAMED_TABS, value)) value = RENAMED_TABS[value];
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

/** The sections of the Admin tab (`?tab=admin&section=`). Email arrives with the mail settings. */
export const ADMIN_SECTIONS = ['dashboard', 'users', 'overview', 'groups', 'announcements', 'reports', 'corrections', 'invites', 'signups', 'email', 'security', 'signin', 'inactivity', 'backup', 'storage', 'health', 'updates', 'maintenance'] as const;
export type AdminSection = (typeof ADMIN_SECTIONS)[number];

export const ADMIN_SECTION_LABELS: Readonly<Record<AdminSection, string>> = {
	get users() {
		return t('settings.admin.users');
	},
	get dashboard() {
		return t('settings.admin.dashboard');
	},
	get overview() {
		return t('settings.admin.overview');
	},
	get groups() {
		return t('settings.admin.groups');
	},
	get announcements() {
		return t('settings.admin.announcements');
	},
	get reports() {
		return t('settings.admin.reports');
	},
	get invites() {
		return t('settings.admin.invites');
	},
	get corrections() {
		return t('settings.admin.corrections');
	},
	get signups() {
		return t('settings.admin.signups');
	},
	get email() {
		return t('settings.admin.email');
	},
	get security() {
		return t('settings.admin.security');
	},
	get inactivity() {
		return t('settings.admin.inactivity');
	},
	get signin() {
		return t('settings.admin.signin');
	},
	get backup() {
		return t('settings.admin.backup');
	},
	get storage() {
		return t('settings.admin.storage');
	},
	get health() {
		return t('settings.admin.health');
	},
	get updates() {
		return t('settings.admin.updates');
	},
	get maintenance() {
		return t('settings.admin.maintenance');
	}
};

/** The Sign-ups tab label with the number of waiting sign-ups (#321): the in-app notice for administrators. */
export function signupsLabel(waiting: number): string {
	return waiting > 0 ? t('settings.admin.signupsWaiting', { waiting }) : ADMIN_SECTION_LABELS.signups;
}

/** parseAdminSection reads `?section=`; anything unknown is Users. */
export function parseAdminSection(value: string | null): AdminSection {
	return (ADMIN_SECTIONS as readonly string[]).includes(value ?? '') ? (value as AdminSection) : 'users';
}

/**
 * settingsTitleParts is the document title of a Settings view, most specific first: "Users · Server admin ·
 * Settings", "AI · Settings", "Settings" for the list (pageTitle adds the app name). `section` is `?section=`.
 */
export function settingsTitleParts(screen: SettingsScreen | null, section: string | null): string[] {
	if (screen === null) return [t('settings.title')];
	if (screen === 'admin') return [ADMIN_SECTION_LABELS[parseAdminSection(section)], screenLabel('admin'), t('settings.title')];
	return [screenLabel(screen), t('settings.title')];
}

/** adminSectionHref is the URL of an Admin section. */
export function adminSectionHref(section: AdminSection): string {
	return `/settings?tab=admin&section=${section}`;
}
