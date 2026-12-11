<script lang="ts">
	// Settings (#366, the Settings board and its sub-screens): `/settings` is the list; `?tab=<id>` opens a sub-screen
	// with a back link to its parent (tabs.ts). On a wide screen the list stays beside the open sub-screen
	// (master–detail, design §8). A sub-screen is mounted only while it is open, like a page of its own.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { PageHead, Row, Section, StateNote } from '#lib/ui/index.ts';
	import BlockedPeople from '#lib/safety/BlockedPeople.svelte';
	import AccountSettings from '#lib/settings/AccountSettings.svelte';
	import AccountDelete from '#lib/settings/AccountDelete.svelte';
	import AccountEmail from '#lib/settings/AccountEmail.svelte';
	import AccountPassword from '#lib/settings/AccountPassword.svelte';
	import AccountStorage from '#lib/settings/AccountStorage.svelte';
	import AccessTokens from '#lib/settings/AccessTokens.svelte';
	import LinkedAccounts from '#lib/account/LinkedAccounts.svelte';
	import Passkeys from '#lib/account/Passkeys.svelte';
	import TwoFactorManage from '#lib/account/TwoFactorManage.svelte';
	import YourData from '#lib/account/YourData.svelte';
	import AdminSettings from '#lib/settings/AdminSettings.svelte';
	import AiSettings from '#lib/settings/AiSettings.svelte';
	import AiVoiceSettings from '#lib/settings/AiVoiceSettings.svelte';
	import AppearanceSettings from '#lib/settings/AppearanceSettings.svelte';
	import AudioSettings from '#lib/settings/AudioSettings.svelte';
	import SpeakingSettings from '#lib/settings/SpeakingSettings.svelte';
	import ConjugationSettings from '#lib/settings/ConjugationSettings.svelte';
	import DictationSettings from '#lib/settings/DictationSettings.svelte';
	import DictionaryAdd from '#lib/settings/DictionaryAdd.svelte';
	import DictionaryDetail from '#lib/settings/DictionaryDetail.svelte';
	import DictionarySettings from '#lib/settings/DictionarySettings.svelte';
	import FeatureSettings from '#lib/settings/FeatureSettings.svelte';
	import FeedbackSettings from '#lib/settings/FeedbackSettings.svelte';
	import HintSettings from '#lib/settings/HintSettings.svelte';
	import HomeLayoutEditor from '#lib/settings/HomeLayoutEditor.svelte';
	import LeechSettings from '#lib/settings/LeechSettings.svelte';
	import NavLayoutSettings from '#lib/settings/NavLayoutSettings.svelte';
	import NotificationSettings from '#lib/settings/NotificationSettings.svelte';
	import RomanisationSettings from '#lib/settings/RomanisationSettings.svelte';
	import SettingsAbout from '#lib/settings/SettingsAbout.svelte';
	import SettingsList from '#lib/settings/SettingsList.svelte';
	import ShortcutSettings from '#lib/settings/ShortcutSettings.svelte';
	import StudyDaySettings from '#lib/settings/StudyDaySettings.svelte';
	import StudySettings from '#lib/settings/StudySettings.svelte';
	import ToneSettings from '#lib/settings/ToneSettings.svelte';
	import VisualAidsSettings from '#lib/settings/VisualAidsSettings.svelte';
	import WorkspaceManage from '#lib/settings/WorkspaceManage.svelte';
	import KnownSettings from '#lib/placement/KnownSettings.svelte';
	import LevelCheck from '#lib/placement/LevelCheck.svelte';
	import StarterSettings from '#lib/starter/StarterSettings.svelte';
	import { RENAMED_TABS, type SettingsScreen, parseSettingsScreen, screenLabel, screenParentHref, settingsHref, settingsTitleParts } from '#lib/settings/tabs.ts';

	const app = useApp();
	const session = useSession();
	const admin = $derived(app.auth.user?.admin === true);
	const screen = $derived(parseSettingsScreen(page.url.searchParams.get('tab'), admin));
	const dictionaryId = $derived(Number(page.url.searchParams.get('id')) || 0);

	// The rows that open a screen under another one (Study → What you know, Scheduling, Time off and More; Reading
	// aids → Visual aids); Account and Appearance list their own.
	const child = (s: SettingsScreen) => ({ label: screenLabel(s), href: settingsHref(s) });
	const below = { known: child('known'), scheduling: child('scheduling'), timeoff: child('timeoff'), studymore: child('studymore'), aids: child('aids') };

	// A renamed tab's old link (`?tab=home`) lands on the new screen, and the URL follows (the fragment kept).
	// A sign-in provider's answer (#337: the server sends it to `?tab=account#oidc=…` or `#oidc-error=…`) is completed
	// by Ways to sign in, where the linked accounts are now (#366): it goes there with its fragment.
	$effect(() => {
		if (page.url.searchParams.get('tab') === 'account' && page.url.hash.startsWith('#oidc')) {
			void goto(`${settingsHref('signin')}${page.url.hash}`, { replace: true, reset: false });
			return;
		}
		const raw = page.url.searchParams.get('tab');
		if (raw !== null && Object.hasOwn(RENAMED_TABS, raw)) {
			void goto(`${settingsHref(RENAMED_TABS[raw])}${page.url.hash}`, { replace: true, reset: false });
		}
	});
