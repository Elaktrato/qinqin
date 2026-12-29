// Settings loads the open screen (`?tab=`) with the route: each screen is its own chunk, so opening Settings does not
// load every screen, the admin console included, and the navigation waits for the chunk. The screen is in the page
// when SvelteKit restores the scroll position or moves to and focuses a `#fragment` (`?tab=workspaces#new-workspace`).
// The load reads only `tab`, so `?section=`, `?id=` and the fragment do not run it again. A chunk that cannot be
// fetched fails the load: SvelteKit reloads the page when a new version was deployed, else shows the error page with
// Reload (+error.svelte).
import { parseSettingsScreen, type SettingsScreen } from '#lib/settings/tabs.ts';
import type { PageLoad } from './$types';

// A screen of several parts loads them at once. Admin-only screens are listed too, so `?tab=admin` loads that chunk
// for any viewer: the page, which knows the viewer, decides whether to show one (parseSettingsScreen with `admin`).
const screens = {
	account: () => import('#lib/settings/AccountSettings.svelte'),
	password: () => import('#lib/settings/AccountPassword.svelte'),
	twostep: () => import('#lib/account/TwoFactorManage.svelte'),
	tokens: () => import('#lib/settings/AccessTokens.svelte'),
	signin: () =>
		Promise.all([
			import('#lib/account/Passkeys.svelte'),
			import('#lib/account/LinkedAccounts.svelte'),
			import('#lib/settings/AccountEmail.svelte')
		]),
	files: () => import('#lib/settings/AccountStorage.svelte'),
	yourdata: () => Promise.all([import('#lib/account/YourData.svelte'), import('#lib/settings/AccountDelete.svelte')]),
	privacy: () => import('#lib/safety/BlockedPeople.svelte'),
	study: () =>
		Promise.all([import('#lib/settings/StudySettings.svelte'), import('#lib/settings/StudyDaySettings.svelte')]),
	known: () =>
		Promise.all([import('#lib/placement/KnownSettings.svelte'), import('#lib/placement/LevelCheck.svelte')]),
	timeoff: () => import('#lib/settings/StudySettings.svelte'),
	scheduling: () => import('#lib/settings/LeechSettings.svelte'),
	studymore: () =>
		Promise.all([
			import('#lib/settings/HintSettings.svelte'),
			import('#lib/settings/FeedbackSettings.svelte'),
			import('#lib/settings/DictationSettings.svelte'),
			import('#lib/settings/WritingSettings.svelte'),
			import('#lib/settings/ConjugationSettings.svelte'),
			import('#lib/starter/StarterSettings.svelte')
		]),
	display: () =>
		Promise.all([
			import('#lib/settings/ScriptSettings.svelte'),
			import('#lib/settings/RomanisationSettings.svelte'),
			import('#lib/settings/IpaCardsSettings.svelte'),
			import('#lib/settings/ToneSettings.svelte')
		]),
	aids: () => import('#lib/settings/VisualAidsSettings.svelte'),
	sound: () =>
		Promise.all([
			import('#lib/settings/AudioSettings.svelte'),
			import('#lib/settings/AiVoiceSettings.svelte'),
			import('#lib/settings/SpeakingSettings.svelte')
		]),
	features: () => import('#lib/settings/FeatureSettings.svelte'),
	ai: () => import('#lib/settings/AiSettings.svelte'),
	language: () =>
		Promise.all([
			import('#lib/settings/InterfaceLanguage.svelte'),
			import('#lib/settings/WorkspaceLanguageSettings.svelte')
		]),
	appearance: () => import('#lib/settings/AppearanceSettings.svelte'),
	access: () => import('#lib/settings/AppearanceSettings.svelte'),
	notifications: () => import('#lib/settings/NotificationSettings.svelte'),
	keyboard: () => import('#lib/settings/ShortcutSettings.svelte'),
	workspaces: () => import('#lib/settings/WorkspaceManage.svelte'),
	data: () => import('#lib/settings/DictionarySettings.svelte'),
	dictionary: () => import('#lib/settings/DictionaryDetail.svelte'),
	'dictionary-add': () => import('#lib/settings/DictionaryAdd.svelte'),
	admin: () => import('#lib/settings/AdminSettings.svelte'),
	about: () => import('#lib/settings/SettingsAbout.svelte'),
	report: () => import('#lib/problems/ReportProblem.svelte')
} satisfies Record<SettingsScreen, () => Promise<unknown>>;

type Screens = typeof screens;

/** LoadedScreen: the open screen and what its loader brought (a module, or the modules of its parts in order). */
export type LoadedScreen = {
	[K in keyof Screens]: { screen: K; parts: Awaited<ReturnType<Screens[K]>> };
}[keyof Screens];

export const load: PageLoad = async ({ url }) => {
	const screen = parseSettingsScreen(url.searchParams.get('tab'), true);
	if (screen === null) return { loaded: null };
	const loaded = { screen, parts: await screens[screen]() } as LoadedScreen;
	return { loaded };
};
