<script lang="ts">
	// Settings → Admin → Groups (#313): every group of the server with its counts (a group without a group admin
	// says so), a form to make one, and the group's management view.
	import { onMount, tick } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { adminCreateGroup, adminGroups, type AdminGroup } from '#lib/api/groups.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Chip, Field, Section } from '#lib/ui/index.ts';
	import GroupAdminDetail from './GroupAdminDetail.svelte';
	import PermissionDefaults from './PermissionDefaults.svelte';
	import DefaultsEditor from '#lib/groups/defaults/DefaultsEditor.svelte';

	let groups = $state<AdminGroup[]>([]);
	let loaded = $state(false);
	let error = $state('');
	let busy = $state(false);
	let name = $state('');
	let description = $state('');
	let open = $state<number | null>(null);
	let heading = $state<HTMLInputElement | HTMLTextAreaElement | undefined>(undefined);

	async function load(): Promise<void> {
		try {
			groups = await adminGroups();
			error = '';
		} catch (err) {
			error = errorText(err, t('groups.error.load'));
		} finally {
			loaded = true;
		}
	}
	onMount(() => void load());

	async function create(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (busy) return;
		busy = true;
		error = '';
		try {
			const out = await adminCreateGroup(name, description);
			name = '';
			description = '';
			await load();
			open = out.group.id;
		} catch (err) {
			error = errorText(err, t('admin.groups.error.create'));
		} finally {
			busy = false;
		}
	}

	async function close(): Promise<void> {
		open = null;
		await load();
		await tick();
		heading?.focus();
	}
</script>

{#if open !== null}
	<GroupAdminDetail id={open} onclose={close} />
{:else}
	<Section title={t('admin.groups.title')}>
		<p class="muted">{t('admin.groups.intro')}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		{#if loaded && groups.length > 0}
			<ul class="rows" aria-label={t('admin.groups.title')}>
				{#each groups as g (g.id)}
					<li>
						<div class="what">
							<span class="name">{g.name}</span>
							<span class="muted">{t('groups.memberCount', { count: g.memberCount })}{g.pendingCount > 0
									? ' · ' + t('admin.groups.pendingCount', { count: g.pendingCount })
									: ''}</span>
						</div>
						<div class="tags">
							{#if g.adminCount === 0}<Chip>{t('groups.noAdmins')}</Chip>{/if}
							{#if g.locked}<Chip>{t('groups.locked')}</Chip>{/if}
							{#if g.allowNewAccounts}<Chip>{t('admin.groups.newAccounts')}</Chip>{/if}
						</div>
						<Button onclick={() => (open = g.id)} aria-label={t('admin.groups.manageNamed', { name: g.name })}
							>{t('admin.groups.manage')}</Button
						>
					</li>
				{/each}
			</ul>
		{:else if loaded}
			<p class="muted">{t('admin.groups.none')}</p>
		{/if}
	</Section>

	<Section title={t('admin.groups.create.title')}>
		<form class="stack" onsubmit={create}>
			<Field label={t('groups.field.name')} bind:value={name} bind:element={heading} maxlength={80} required autocomplete="off" />
			<Field label={t('groups.field.description')} multiline bind:value={description} maxlength={500} />
			<Button type="submit" variant="primary" disabled={busy || name.trim() === ''}>{t('admin.groups.create.submit')}</Button>
		</form>
	</Section>

	<PermissionDefaults />

	<DefaultsEditor scope={{ kind: 'server' }} />
{/if}

<style>
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-3);
	}

	.rows li {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		justify-content: space-between;
	}

	.what {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.name {
		font-weight: var(--weight-strong);
	}

	.tags {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.stack {
		display: grid;
		gap: var(--space-3);
		max-width: 26rem;
	}

	.muted {
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
