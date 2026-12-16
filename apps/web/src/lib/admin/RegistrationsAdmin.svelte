<script lang="ts">
	// Server admin → Sign-up → Waiting for approval (#321; AdminSignup board, #367): the sign-ups waiting for approval,
	// each a row with Approve and Deny as text. A waiting sign-up is no account: nothing exists for the person until
	// it is approved.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { getAuthSettings } from '#lib/api/adminSettings.ts';
	import { adminGroups, type AdminGroup } from '#lib/api/groups.ts';
	import { listRegistrations, type RegistrationRequest } from '#lib/api/registrations.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Row, SectionHeading } from '#lib/ui/index.ts';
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

<section aria-labelledby="signups-waiting">
	<SectionHeading text={t('admin.signups.title')} id="signups-waiting" />
	{#if loaded && !approvalMode}<p class="muted" role="note">{t('admin.signups.notInApproval')}</p>{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="ok" role="status">{status}</p>
	{#if loaded && rows.length > 0}
		<ul class="rows" aria-label={t('admin.signups.title')}>
			{#each rows as row (row.id)}
				<li>
					<Row
						label={row.username}
						sub={[
							row.email,
							row.provider ? t('admin.signups.viaProvider', { provider: row.provider }) : '',
							row.when,
							row.group ? t('admin.signups.groupChip', { group: row.group }) : '',
							row.provider && row.providerAdmin
								? t('admin.signups.providerAdminChip', { provider: row.provider })
								: ''
						]
							.filter(Boolean)
							.join(' · ')}
					/>
					<div class="actions">
						<Button
							variant="plain"
							aria-label={t('admin.signups.approveNamed', { username: row.username })}
							onclick={() => open('approve', row.id)}
						>
							{t('admin.signups.approve')}
						</Button>
						<Button
							variant="plain"
							tone="muted"
							aria-label={t('admin.signups.denyNamed', { username: row.username })}
							onclick={() => open('deny', row.id)}
						>
							{t('admin.signups.deny')}
						</Button>
					</div>
				</li>
			{/each}
		</ul>
	{:else if loaded && !error}
		<p class="muted">{t('admin.signups.none')}</p>
	{/if}
</section>

{#if deciding}
	<DecideSignUpDialog kind={deciding.kind} request={deciding.request} {groups} {mailConfigured} onclose={closed} />
{/if}

<style>
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
		margin-bottom: var(--space-5);
	}

	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.actions {
		display: flex;
		justify-content: flex-end;
		gap: var(--space-1);
	}

	.muted {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.ok {
		margin: 0;
	}

	.ok:empty {
		display: none;
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
	}
</style>
