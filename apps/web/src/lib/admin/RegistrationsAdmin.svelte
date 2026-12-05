<script lang="ts">
	// Settings → Admin → Sign-ups (#321): the sign-ups waiting for approval, with Approve and Deny. A waiting
	// sign-up is no account: nothing exists for the person until it is approved.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { getAuthSettings } from '#lib/api/adminSettings.ts';
	import { adminGroups, type AdminGroup } from '#lib/api/groups.ts';
	import { listRegistrations, type RegistrationRequest } from '#lib/api/registrations.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Section } from '#lib/ui/index.ts';
	import DecideSignUpDialog from './DecideSignUpDialog.svelte';
	import { decidedText, registrationRows } from './registrationsView';

	let { oncount }: { oncount?: (count: number) => void } = $props();

	let requests = $state<RegistrationRequest[]>([]);
	let groups = $state<AdminGroup[]>([]);
	let mailConfigured = $state(false);
	let approvalMode = $state(true);
	let loaded = $state(false);
	let error = $state('');
	let status = $state('');
	let deciding = $state<{ kind: 'approve' | 'deny'; request: RegistrationRequest } | null>(null);

	const rows = $derived(registrationRows(requests));

	async function load(): Promise<void> {
		try {
			const [list, settings, all] = await Promise.all([listRegistrations(), getAuthSettings(), adminGroups()]);
			requests = list.requests;
			mailConfigured = settings.mail.configured;
			approvalMode = settings.registration === 'approval';
			groups = all;
			error = '';
			oncount?.(requests.length);
		} catch (err) {
			error = errorText(err, t('admin.signups.error.load'));
		} finally {
			loaded = true;
		}
	}
	onMount(() => void load());

	function open(kind: 'approve' | 'deny', id: number): void {
		const request = requests.find((r) => r.id === id);
		if (request) deciding = { kind, request };
	}

	async function closed(decided: { notified: boolean } | null): Promise<void> {
		const d = deciding;
		deciding = null;
		if (!d || !decided) return;
		status = decidedText(d.kind, d.request.username, decided.notified);
		await load();
	}
</script>

<Section title={t('admin.signups.title')}>
	<p class="muted">{t('admin.signups.intro')}</p>
	{#if loaded && !approvalMode}<p class="muted" role="note">{t('admin.signups.notInApproval')}</p>{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="ok" role="status">{status}</p>
	{#if loaded && rows.length > 0}
		<ul class="rows" aria-label={t('admin.signups.title')}>
			{#each rows as row (row.id)}
				<li>
					<div class="what">
						<span class="name">{row.username}</span>
						<span class:muted={!row.hasEmail}>{row.email}</span>
						<span class="muted">{row.when}</span>
						{#if row.group}<span class="muted">{t('admin.signups.groupChip', { group: row.group })}</span>{/if}
					</div>
					<div class="actions">
						<Button variant="primary" aria-label={t('admin.signups.approveNamed', { username: row.username })}
							onclick={() => open('approve', row.id)}>{t('admin.signups.approve')}</Button
						>
						<Button aria-label={t('admin.signups.denyNamed', { username: row.username })} onclick={() => open('deny', row.id)}
							>{t('admin.signups.deny')}</Button
						>
					</div>
				</li>
			{/each}
		</ul>
	{:else if loaded && !error}
		<p class="muted">{t('admin.signups.none')}</p>
	{/if}
</Section>

{#if deciding}
	<DecideSignUpDialog kind={deciding.kind} request={deciding.request} {groups} {mailConfigured} onclose={closed} />
{/if}

<style>
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-4);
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
		max-width: 100%;
		overflow-wrap: anywhere;
	}

	.name {
		font-weight: var(--weight-strong);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.muted {
		color: var(--readable-muted);
	}

	.ok:empty {
		display: none;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
