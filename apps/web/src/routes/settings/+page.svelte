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
	import SettingsList from '#lib/settings/SettingsList.svelte';
	import Lazy from '#lib/ui/Lazy.svelte';
	import {
		movedTabHref,
		type SettingsScreen,
		parseSettingsScreen,
		screenLabel,
		screenParentHref,
		settingsHref,
		settingsTitleParts
	} from '#lib/settings/tabs.ts';

	const app = useApp();
	const session = useSession();
	const admin = $derived(app.auth.user?.admin === true);
	const screen = $derived(parseSettingsScreen(page.url.searchParams.get('tab'), admin));
	const dictionaryId = $derived(Number(page.url.searchParams.get('id')) || 0);

	// Each sub-screen is its own chunk, loaded when it opens (Lazy shows the loading lines meanwhile): opening
	// Settings does not load every screen, the admin console included. A screen of several parts loads them at once.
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
		yourdata: () =>
			Promise.all([import('#lib/account/YourData.svelte'), import('#lib/settings/AccountDelete.svelte')]),
		privacy: () => import('#lib/safety/BlockedPeople.svelte'),
		study: () =>
			Promise.all([
				import('#lib/settings/StudySettings.svelte'),
				import('#lib/settings/StudyDaySettings.svelte')
			]),
		known: () =>
			Promise.all([import('#lib/placement/KnownSettings.svelte'), import('#lib/placement/LevelCheck.svelte')]),
		timeoff: () => import('#lib/settings/StudySettings.svelte'),
		scheduling: () => import('#lib/settings/LeechSettings.svelte'),
		studymore: () =>
			Promise.all([
				import('#lib/settings/HintSettings.svelte'),
				import('#lib/settings/FeedbackSettings.svelte'),
				import('#lib/settings/DictationSettings.svelte'),
				import('#lib/settings/ConjugationSettings.svelte'),
				import('#lib/starter/StarterSettings.svelte')
			]),
		display: () =>
			Promise.all([
				import('#lib/settings/ScriptSettings.svelte'),
				import('#lib/settings/RomanisationSettings.svelte'),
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
		appearance: () => import('#lib/settings/AppearanceSettings.svelte'),
		notifications: () => import('#lib/settings/NotificationSettings.svelte'),
		keyboard: () => import('#lib/settings/ShortcutSettings.svelte'),
		workspaces: () => import('#lib/settings/WorkspaceManage.svelte'),
		data: () => import('#lib/settings/DictionarySettings.svelte'),
		dictionary: () => import('#lib/settings/DictionaryDetail.svelte'),
		'dictionary-add': () => import('#lib/settings/DictionaryAdd.svelte'),
		admin: () => import('#lib/settings/AdminSettings.svelte'),
		about: () => import('#lib/settings/SettingsAbout.svelte')
	} satisfies Partial<Record<SettingsScreen, () => Promise<unknown>>>;

	// The rows that open a screen under another one (Study → What you know, Scheduling, Time off and More; Reading
	// aids → Visual aids); Account and Appearance list their own.
	const child = (s: SettingsScreen) => ({ label: screenLabel(s), href: settingsHref(s) });
	const below = {
		known: child('known'),
		scheduling: child('scheduling'),
		timeoff: child('timeoff'),
		studymore: child('studymore'),
		aids: child('aids')
	};

	// Home and navigation's old links (`?tab=layout`, `?tab=home`) open Home in edit mode (#493), `#bottom-bar` at the
	// bottom bar; the old address is replaced.
	// A sign-in provider's answer (#337: the server sends it to `?tab=account#oidc=…` or `#oidc-error=…`) is completed
	// by Ways to sign in, where the linked accounts are now (#366): it goes there with its fragment.
	$effect(() => {
		if (page.url.searchParams.get('tab') === 'account' && page.url.hash.startsWith('#oidc')) {
			void goto(`${settingsHref('signin')}${page.url.hash}`, { replace: true, reset: false });
			return;
		}
		const moved = movedTabHref(page.url.searchParams.get('tab'), page.url.hash);
		if (moved !== null) void goto(moved, { replace: true });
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
						<Lazy load={screens.account}>
							{#snippet children({ default: AccountSettings })}<AccountSettings />{/snippet}
						</Lazy>
					{:else if screen === 'password'}
						<Lazy load={screens.password}>
							{#snippet children({ default: AccountPassword })}<AccountPassword />{/snippet}
						</Lazy>
					{:else if screen === 'twostep'}
						<Lazy load={screens.twostep}>
							{#snippet children({ default: TwoFactorManage })}<TwoFactorManage />{/snippet}
						</Lazy>
					{:else if screen === 'tokens'}
						<Lazy load={screens.tokens}>
							{#snippet children({ default: AccessTokens })}<AccessTokens />{/snippet}
						</Lazy>
					{:else if screen === 'signin'}
						<Lazy load={screens.signin}>
							{#snippet children([
								{ default: Passkeys },
								{ default: LinkedAccounts },
								{ default: AccountEmail }
							])}
								<Passkeys />
								<LinkedAccounts />
								<AccountEmail />
							{/snippet}
						</Lazy>
					{:else if screen === 'files'}
						<Lazy load={screens.files}>
							{#snippet children({ default: AccountStorage })}<AccountStorage />{/snippet}
						</Lazy>
					{:else if screen === 'yourdata'}
						<Lazy load={screens.yourdata}>
							{#snippet children([{ default: YourData }, { default: AccountDelete }])}
								<YourData />
								<AccountDelete />
							{/snippet}
						</Lazy>
					{:else if screen === 'privacy'}
						<Lazy load={screens.privacy}>
							{#snippet children({ default: BlockedPeople })}<BlockedPeople />{/snippet}
						</Lazy>
					{:else if screen === 'study'}
						<Lazy load={screens.study}>
							{#snippet children([{ default: StudySettings }, { default: StudyDaySettings }])}
								<StudySettings part="study" />
								<StudyDaySettings />
								<Section>
									<Row {...below.known} />
									<Row {...below.scheduling} />
									<Row {...below.timeoff} />
									<Row {...below.studymore} />
								</Section>
							{/snippet}
						</Lazy>
					{:else if screen === 'known'}
						<Lazy load={screens.known}>
							{#snippet children([{ default: KnownSettings }, { default: LevelCheck }])}
								<KnownSettings />
								<LevelCheck />
							{/snippet}
						</Lazy>
					{:else if screen === 'timeoff'}
						<Lazy load={screens.timeoff}>
							{#snippet children({ default: StudySettings })}<StudySettings part="timeoff" />{/snippet}
						</Lazy>
					{:else if screen === 'scheduling'}
						<Lazy load={screens.scheduling}>
							{#snippet children({ default: LeechSettings })}<LeechSettings />{/snippet}
						</Lazy>
						<Section title={t('settings.scheduling.fsrsTitle')}>
							<p class="hint">{t('settings.scheduling.fsrsHint')}</p>
							<Row label={t('settings.scheduling.fsrsOpen')} href="/study/scheduling" />
						</Section>
					{:else if screen === 'studymore'}
						<Lazy load={screens.studymore}>
							{#snippet children([
								{ default: HintSettings },
								{ default: FeedbackSettings },
								{ default: DictationSettings },
								{ default: ConjugationSettings },
								{ default: StarterSettings }
							])}
								<HintSettings />
								<FeedbackSettings />
								<DictationSettings />
								<ConjugationSettings />
								<StarterSettings />
							{/snippet}
						</Lazy>
					{:else if screen === 'display'}
						<Lazy load={screens.display}>
							{#snippet children([
								{ default: ScriptSettings },
								{ default: RomanisationSettings },
								{ default: ToneSettings }
							])}
								<ScriptSettings />
								<RomanisationSettings />
								<ToneSettings />
								<Section>
									<Row {...below.aids} />
								</Section>
							{/snippet}
						</Lazy>
					{:else if screen === 'aids'}
						<Lazy load={screens.aids}>
							{#snippet children({ default: VisualAidsSettings })}<VisualAidsSettings />{/snippet}
						</Lazy>
					{:else if screen === 'sound'}
						<Lazy load={screens.sound}>
							{#snippet children([
								{ default: AudioSettings },
								{ default: AiVoiceSettings },
								{ default: SpeakingSettings }
							])}
								{#if session.workspaces.current}
									{@const active = session.workspaces.current}
									<AudioSettings
										settings={active.settings}
										language={active.language}
										natural={session.naturalVoice}
										player={{ play: (clips, rate) => session.player.play(clips, rate) }}
										onChange={async (patch) =>
											void (await session.workspaces.setSettings(active.id, patch))}
									/>
									<AiVoiceSettings
										settings={active.settings}
										language={active.language}
										onChange={async (patch) =>
											void (await session.workspaces.setSettings(active.id, patch))}
									/>
								{:else}
									<StateNote kind="no-workspace" layout="inline" />
								{/if}
								<!-- Speaking (#136): the microphone and Keep my recordings, settings of this device. -->
								<SpeakingSettings />
							{/snippet}
						</Lazy>
					{:else if screen === 'features'}
						<Lazy load={screens.features}>
							{#snippet children({ default: FeatureSettings })}<FeatureSettings />{/snippet}
						</Lazy>
					{:else if screen === 'ai'}
						<Lazy load={screens.ai}>
							{#snippet children({ default: AiSettings })}<AiSettings />{/snippet}
						</Lazy>
					{:else if screen === 'appearance'}
						<Lazy load={screens.appearance}>
							{#snippet children({ default: AppearanceSettings })}<AppearanceSettings
									part="look"
								/>{/snippet}
						</Lazy>
					{:else if screen === 'access'}
						<Lazy load={screens.appearance}>
							{#snippet children({ default: AppearanceSettings })}<AppearanceSettings
									part="reading"
								/>{/snippet}
						</Lazy>
					{:else if screen === 'notifications'}
						<Lazy load={screens.notifications}>
							{#snippet children({ default: NotificationSettings })}<NotificationSettings />{/snippet}
						</Lazy>
					{:else if screen === 'keyboard'}
						<Lazy load={screens.keyboard}>
							{#snippet children({ default: ShortcutSettings })}<ShortcutSettings />{/snippet}
						</Lazy>
					{:else if screen === 'workspaces'}
						<Lazy load={screens.workspaces}>
							{#snippet children({ default: WorkspaceManage })}<WorkspaceManage />{/snippet}
						</Lazy>
					{:else if screen === 'data'}
						<Lazy load={screens.data}>
							{#snippet children({ default: DictionarySettings })}<DictionarySettings />{/snippet}
						</Lazy>
					{:else if screen === 'dictionary'}
						<Lazy load={screens.dictionary}>
							{#snippet children({ default: DictionaryDetail })}<DictionaryDetail
									id={dictionaryId}
								/>{/snippet}
						</Lazy>
					{:else if screen === 'dictionary-add'}
						<Lazy load={screens['dictionary-add']}>
							{#snippet children({ default: DictionaryAdd })}<DictionaryAdd />{/snippet}
						</Lazy>
					{:else if screen === 'admin'}
						<Lazy load={screens.admin}>
							{#snippet children({ default: AdminSettings })}<AdminSettings />{/snippet}
						</Lazy>
					{:else if screen === 'about'}
						<Lazy load={screens.about}>
							{#snippet children({ default: SettingsAbout })}<SettingsAbout />{/snippet}
						</Lazy>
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
