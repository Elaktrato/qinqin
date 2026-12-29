<script lang="ts">
	// The Settings list (#366, the Settings board, regrouped after the designer review of 2026-12-29): Search settings
	// at the top, your account row (face, name, sign-in), then Learning (with the workspace's flag), Your app,
	// Workspaces and content, Account, Help and, for admins, Server, each a section heading over rows that open the
	// sub-screens, each row with a line saying what its screen holds; Sign out at the bottom as quiet
	// text. A search replaces the sections with the screens it finds (searchSettings: their names, lines and search
	// words), each with the screen it sits under. On a wide screen the list stays beside the open sub-screen, which it
	// marks as the current row. A row shows a value only where it is at hand without a load (plan Ruling 8).
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { requestSignOut } from '#lib/account/signOut.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import WorkspaceLabel from '#lib/workspace/WorkspaceLabel.svelte';
	import { Button, Row, SearchField, Section } from '#lib/ui/index.ts';
	import {
		ACCOUNT_SCREENS,
		SETTINGS_LIST,
		type SettingsListSectionId,
		screenLabel,
		screenParentLabel,
		screenSub,
		searchAdmin,
		searchSettings,
		settingsHref,
		type SettingsScreen
	} from './tabs';
	import { ADMIN_SECTION_LABELS, adminSectionHref } from '#lib/admin/sections.ts';

	let { current = null, heading = 1 }: { current?: SettingsScreen | null; heading?: 1 | 2 } = $props();

	const app = useApp();
	const session = useSession();
	const admin = $derived(app.auth.user?.admin === true);
	const name = $derived(app.auth.user?.username ?? '');
	const picture = $derived(app.auth.user?.avatarUrl ?? null);
	const workspace = $derived(session.workspaces.current);
	let query = $state('');
	const searching = $derived(query.trim() !== '');
	const found = $derived(searchSettings(query, admin));
	// An admin's search also finds the places of Server admin (smtp, budget, sign-up).
	const foundAdmin = $derived(admin ? searchAdmin(query) : []);
	const total = $derived(found.length + foundAdmin.length);
	const status = $derived(
		!searching
			? ''
			: total > 0
				? t('settings.search.results', { count: total })
				: t('settings.search.none', { query: query.trim() })
	);

	function value(screen: SettingsScreen): string | undefined {
		if (screen === 'workspaces')
			return session.workspaces.list.length > 0 ? formatNumber(session.workspaces.list.length) : undefined;
		return undefined;
	}

	const SECTION_TITLES: Record<SettingsListSectionId, () => string> = {
		learning: () => t('settings.list.learning'),
		app: () => t('settings.list.app'),
		content: () => t('settings.list.content'),
		account: () => t('settings.list.account'),
		help: () => t('settings.list.help'),
		server: () => t('settings.list.server')
	};
</script>

<div class="settings-list">
	<svelte:element this={`h${heading}`} class="title">{t('settings.title')}</svelte:element>
	<div class="search">
		<SearchField label={t('settings.search.label')} placeholder={t('settings.search.label')} bind:value={query} />
	</div>
	<!-- One live line: the count for a screen reader while results show, the "nothing found" line itself otherwise. -->
	<p class:visually-hidden={!searching || total > 0} class:none={searching && total === 0} role="status">
		{status}
	</p>
	{#if searching}
		{#if total > 0}
			<div class="results">
				{#each found as screen (screen)}
					<Row
						label={screenLabel(screen)}
						sub={screenParentLabel(screen) ?? screenSub(screen)}
						href={settingsHref(screen)}
						current={current === screen}
					/>
				{/each}
				{#each foundAdmin as place (place)}
					<Row
						label={ADMIN_SECTION_LABELS[place]}
						sub={ADMIN_SECTION_LABELS.home}
						href={adminSectionHref(place)}
					/>
				{/each}
			</div>
		{/if}
	{:else}
		<Row
			label={name}
			sub={t('settings.list.accountSub')}
			href={settingsHref('account')}
			current={current !== null && (current === 'account' || ACCOUNT_SCREENS.includes(current))}
		>
			{#snippet lead()}<Avatar {name} size="l" src={picture} />{/snippet}
		</Row>
		{#each SETTINGS_LIST(admin) as section (section.id)}
			{#if section.id !== 'learning' || workspace}
				<Section title={SECTION_TITLES[section.id]()} level={heading === 1 ? 2 : 3} group>
					{#snippet actions()}{#if section.id === 'learning' && workspace}<WorkspaceLabel
								{workspace}
								list={session.workspaces.list}
								size={16}
							/>{/if}{/snippet}
					{#each section.screens as screen (screen)}
						<Row
							label={screenLabel(screen)}
							sub={screenSub(screen)}
							value={value(screen)}
							href={settingsHref(screen)}
							current={current === screen}
						/>
					{/each}
				</Section>
			{/if}
		{/each}
	{/if}
	<div class="sign-out">
		<Button variant="plain" tone="muted" onclick={() => void requestSignOut(app)}>{t('nav.signOut')}</Button>
	</div>
</div>

<style>
	.settings-list {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-4);
	}

	.title {
		margin: 0;
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
		line-height: var(--line-tight);
	}

	.none {
		margin: 0;
		color: var(--readable-muted);
	}

	.sign-out {
		padding-block: var(--space-2) var(--space-6);
	}
</style>
