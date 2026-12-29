<script lang="ts">
	// Settings (#366, the Settings board and its sub-screens): `/settings` is the list; `?tab=<id>` opens a sub-screen
	// with a back link to its parent (tabs.ts). On a wide screen the list stays beside the open sub-screen
	// (master–detail, design §8). A sub-screen is mounted only while it is open, like a page of its own.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { aiReady } from '#lib/features/aiReady.svelte.ts';
	import { aiOn } from '#lib/features/index.ts';
	import { readAiVoice } from '#lib/audio/aiVoice.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { PageHead, Row, Section, StateNote } from '#lib/ui/index.ts';
	import SettingsList from '#lib/settings/SettingsList.svelte';
	import {
		movedTabHref,
		type SettingsScreen,
		parseSettingsScreen,
		screenLabel,
		screenParentHref,
		screenParentLabel,
		screenSub,
		settingsHref,
		settingsTitleParts
	} from '#lib/settings/tabs.ts';
	import type { PageProps } from './$types';

	const app = useApp();
	const session = useSession();
	const admin = $derived(app.auth.user?.admin === true);
	const screen = $derived(parseSettingsScreen(page.url.searchParams.get('tab'), admin));
	const dictionaryId = $derived(Number(page.url.searchParams.get('id')) || 0);

	// The open screen's own chunk, loaded with the route (+page.ts). It counts only while it is the screen of this
	// address and the viewer's (a member's `?tab=admin` is the list).
	let { data }: PageProps = $props();
	const loaded = $derived(data.loaded !== null && data.loaded.screen === screen ? data.loaded : null);

	// The rows that open a screen under another one (Study → What you know, Scheduling, Time off and More; Reading
	// aids → Visual aids); Account and Appearance list their own.
	const child = (s: SettingsScreen) => ({ label: screenLabel(s), sub: screenSub(s), href: settingsHref(s) });
	const below = {
		known: child('known'),
		scheduling: child('scheduling'),
		timeoff: child('timeoff'),
		studymore: child('studymore'),
		aids: child('aids')
	};

	/** "Chinese (Novels)", or the language alone for an unnamed workspace (the Language screen's hint names it). */
	function workspaceName(workspace: { language: string; name?: string | null }): string {
		const language = languageLabel(workspace.language);
		return workspace.name ? t('settings.workspaces.labelNamed', { language, name: workspace.name }) : language;
	}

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
		<!-- top: a screen of the list itself (not the admin area, whose pages bring their own head). On a wide screen the list
		     stands beside it, so its back link is left out. -->
		<div class="screen" class:top={screen !== 'admin' && screenParentLabel(screen) === undefined}>
			<!-- The admin area brings its own head per page (#367). -->
			<!-- The screen's name in the large size, so it stands above its section headings. -->
			{#if screen !== 'admin'}<PageHead title={screenLabel(screen)} back={screenParentHref(screen)} big />{/if}
			{#key screen}
				<div class="body">
					{#if loaded?.screen === 'account'}
						{@const { default: AccountSettings } = loaded.parts}
						<AccountSettings />
					{:else if loaded?.screen === 'password'}
						{@const { default: AccountPassword } = loaded.parts}
						<AccountPassword />
					{:else if loaded?.screen === 'twostep'}
						{@const { default: TwoFactorManage } = loaded.parts}
						<TwoFactorManage />
					{:else if loaded?.screen === 'tokens'}
						{@const { default: AccessTokens } = loaded.parts}
						<AccessTokens />
					{:else if loaded?.screen === 'signin'}
						{@const [{ default: Passkeys }, { default: LinkedAccounts }, { default: AccountEmail }] =
							loaded.parts}
						<Passkeys />
						<LinkedAccounts />
						<AccountEmail />
					{:else if loaded?.screen === 'files'}
						{@const { default: AccountStorage } = loaded.parts}
						<AccountStorage />
					{:else if loaded?.screen === 'yourdata'}
						{@const [{ default: YourData }, { default: AccountDelete }] = loaded.parts}
						<YourData />
						<AccountDelete />
					{:else if loaded?.screen === 'privacy'}
						{@const { default: BlockedPeople } = loaded.parts}
						<BlockedPeople />
					{:else if loaded?.screen === 'study'}
						{@const [{ default: StudySettings }, { default: StudyDaySettings }] = loaded.parts}
						<!-- The screens under Study come first, so the way to them is not below the forms (the settings
						     clean-up); Daily goals live in Progress and its row goes there. -->
						<Section>
							<Row {...below.known} />
							<Row {...below.scheduling} />
							<Row {...below.timeoff} />
							<Row {...below.studymore} />
							<Row label={t('settings.goal.title')} sub={t('settings.goal.moved')} href="/stats/goals" />
						</Section>
						<StudySettings part="study" />
						<StudyDaySettings />
					{:else if loaded?.screen === 'known'}
						{@const [{ default: KnownSettings }, { default: LevelCheck }] = loaded.parts}
						<KnownSettings fromSetup={page.url.searchParams.get('from') === 'setup'} />
						<LevelCheck />
					{:else if loaded?.screen === 'timeoff'}
						{@const { default: StudySettings } = loaded.parts}
						<StudySettings part="timeoff" />
					{:else if loaded?.screen === 'scheduling'}
						{@const { default: LeechSettings } = loaded.parts}
						<LeechSettings />
						<Section title={t('settings.scheduling.fsrsTitle')}>
							<p class="hint">{t('settings.scheduling.fsrsHint')}</p>
							<Row label={t('settings.scheduling.fsrsOpen')} href="/study/scheduling" />
						</Section>
					{:else if loaded?.screen === 'studymore'}
						{@const [
							{ default: HintSettings },
							{ default: FeedbackSettings },
							{ default: DictationSettings },
							{ default: WritingSettings },
							{ default: ConjugationSettings },
							{ default: StarterSettings }
						] = loaded.parts}
						<HintSettings />
						<FeedbackSettings />
						<DictationSettings />
						<WritingSettings />
						<ConjugationSettings />
						<StarterSettings />
					{:else if loaded?.screen === 'display'}
						{@const [
							{ default: ScriptSettings },
							{ default: RomanisationSettings },
							{ default: IpaCardsSettings },
							{ default: ToneSettings }
						] = loaded.parts}
						<ScriptSettings />
						<RomanisationSettings />
						<IpaCardsSettings />
						<ToneSettings />
						<Section>
							<Row {...below.aids} />
						</Section>
					{:else if loaded?.screen === 'aids'}
						{@const { default: VisualAidsSettings } = loaded.parts}
						<VisualAidsSettings />
					{:else if loaded?.screen === 'sound'}
						{@const [
							{ default: AudioSettings },
							{ default: AiVoiceSettings },
							{ default: SpeakingSettings }
						] = loaded.parts}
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
							<!-- The AI voice is offered only with AI (the switch on and an AI key, aiReady); with the switch on
							     but no key, one switched on earlier stays shown so it can be switched off. The switch off hides it. -->
							{#if aiReady(session) || (aiOn(session.features.list) && readAiVoice(active.settings).enabled)}
								<AiVoiceSettings
									settings={active.settings}
									language={active.language}
									onChange={async (patch) =>
										void (await session.workspaces.setSettings(active.id, patch))}
								/>
							{/if}
						{:else}
							<StateNote kind="no-workspace" layout="inline" />
						{/if}
						<!-- Speaking (#136): the microphone and Keep my recordings, settings of this device. -->
						<SpeakingSettings />
					{:else if loaded?.screen === 'features'}
						{@const { default: FeatureSettings } = loaded.parts}
						<FeatureSettings />
					{:else if loaded?.screen === 'ai'}
						{@const { default: AiSettings } = loaded.parts}
						<AiSettings />
					{:else if loaded?.screen === 'language'}
						{@const [{ default: InterfaceLanguage }, { default: WorkspaceLanguageSettings }] = loaded.parts}
						<InterfaceLanguage />
						{#if session.workspaces.current}
							<WorkspaceLanguageSettings label={workspaceName(session.workspaces.current)} />
						{/if}
					{:else if loaded?.screen === 'appearance'}
						{@const { default: AppearanceSettings } = loaded.parts}
						<AppearanceSettings part="look" />
					{:else if loaded?.screen === 'access'}
						{@const { default: AppearanceSettings } = loaded.parts}
						<AppearanceSettings part="reading" />
					{:else if loaded?.screen === 'notifications'}
						{@const { default: NotificationSettings } = loaded.parts}
						<NotificationSettings />
					{:else if loaded?.screen === 'keyboard'}
						{@const { default: ShortcutSettings } = loaded.parts}
						<ShortcutSettings />
					{:else if loaded?.screen === 'workspaces'}
						{@const { default: WorkspaceManage } = loaded.parts}
						<WorkspaceManage />
					{:else if loaded?.screen === 'data'}
						{@const { default: DictionarySettings } = loaded.parts}
						<DictionarySettings />
					{:else if loaded?.screen === 'dictionary'}
						{@const { default: DictionaryDetail } = loaded.parts}
						<DictionaryDetail id={dictionaryId} />
					{:else if loaded?.screen === 'dictionary-add'}
						{@const { default: DictionaryAdd } = loaded.parts}
						<DictionaryAdd />
					{:else if loaded?.screen === 'admin'}
						{@const { default: AdminSettings } = loaded.parts}
						<AdminSettings />
					{:else if loaded?.screen === 'about'}
						{@const { default: SettingsAbout } = loaded.parts}
						<SettingsAbout />
					{:else if loaded?.screen === 'report'}
						{@const { default: ReportProblem } = loaded.parts}
						<ReportProblem />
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

		.screen.top :global(.page-head .bar) {
			display: none;
		}
	}
</style>
