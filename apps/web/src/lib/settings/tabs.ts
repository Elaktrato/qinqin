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
	'language',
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
	tokens: null,
	signin: 'account',
	files: 'yourdata',
	yourdata: null,
	privacy: null,
	study: null,
	known: null,
	timeoff: null,
	scheduling: null,
	studymore: null,
	display: null,
	aids: 'display',
	sound: null,
	features: null,
	ai: null,
	appearance: null,
	access: 'appearance',
	language: null,
	notifications: null,
	keyboard: null,
	workspaces: null,
	data: null,
	dictionary: 'data',
	'dictionary-add': 'data',
	admin: null,
	about: null,
	report: null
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
		case 'language':
			return t('settings.screens.language');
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

export type SettingsListSectionId = 'learning' | 'app' | 'content' | 'account' | 'help' | 'server';

export interface SettingsListSection {
	id: SettingsListSectionId;
	screens: SettingsScreen[];
}

/**
 * SETTINGS_LIST: the list's sections below the account row, grouped by what a person wants to do (the designer
 * review of 2026-12-29), not by where a setting is stored; a screen says itself whether it is for this workspace or
 * all of them. Learning: how you study; Your app: how the app looks and talks to you; Workspaces and content: your
 * languages, dictionaries and AI; Account: privacy, your data, developer access (sign-in is the account row on top);
 * Help. Server admin, for admins only, is a section of its own at the end.
 */
export function SETTINGS_LIST(admin: boolean): SettingsListSection[] {
	const sections: SettingsListSection[] = [
		{ id: 'learning', screens: ['study', 'studymore', 'display', 'sound', 'known', 'timeoff', 'scheduling'] },
		{ id: 'app', screens: ['appearance', 'language', 'notifications', 'features', 'keyboard'] },
		{ id: 'content', screens: ['workspaces', 'data', 'ai'] },
		{ id: 'account', screens: ['privacy', 'yourdata', 'tokens'] },
		{ id: 'help', screens: ['report', 'about'] }
	];
	return admin ? [...sections, { id: 'server', screens: ['admin'] }] : sections;
}

/**
 * screenSub: the line under a screen's row (in the list, or on the screen above it) that says what the screen holds
 * ("Daily limits, study day, time off"), so a person finds a setting without opening every screen; undefined where
 * the row's name says it all.
 */
export function screenSub(screen: SettingsScreen): string | undefined {
	switch (screen) {
		case 'study':
			return t('settings.list.sub.study');
		case 'known':
			return t('settings.list.sub.known');
		case 'scheduling':
			return t('settings.list.sub.scheduling');
		case 'timeoff':
			return t('settings.list.sub.timeoff');
		case 'studymore':
			return t('settings.list.sub.studymore');
		case 'aids':
			return t('settings.list.sub.aids');
		case 'display':
			return t('settings.list.sub.display');
		case 'sound':
			return t('settings.list.sub.sound');
		case 'features':
			return t('settings.list.sub.features');
		case 'ai':
			return t('settings.list.sub.ai');
		case 'appearance':
			return t('settings.list.sub.appearance');
		case 'language':
			return t('settings.list.sub.language');
		case 'notifications':
			return t('settings.list.sub.notifications');
		case 'keyboard':
			return t('settings.list.sub.keyboard');
		case 'workspaces':
			return t('settings.list.sub.workspaces');
		case 'data':
			return t('settings.list.sub.data');
		case 'admin':
			return t('settings.list.sub.admin');
		case 'about':
			return t('settings.list.sub.about');
		case 'report':
			return t('settings.list.sub.report');
		case 'privacy':
			return t('settings.list.sub.privacy');
		case 'yourdata':
			return t('settings.list.sub.yourdata');
		case 'tokens':
			return t('settings.list.sub.tokens');
		default:
			return undefined;
	}
}

/** The screens Search settings can find: every screen with an address of its own (a dictionary's page needs its id). */
const SEARCHABLE = SETTINGS_SCREENS.filter((s): s is Exclude<SettingsScreen, 'dictionary'> => s !== 'dictionary');

