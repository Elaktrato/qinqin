<script lang="ts">
	// Settings -> Admin -> Maintenance (#340, docs/contracts/maintenance/): start maintenance with a message
	// and an expected end, change them, end it. The server refuses every change while it is on; this panel
	// is one of the few things that keep working.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		getAdminMaintenance,
		putAdminMaintenance,
		type AdminMaintenance,
		type MaintenanceChange
	} from '#lib/api/adminMaintenance.ts';
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, Section } from '#lib/ui/index.ts';
	import { MAX_MESSAGE, formError, localInputValue, messageLength, startChange, statusLine } from './maintenanceView';

	const app = useApp();
	let current = $state<AdminMaintenance | null>(null);
	let message = $state('');
	let until = $state('');
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);

	const problem = $derived(formError({ message, until }, Date.now()));

	function adopt(m: AdminMaintenance): void {
		current = m;
		message = m.message;
		until = localInputValue(m.until);
		// The banner follows at once, not at the next poll.
		app.maintenance.report({ active: m.active, message: m.message, until: m.until });
	}

	async function load(): Promise<void> {
		try {
			adopt(await getAdminMaintenance());
			error = '';
		} catch (err) {
			error = errorText(err, t('admin.maintenance.loadError'));
		}
	}

	async function send(change: MaintenanceChange, done: string): Promise<void> {
		busy = true;
		notice = '';
		try {
			adopt(await putAdminMaintenance(change));
			error = '';
			notice = done;
		} catch (err) {
			error = errorText(err, t('admin.maintenance.saveError'));
		} finally {
			busy = false;
		}
	}

	onMount(() => void load());
</script>

<Section title={t('admin.maintenance.title')}>
	<p class="hint">{t('admin.maintenance.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if current}
		<p aria-live="polite" data-testid="maintenance-status">{statusLine(current)}</p>
		{#if current.forced}<p class="hint">{t('admin.maintenance.forced')}</p>{/if}
		{#if current.active && current.writesInFlight > 0}
			<p class="hint">{t('admin.maintenance.inFlight', { count: current.writesInFlight })}</p>
		{/if}
		<form
			onsubmit={(e) => {
				e.preventDefault();
				if (problem === '')
					void send(
						startChange({ message, until }),
						current?.active ? t('admin.maintenance.updated') : t('admin.maintenance.started')
					);
			}}
		>
			<Field
				label={t('admin.maintenance.message')}
				multiline
				bind:value={message}
				hint={t('admin.maintenance.messageHint', { count: messageLength(message), max: MAX_MESSAGE })}
				error={messageLength(message) > MAX_MESSAGE ? problem : undefined}
			/>
			<Field
				label={t('admin.maintenance.until')}
				type="datetime-local"
				bind:value={until}
				hint={t('admin.maintenance.untilHint')}
				error={messageLength(message) <= MAX_MESSAGE && problem !== '' ? problem : undefined}
			/>
			<div class="actions">
				<Button type="submit" disabled={busy || problem !== ''}>
					{current.active ? t('admin.maintenance.save') : t('admin.maintenance.start')}
				</Button>
				{#if current.active && !current.forced}
					<Button
						type="button"
						variant="plain"
						disabled={busy}
						onclick={() => void send({ active: false }, t('admin.maintenance.ended'))}
					>
						{t('admin.maintenance.end')}
					</Button>
				{/if}
				{#if current.active}
					<Button type="button" variant="plain" disabled={busy} onclick={() => void load()}>
						{t('admin.maintenance.refresh')}
					</Button>
				{/if}
			</div>
		</form>
		{#if notice}<p role="status" class="hint">{notice}</p>{/if}
	{/if}
</Section>

<style>
	form {
		display: grid;
		gap: var(--space-3);
		max-width: 40rem;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.error {
		color: var(--readable-bad);
	}
</style>
