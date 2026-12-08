<script lang="ts">
	// The side menu's content (side-menu mode; v0.11.0 SideMenu board, #356): the workspaces as a row of flags in
	// the person's order (#398; tap to switch, + to add a language) with the current one named under it; Home and
	// the places with icon and label (a member's page marks its place); Notifications (the bell's page, with its
	// unread dot); and at the bottom the person — face, name and a Settings link. Following a link or switching
	// closes the menu (onnavigate).
	import { t } from '#lib/i18n/index.ts';
	import Flag from '#lib/components/Flag.svelte';
	import { workspaceDisplay } from '#lib/languages/index.ts';
	import Icon from '#lib/ui/Icon.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import Tooltip from '#lib/ui/Tooltip.svelte';
	import Avatar from './Avatar.svelte';
	import { homeSection, placeOf, topSections, type FrameSection } from './sections';
	import { useApp } from '#lib/context/context.ts';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();
	const app = useApp();

	let {
		sections,
		current,
		onnavigate
	}: { sections: readonly FrameSection[]; current: string | null; onnavigate: () => void } = $props();

	const list = $derived(session.workspaces.list);
	const active = $derived(session.workspaces.current);
	const activeDisplay = $derived(active ? workspaceDisplay(list, active) : null);
	const rows = $derived([homeSection(), ...topSections(sections)]);
	const mark = $derived(placeOf(current, sections) ?? current);
	const unread = $derived(session.announcements.banner.length);
	const user = $derived(app.auth.user);

	function flagName(workspace: (typeof list)[number]): string {
		const d = workspaceDisplay(list, workspace);
		return d.showName && d.name !== d.label
			? t('app.workspaces.picker.currentNamed', { label: d.label, name: d.name })
			: t('app.workspaces.picker.current', { label: d.label });
	}

	function choose(id: number): void {
		session.workspaces.select(id);
		onnavigate();
	}
</script>

<div class="workspaces">
	<div class="ws-row" role="group" aria-label={t('app.workspaces.picker.list')}>
		{#each list as workspace (workspace.id)}
			{@const name = flagName(workspace)}
			<Tooltip text={name} placement="below-start">
				{#snippet children()}
					<button
						type="button"
						class="ws"
						aria-label={name}
						aria-current={workspace.id === active?.id ? 'true' : undefined}
						data-current-workspace={workspace.id === active?.id || undefined}
						onclick={() => choose(workspace.id)}><Flag code={workspace.language} size={24} decorative /></button
					>
				{/snippet}
			</Tooltip>
		{/each}
		<IconButton
			href="/settings?tab=workspaces#new-workspace"
			label={t('nav.workspaces.add')}
			icon="add"
			class="ws add"
			onclick={onnavigate}
		/>
	</div>
	{#if active && activeDisplay}
		<p class="ws-name">
			<b>{activeDisplay.showName ? activeDisplay.name : activeDisplay.label}</b>
			{#if activeDisplay.showName && activeDisplay.name !== activeDisplay.label}<span>{activeDisplay.label}</span>{/if}
		</p>
	{/if}
</div>

<nav class="sections" aria-label={t('nav.main')}>
	{#each rows as row (row.id)}
		<a href={row.href} aria-current={mark === row.id ? 'page' : undefined} onclick={onnavigate}
			><Icon name={row.icon} /><span>{row.label}</span></a
		>
	{/each}
	<a href="/announcements" aria-label={unread > 0 ? t('nav.bell.new', { count: unread }) : undefined} onclick={onnavigate}
		><Icon name="bell" /><span>{t('nav.bell')}</span>{#if unread > 0}<span class="dot" aria-hidden="true"></span>{/if}</a
	>
</nav>

{#if user}
	<div class="account">
		<Avatar name={user.username} size="m" src={user.avatarUrl ?? null} />
		<span class="who">{user.username}</span>
		<a class="settings" href="/settings" onclick={onnavigate}>{t('nav.settings')}</a>
	</div>
{/if}

<style>
	.workspaces {
		padding: var(--space-4) var(--space-3) var(--space-2);
	}
	.ws-row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.ws,
	.ws-row :global(.add) {
		display: inline-grid;
		place-items: center;
		box-sizing: border-box;
		width: var(--hit);
		height: var(--hit);
		padding: 0;
		border: 1px solid var(--hair);
		border-radius: var(--radius);
		background: transparent;
		color: inherit;
		cursor: pointer;
	}
	.ws:hover {
		background: var(--raised);
	}
	/* The current workspace: an accent outline (a shape cue as well). */
	.ws[aria-current='true'] {
		border: 2px solid var(--accent);
	}
	.ws:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.ws-name {
		display: grid;
		margin: var(--space-2) 0 0;
		line-height: var(--line-tight);
	}
	.ws-name b {
		font-weight: var(--weight-strong);
	}
	.ws-name span {
		margin-top: var(--space-1);
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	.sections {
		display: grid;
		align-content: start;
		flex: 1;
		padding: var(--space-2) 0;
	}
	.sections a {
		position: relative;
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-height: var(--hit);
		padding: 0 var(--space-4);
		color: var(--text);
		text-decoration: none;
	}
	.sections a :global(svg) {
		color: var(--readable-muted);
	}
	.sections a:hover {
		background: var(--raised);
	}
	.sections a:focus-visible {
		outline: var(--focus-ring);
		outline-offset: calc(-1 * var(--focus-ring-offset));
	}
	/* The current place: the accent, 700, on the soft pill (a shape cue as well as the colour; TabBar's). */
	.sections a[aria-current='page'] {
		margin-inline: var(--space-2);
		padding-inline: var(--space-2);
		border-radius: var(--radius-button);
		background: var(--raised);
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
	}
	.sections a[aria-current='page'] :global(svg) {
		color: inherit;
	}
	.dot {
		width: 8px;
		height: 8px;
		margin-inline-start: auto;
		border-radius: 50%;
		background: var(--accent);
	}
	.settings {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
		padding-inline: var(--space-2);
		color: var(--reading-accent);
		font-weight: var(--weight-strong);
	}
	.settings:focus-visible {
		outline: var(--focus-ring);
		outline-offset: calc(-1 * var(--focus-ring-offset));
	}
	.account {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		padding: var(--space-2) var(--space-3);
		border-top: 1px solid var(--hair);
	}
	.who {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-weight: var(--weight-strong);
	}
	@media (forced-colors: active) {
		.ws[aria-current='true'] {
			border-color: Highlight;
		}
		.sections a[aria-current='page'] {
			color: Highlight;
			outline: 2px solid Highlight;
		}
		.dot {
			background: Highlight;
			forced-color-adjust: none;
		}
	}
</style>
