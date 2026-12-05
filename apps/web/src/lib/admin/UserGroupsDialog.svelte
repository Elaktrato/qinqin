<script lang="ts">
	// A user's groups, from the user overview (#313): the groups and requests they have, removing them from one,
	// and adding them to another as a member (a group admin is made in the group's own view, which asks for the
	// administrator's password).
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { adminGroups, adminRemoveMember, adminSetMember, adminUserGroups, type AdminGroup, type UserGroup } from '#lib/api/groups.ts';
	import { roleLabel, statusLabel } from '#lib/groups/rules.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Chip, Dialog, Select } from '#lib/ui/index.ts';

	let { id, username, onclose }: { id: number; username: string; onclose: () => void } = $props();

	let mine = $state<UserGroup[]>([]);
	let all = $state<AdminGroup[]>([]);
	let loaded = $state(false);
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');
	let pick = $state('');

	const others = $derived(all.filter((g) => !mine.some((m) => m.id === g.id && m.status === 'active')));

	async function load(): Promise<void> {
		try {
			[mine, all] = await Promise.all([adminUserGroups(id), adminGroups()]);
			error = '';
		} catch (err) {
			error = errorText(err, t('groups.error.load'));
		} finally {
			loaded = true;
		}
	}
	onMount(() => void load());

	async function act(fn: () => Promise<unknown>, done: string): Promise<void> {
		if (busy) return;
		busy = true;
		error = notice = '';
		try {
			await fn();
			notice = done;
			await load();
		} catch (err) {
			error = errorText(err, t('groups.error.action'));
		} finally {
			busy = false;
		}
	}

	function add(event: SubmitEvent): void {
		event.preventDefault();
		const g = all.find((x) => String(x.id) === pick);
		if (!g) return;
		pick = '';
		void act(() => adminSetMember(g.id, id, 'member'), t('admin.users.groups.added', { name: username, group: g.name }));
	}
</script>

<Dialog open title={t('admin.users.groups.title', { name: username })} onclose={onclose}>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="notice" role="status">{notice}</p>
	{#if loaded && mine.length > 0}
		<ul class="rows">
			{#each mine as g (g.id)}
				<li>
					<span class="name">{g.name}</span>
					<Chip>{roleLabel(g.role)}</Chip>
					{#if g.status === 'pending'}<Chip>{statusLabel(g.status)}</Chip>{/if}
					<Button tone="danger" disabled={busy} aria-label={t('admin.users.groups.removeNamed', { group: g.name })}
						onclick={() => act(() => adminRemoveMember(g.id, id), t('admin.users.groups.removed', { name: username, group: g.name }))}
						>{t('groups.members.remove')}</Button
					>
				</li>
			{/each}
		</ul>
	{:else if loaded}
		<p class="muted">{t('admin.users.groups.none')}</p>
	{/if}
	{#if others.length > 0}
		<form class="stack" onsubmit={add}>
			<Select
				label={t('admin.users.groups.add')}
				bind:value={pick}
				options={[{ value: '', label: t('admin.groups.add.choose') }, ...others.map((g) => ({ value: String(g.id), label: g.name }))]}
			/>
			<Button type="submit" disabled={busy || pick === ''}>{t('admin.groups.add.submit')}</Button>
		</form>
	{/if}
	{#snippet actions()}
		<Button onclick={onclose}>{t('common.action.close')}</Button>
	{/snippet}
</Dialog>

<style>
	.rows {
		list-style: none;
		margin: 0 0 var(--space-4);
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}

	.rows li {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}

	.name {
		font-weight: var(--weight-strong);
		overflow-wrap: anywhere;
	}

	.stack {
		display: grid;
		gap: var(--space-3);
	}

	.muted {
		color: var(--readable-muted);
	}

	.notice:empty {
		display: none;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