/** The more words each screen is found by (comma-separated in the catalogue: the words people search for). */
const SEARCH_TERMS: Readonly<Record<Exclude<SettingsScreen, 'dictionary'>, () => string>> = {
	account: () => t('settings.search.terms.account'),
	password: () => t('settings.search.terms.password'),
	twostep: () => t('settings.search.terms.twostep'),
	tokens: () => t('settings.search.terms.tokens'),
	signin: () => t('settings.search.terms.signin'),
	files: () => t('settings.search.terms.files'),
	yourdata: () => t('settings.search.terms.yourdata'),
	privacy: () => t('settings.search.terms.privacy'),
	study: () => t('settings.search.terms.study'),
	known: () => t('settings.search.terms.known'),
	timeoff: () => t('settings.search.terms.timeoff'),
	scheduling: () => t('settings.search.terms.scheduling'),
	studymore: () => t('settings.search.terms.studymore'),
	display: () => t('settings.search.terms.display'),
	aids: () => t('settings.search.terms.aids'),
	sound: () => t('settings.search.terms.sound'),
	features: () => t('settings.search.terms.features'),
	ai: () => t('settings.search.terms.ai'),
	appearance: () => t('settings.search.terms.appearance'),
	access: () => t('settings.search.terms.access'),
	language: () => t('settings.search.terms.language'),
	notifications: () => t('settings.search.terms.notifications'),
	keyboard: () => t('settings.search.terms.keyboard'),
	workspaces: () => t('settings.search.terms.workspaces'),
	data: () => t('settings.search.terms.data'),
	'dictionary-add': () => t('settings.search.terms.dictionaryAdd'),
	admin: () => t('settings.search.terms.admin'),
	about: () => t('settings.search.terms.about'),
	report: () => t('settings.search.terms.report')
};

/** fold: lower case without accents, so "Aussprache" finds "aussprache" and "Ubersetzung" finds "Übersetzung". */
const fold = (text: string): string => text.toLocaleLowerCase().normalize('NFD').replace(/\p{M}/gu, '');

/** Scripts written without spaces between words: a search word may start anywhere in them. */
const UNSPACED = /[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}\p{Script=Hangul}\p{Script=Thai}]/u;

/** matches: whether `word` starts a word of `text` ("vac" finds "vacation", not "privacy"), anywhere in CJK text. */
function matches(text: string, word: string): boolean {
	if (UNSPACED.test(word)) return text.includes(word);
	return text.split(/[^\p{L}\p{N}]+/u).some((token) => token.startsWith(word));
}

/**
 * searchSettings: the screens whose name, list line or search words have a word starting with every word of `query`
 * (matches), names that match first; empty for an empty query. Server admin only for an administrator.
 */
export function searchSettings(query: string, admin: boolean): SettingsScreen[] {
	const words = fold(query).split(/\s+/).filter(Boolean);
	if (words.length === 0) return [];
	const hits: { screen: SettingsScreen; rank: number }[] = [];
	for (const screen of SEARCHABLE) {
		if (!admin && ADMIN_ONLY.includes(screen)) continue;
		const name = fold(screenLabel(screen));
		const text = `${name} ${fold(screenSub(screen) ?? '')} ${fold(SEARCH_TERMS[screen]())}`;
		if (!words.every((w) => matches(text, w))) continue;
		hits.push({ screen, rank: words.every((w) => matches(name, w)) ? 0 : 1 });
	}
	return hits.sort((a, b) => a.rank - b.rank).map((h) => h.screen);
}

/**
 * searchAdmin: the server admin places (the admin home's rows) whose name or line has a word starting with every word
 * of `query`, names that match first, so an admin's "smtp" or "budget" opens the place itself (the designer review:
 * search found no admin section). Empty for an empty query.
 */
export function searchAdmin(query: string): AdminTileId[] {
	const words = fold(query).split(/\s+/).filter(Boolean);
	if (words.length === 0) return [];
	const hits: { id: AdminTileId; rank: number }[] = [];
	for (const id of ADMIN_GROUPS.flatMap((g) => g.tiles)) {
		const name = fold(ADMIN_SECTION_LABELS[id]);
		const text = `${name} ${fold(adminSectionSub(id))}`;
		if (!words.every((w) => matches(text, w))) continue;
		hits.push({ id, rank: words.every((w) => matches(name, w)) ? 0 : 1 });
	}
	return hits.sort((a, b) => a.rank - b.rank).map((h) => h.id);
}

/** screenParentLabel: the name of the screen a screen sits under (a search result's line), or undefined at the top. */
export function screenParentLabel(screen: SettingsScreen): string | undefined {
	const parent = PARENT[screen];
	return parent === null ? undefined : screenLabel(parent);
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
import {
	ADMIN_GROUPS,
	ADMIN_SECTION_LABELS,
	adminSectionSub,
	adminTitleParts,
	parseAdminSection,
	type AdminTileId
} from '#lib/admin/sections.ts';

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
