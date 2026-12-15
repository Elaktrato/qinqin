<script lang="ts">
	// The accounts (#367; AdminUsers board): a search over user names and addresses, underline filters (All, Admins,
	// Disabled, No two-step sign-in), then one row per account — face, name, role and last seen, and what needs
	// attention in words — each opening the account's page. "New" opens a new account; "Select" picks accounts for
	// the bulk actions (#316, BulkActionsDialog: new passwords, signing out; re-authenticated).
	//
	// API: <AdminUsers />
	import { tick } from 'svelte';
	import { loadErrorText } from '#lib/api/apiErrors.ts';
	import { listUsers, type AdminUserDto, type BulkResult } from '#lib/api/adminUsers.ts';
	import { useApp } from '#lib/context/context.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { ActionBar, Button, LoadState, PageHead, Row, SearchField, Tabs, resource } from '#lib/ui/index.ts';
	import BulkActionsDialog from './BulkActionsDialog.svelte';
	import { doneText } from './bulkView';
	import { adminHomeHref, adminSectionHref, adminUserHref } from './sections';
	import { USER_FILTERS, USER_FILTER_KEYS, userListRows, type UserFilter } from './usersView';

	const app = useApp();
	const users = resource<AdminUserDto[]>(() => listUsers());
	let filter = $state<UserFilter>('all');
	let query = $state('');
	let selecting = $state(false);
	let selected = $state<number[]>([]);
	let bulkOpen = $state(false);
	let notice = $state('');
	let selectButton = $state<HTMLElement>();

	function toggle(id: number, on: boolean): void {
		selected = on ? [...new Set([...selected, id])] : selected.filter((s) => s !== id);
	}

	async function stopSelecting(): Promise<void> {
		selecting = false;
		selected = [];
		await tick();
		selectButton?.focus();
	}

	async function closeBulk(result: BulkResult | null): Promise<void> {
		bulkOpen = false;
		if (result) {
			notice = doneText(result);
			await stopSelecting();
			users.reload();
		}
	}
</script>

<PageHead title={t('admin.section.users')} back={adminHomeHref()} backLabel={t('admin.section.home')}>
	{#snippet actions()}
		{#if selecting}
			<Button variant="plain" onclick={() => void stopSelecting()}>{t('common.action.cancel')}</Button>
		{:else}
			<Button variant="plain" bind:element={selectButton} onclick={() => (selecting = true)}>
				{t('admin.users.select')}
			</Button>
			<Button variant="plain" href={adminSectionHref('user-new')}>{t('admin.users.new')}</Button>
		{/if}
	{/snippet}
</PageHead>

<SearchField
	label={t('admin.users.search')}
	placeholder={t('admin.users.search')}
	bind:value={query}
	autocomplete="off"
/>

<Tabs
	label={t('admin.users.filters')}
	tabs={USER_FILTERS.map((id) => ({ id, label: t(USER_FILTER_KEYS[id]) }))}
	bind:selected={filter}
	scroll
/>

<p class="notice" role="status">{notice}</p>

<LoadState resource={users} layout="inline" errorText={loadErrorText} empty={{ title: t('admin.users.empty') }}>
	{#snippet children(list)}
		{@const rows = userListRows(list, filter, query, app.auth.user?.id ?? 0, new Date())}
		{#if rows.length === 0}
			<p class="muted">{t('admin.users.noMatch')}</p>
		{:else if selecting}
			<ul class="pick" aria-label={t('admin.section.users')}>
				{#each rows as row (row.id)}
					<li>
						<label>
							<input
								type="checkbox"
								checked={selected.includes(row.id)}
								onchange={(e) => toggle(row.id, e.currentTarget.checked)}
							/>
							<Avatar name={row.username} src={row.avatarUrl} size="s" />
							<span class="name">
								{row.self ? t('admin.users.you', { name: row.username }) : row.username}
							</span>
						</label>
					</li>
				{/each}
			</ul>
		{:else}
			<ul class="rows" aria-label={t('admin.section.users')}>
				{#each rows as row (row.id)}
					<li>
						<Row
							label={row.self ? t('admin.users.you', { name: row.username }) : row.username}
							sub={row.sub}
							value={row.flag}
							tone={row.bad ? 'bad' : 'muted'}
							href={adminUserHref(row.id)}
						>
							{#snippet lead()}<Avatar name={row.username} src={row.avatarUrl} size="m" />{/snippet}
						</Row>
					</li>
				{/each}
			</ul>
		{/if}
	{/snippet}
</LoadState>

{#if selecting && selected.length > 0}
	<ActionBar
		label={t('admin.users.selected', { count: selected.length })}
		actions={[{ id: 'bulk', label: t('admin.users.bulk'), icon: 'sign-out', onclick: () => (bulkOpen = true) }]}
	/>
{/if}
{#if bulkOpen}<BulkActionsDialog
		scope={{ userIds: selected }}
		here={adminSectionHref('users')}
		onclose={closeBulk}
	/>{/if}

<style>
	.rows,
	.pick {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.pick label {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-height: var(--row-min);
		border-bottom: 1px solid var(--hair);
	}
	.pick input {
		inline-size: 1.25rem;
		block-size: 1.25rem;
		accent-color: var(--accent);
	}
	.name {
		font-weight: var(--weight-bold);
	}
	.notice,
	.muted {
		margin: 0;
		font-size: var(--font-size-s);
	}
	.muted {
		color: var(--readable-muted);
	}
</style>
