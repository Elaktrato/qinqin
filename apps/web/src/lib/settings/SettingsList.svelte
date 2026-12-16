<script lang="ts">
	// The Settings list (#366, the Settings board): your account row (face, name, "Account, password, sign-in"), then
	// This workspace (with its flag), App, and Data and server, each a section heading over rows that open the
	// sub-screens; Sign out at the bottom as quiet text. On a wide screen it stays beside the open sub-screen, which
	// it marks as the current row. A row shows a value only where it is at hand without a load (plan Ruling 8).
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { requestSignOut } from '#lib/account/signOut.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import WorkspaceLabel from '#lib/workspace/WorkspaceLabel.svelte';
	import { Button, Row, Section } from '#lib/ui/index.ts';
	import { ACCOUNT_SCREENS, SETTINGS_LIST, screenLabel, settingsHref, type SettingsScreen } from './tabs';

	let { current = null, heading = 1 }: { current?: SettingsScreen | null; heading?: 1 | 2 } = $props();

	const app = useApp();
	const session = useSession();
	const admin = $derived(app.auth.user?.admin === true);
	const name = $derived(app.auth.user?.username ?? '');
	const picture = $derived(app.auth.user?.avatarUrl ?? null);
	const workspace = $derived(session.workspaces.current);

	function value(screen: SettingsScreen): string | undefined {
		if (screen === 'workspaces')
			return session.workspaces.list.length > 0 ? formatNumber(session.workspaces.list.length) : undefined;
		if (screen === 'admin') return t('settings.list.adminValue');
		return undefined;
	}

	const sectionTitle = (id: 'workspace' | 'app' | 'data') =>
		id === 'workspace'
			? t('settings.list.workspace')
			: id === 'app'
				? t('settings.list.app')
				: t('settings.list.data');
</script>

<div class="settings-list">
	<svelte:element this={`h${heading}`} class="title">{t('settings.title')}</svelte:element>
	<Row
		label={name}
		sub={t('settings.list.accountSub')}
		href={settingsHref('account')}
		current={current !== null && (current === 'account' || ACCOUNT_SCREENS.includes(current))}
	>
		{#snippet lead()}<Avatar {name} size="l" src={picture} />{/snippet}
	</Row>
	{#each SETTINGS_LIST(admin) as section (section.id)}
		{#if section.id !== 'workspace' || workspace}
			<Section title={sectionTitle(section.id)} level={heading === 1 ? 2 : 3} group>
				{#snippet actions()}{#if section.id === 'workspace' && workspace}<WorkspaceLabel
							{workspace}
							list={session.workspaces.list}
							size={16}
						/>{/if}{/snippet}
				{#each section.screens as screen (screen)}
					<Row
						label={screenLabel(screen)}
						value={value(screen)}
						href={settingsHref(screen)}
						current={current === screen}
					/>
				{/each}
			</Section>
		{/if}
	{/each}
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

	.sign-out {
		padding-block: var(--space-2) var(--space-6);
	}
</style>
