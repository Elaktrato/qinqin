<script lang="ts">
	// Settings -> Admin -> Storage -> Quotas (#317): the server default, group quotas and user overrides. Quotas are
	// off by default; a quota only refuses new uploads and never deletes anything.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { EMPTY_LIMITS } from './quotaView';
	import { getQuotas, putQuota, type QuotaLimits, type QuotaScope, type QuotasAnswer } from '#lib/api/adminStorage.ts';
	import { adminGroups, type AdminGroup } from '#lib/api/groups.ts';
	import { listUsers, type AdminUserDto } from '#lib/api/adminUsers.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Select } from '#lib/ui/index.ts';
	import QuotaForm from './QuotaForm.svelte';
	import { limitsLine } from './quotaView';

	let answer = $state<QuotasAnswer | null>(null);
	let groups = $state<AdminGroup[]>([]);
	let users = $state<AdminUserDto[]>([]);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let editing = $state<string | null>(null); // 'server' | 'group:<id>' | 'user:<id>'
	let addScope = $state<'group' | 'user'>('group');
	let addId = $state('');

	async function load(): Promise<void> {
		try {
			[answer, groups, users] = await Promise.all([getQuotas(), adminGroups(), listUsers()]);
			error = '';
		} catch (err) {
			error = errorText(err, t('admin.storage.loadError'));
		}
	}

	async function save(scope: QuotaScope, id: number, limits: QuotaLimits): Promise<void> {
		busy = true;
		notice = '';
		try {
			await putQuota(scope, id, limits);
			editing = null;
			addId = '';
			notice = t('admin.storage.quota.saved');
			await load();
		} catch (err) {
			error = errorText(err, t('admin.storage.actionError'));
		} finally {
			busy = false;
		}
	}

	const addOptions = $derived(
		addScope === 'group'
			? groups.filter((g) => !answer?.groups.some((q) => q.id === g.id)).map((g) => ({ value: String(g.id), label: g.name }))
			: users.filter((u) => !answer?.users.some((q) => q.id === u.id)).map((u) => ({ value: String(u.id), label: u.username }))
	);

	onMount(() => void load());
</script>

<h3>{t('admin.storage.quota.title')}</h3>
<p class="hint">{t('admin.storage.quota.intro')}</p>
{#if error}<p class="error" role="alert">{error}</p>{/if}
{#if notice}<p role="status" class="notice">{notice}</p>{/if}
{#if answer}
	<ul class="cards" data-testid="storage-quotas">
		<li>
			<div class="head"><strong>{t('admin.storage.quota.server')}</strong></div>
			<p class="parts">{limitsLine(answer.server)}</p>
			{#if editing === 'server'}
				<QuotaForm limits={answer.server} {busy} onsave={(l) => save('server', 0, l)} testid="quota-form-server" />
			{:else}
				<Button disabled={busy} onclick={() => (editing = 'server')}>{t('admin.storage.quota.edit')}</Button>
			{/if}
		</li>
		{#each answer.groups as q (q.id)}
			<li>
				<div class="head"><strong>{q.name}</strong> <span class="kind">{t('admin.storage.quota.group')}</span></div>
				<p class="parts">{limitsLine(q.limits)}</p>
				{#if editing === `group:${q.id}`}
					<QuotaForm limits={q.limits} {busy} onsave={(l) => save('group', q.id, l)} />
				{:else}
					<Button disabled={busy} onclick={() => (editing = `group:${q.id}`)}>{t('admin.storage.quota.edit')}</Button>
				{/if}
			</li>
		{/each}
		{#each answer.users as q (q.id)}
			<li>
				<div class="head"><strong>{q.name}</strong> <span class="kind">{t('admin.storage.quota.user')}</span></div>
				<p class="parts">{limitsLine(q.limits)}</p>
				{#if editing === `user:${q.id}`}
					<QuotaForm limits={q.limits} {busy} onsave={(l) => save('user', q.id, l)} />
				{:else}
					<Button disabled={busy} onclick={() => (editing = `user:${q.id}`)}>{t('admin.storage.quota.edit')}</Button>
				{/if}
			</li>
		{/each}
	</ul>
	<div class="add">
		<Select
			label={t('admin.storage.quota.addFor')}
			bind:value={addScope}
			options={[
				{ value: 'group', label: t('admin.storage.quota.group') },
				{ value: 'user', label: t('admin.storage.quota.user') }
			]}
		/>
		<Select
			label={t('admin.storage.quota.addWho')}
			bind:value={addId}
			options={[{ value: '', label: t('admin.storage.quota.choose') }, ...addOptions]}
		/>
	</div>
	{#if addId}
		<QuotaForm limits={EMPTY_LIMITS} {busy} onsave={(l) => save(addScope, Number(addId), l)} testid="quota-form-add" />
	{/if}
{/if}

<style>
	h3 {
		margin: var(--space-5) 0 var(--space-2);
		font-size: var(--font-size-l);
		font-weight: var(--weight-strong);
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.cards li {
		display: grid;
		gap: var(--space-1);
		padding: var(--space-2) 0;
		border-bottom: 1px solid var(--hair);
	}
	.head {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		overflow-wrap: anywhere;
	}
	.kind,
	.parts,
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
		margin: 0;
		overflow-wrap: anywhere;
	}
	.add {
		display: grid;
		gap: var(--space-2);
		grid-template-columns: repeat(auto-fit, minmax(10rem, 1fr));
		margin: var(--space-3) 0 var(--space-2);
	}
</style>