</script>

<svelte:head>
	<title>{pageTitle(...settingsTitleParts(screen, page.url.searchParams.get('section')))}</title>
</svelte:head>

<div class="page-body settings" class:open={screen !== null}>
	<nav class="list" aria-label={t('settings.list.label')}>
		<SettingsList current={screen} heading={screen === null ? 1 : 2} />
	</nav>

	{#if screen !== null}
		<div class="screen">
			<!-- The admin area brings its own head per page (#367). -->
			{#if screen !== 'admin'}<PageHead title={screenLabel(screen)} back={screenParentHref(screen)} />{/if}
			{#key screen}
				<div class="body">
					{#if screen === 'account'}
						<AccountSettings />
					{:else if screen === 'password'}
						<AccountPassword />
					{:else if screen === 'twostep'}
						<TwoFactorManage />
					{:else if screen === 'tokens'}
						<AccessTokens />
					{:else if screen === 'signin'}
						<Passkeys />
						<LinkedAccounts />
						<AccountEmail />
					{:else if screen === 'files'}
						<AccountStorage />
					{:else if screen === 'yourdata'}
						<YourData />
						<AccountDelete />
					{:else if screen === 'privacy'}
						<BlockedPeople />
					{:else if screen === 'study'}
						<StudySettings part="study" />
						<StudyDaySettings />
						<Section>
							<Row {...below.known} />
							<Row {...below.scheduling} />
							<Row {...below.timeoff} />
							<Row {...below.studymore} />
						</Section>
					{:else if screen === 'known'}
						<KnownSettings />
						<LevelCheck />
					{:else if screen === 'timeoff'}
						<StudySettings part="timeoff" />
					{:else if screen === 'scheduling'}
						<LeechSettings />
						<Section title={t('settings.scheduling.fsrsTitle')}>
							<p class="hint">{t('settings.scheduling.fsrsHint')}</p>
							<Row label={t('settings.scheduling.fsrsOpen')} href="/study/scheduling" />
						</Section>
					{:else if screen === 'studymore'}
						<HintSettings />
						<FeedbackSettings />
						<DictationSettings />
						<ConjugationSettings />
						<StarterSettings />
					{:else if screen === 'display'}
						<RomanisationSettings />
						<ToneSettings />
						<Section>
							<Row {...below.aids} />
						</Section>
					{:else if screen === 'aids'}
						<VisualAidsSettings />
					{:else if screen === 'sound'}
						{#if session.workspaces.current}
							{@const active = session.workspaces.current}
							<AudioSettings
								settings={active.settings}
								language={active.language}
								natural={session.naturalVoice}
								player={{ play: (clips, rate) => session.player.play(clips, rate) }}
								onChange={async (patch) => void (await session.workspaces.setSettings(active.id, patch))}
							/>
							<AiVoiceSettings
								settings={active.settings}
								language={active.language}
								onChange={async (patch) => void (await session.workspaces.setSettings(active.id, patch))}
							/>
						{:else}
							<StateNote kind="no-workspace" layout="inline" />
						{/if}
						<!-- Speaking (#136): the microphone and Keep my recordings, settings of this device. -->
						<SpeakingSettings />
					{:else if screen === 'features'}
						<FeatureSettings />
					{:else if screen === 'ai'}
						<AiSettings />
					{:else if screen === 'appearance'}
						<AppearanceSettings part="look" />
					{:else if screen === 'access'}
						<AppearanceSettings part="reading" />
					{:else if screen === 'layout'}
						<HomeLayoutEditor />
						<NavLayoutSettings />
					{:else if screen === 'notifications'}
						<NotificationSettings />
					{:else if screen === 'keyboard'}
						<ShortcutSettings />
					{:else if screen === 'workspaces'}
						<WorkspaceManage />
					{:else if screen === 'data'}
						<DictionarySettings />
					{:else if screen === 'dictionary'}
						<DictionaryDetail id={dictionaryId} />
					{:else if screen === 'dictionary-add'}
						<DictionaryAdd />
					{:else if screen === 'admin'}
						<AdminSettings />
					{:else if screen === 'about'}
						<SettingsAbout />
					{/if}
				</div>
			{/key}
		</div>
	{/if}
</div>

<style>
	/* minmax(0, 1fr): a long word or a wide control inside never widens the page past the phone. */
	.settings {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-6);
		align-items: start;
	}

	/* A phone shows the list or the open screen; a wide screen shows both (master–detail). */
	.settings.open .list {
		display: none;
	}

	.body {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-6);
		min-width: 0;
	}

	.screen {
		min-width: 0;
	}

	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	@media (min-width: 64rem) {
		.settings.open {
			max-width: 72rem;
			grid-template-columns: minmax(16rem, 20rem) minmax(0, 1fr);
		}

		.settings.open .list {
			display: block;
			position: sticky;
			top: calc(var(--space-4) + var(--safe-top));
		}
	}
</style>
