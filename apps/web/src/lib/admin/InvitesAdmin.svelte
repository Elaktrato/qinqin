<script lang="ts">
	import { serverOrigin } from '#lib/api/origin.ts';
	// Server admin → Sign-up → Invite codes (#321; AdminSignup board, #367): the invite links as rows (note, group,
	// state, uses, until) with Stop as text, then "New invite link" with its form. A new link is shown once.
	//
	// API: <InvitesAdmin />
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, IconButton, Panel, Row, SectionHeading, Select } from '#lib/ui/index.ts';
	import {
		createInvite,
		getAuthSettings,
		listInvites,
		revokeInvite,
		type InviteDto
	} from '#lib/api/adminSettings.ts';
	import {
		closedNote,
		DEFAULT_EXPIRY_DAYS,
		EXPIRY_CHOICES,
		inviteLink,
		invitePayload,
		inviteRows
	} from './invitesView';

	let invites = $state<InviteDto[]>([]);
	let closed = $state(false);
	let loaded = $state(false);
	let error = $state('');
	let busy = $state(false);

	let maxUses = $state(1);
	let expiry = $state<string>(String(DEFAULT_EXPIRY_DAYS));
	let note = $state('');
	// The link is shown once, in full; closing it forgets it.
	let created = $state<string | null>(null);
	let copied = $state(false);

	const rows = $derived(inviteRows(invites));

	const message = errorText;

	async function load(): Promise<void> {
		try {
			const [list, settings] = await Promise.all([listInvites(), getAuthSettings()]);
			invites = list;
			closed = settings.registration === 'closed';
			error = '';
		} catch (err) {
			error = message(err, t('admin.invites.error.load'));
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
			const out = await createInvite(invitePayload(Number(maxUses), Number(expiry), note));
			created = inviteLink(serverOrigin(), out.path);
			copied = false;
			note = '';
			await load();
		} catch (err) {
			error = message(err, t('admin.invites.error.create'));
		} finally {
			busy = false;
		}
	}

	async function revoke(id: number): Promise<void> {
		if (busy) return;
		busy = true;
		try {
			await revokeInvite(id);
			await load();
		} catch (err) {
			error = message(err, t('admin.invites.error.revoke'));
		} finally {
			busy = false;
		}
	}

	async function copy(): Promise<void> {
		if (!created) return;
		try {
			await navigator.clipboard.writeText(created);
			copied = true;
		} catch {
			error = t('admin.invites.error.copy');
		}
	}
</script>

<section aria-labelledby="invites-head">
	<SectionHeading text={t('admin.invites.title')} id="invites-head" />
	{#if closed}<p class="note" role="note">{closedNote()}</p>{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if loaded && rows.length > 0}
		<ul class="rows" aria-label={t('admin.invites.title')}>
			{#each rows as row (row.id)}
				<li>
					<Row
						label={row.note}
						sub={[row.group, row.state, row.uses, row.expires].filter(Boolean).join(' · ')}
					/>
					{#if row.canRevoke}
						<Button
							variant="plain"
							tone="danger"
							disabled={busy}
							aria-label={t('admin.invites.revokeNamed', { note: row.note })}
							onclick={() => revoke(row.id)}
						>
							{t('admin.invites.revoke')}
						</Button>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}

	{#if created}
		<div class="link" role="group" aria-label={t('admin.invites.newLink')}>
			<Panel raised>
				<p>{t('admin.invites.shownOnce')}</p>
				<Field
					label={t('admin.invites.link')}
					readonly
					value={created}
					onfocus={(e) => e.currentTarget.select()}
				/>
				<div class="actions">
					<IconButton icon="copy" label={t('common.action.copy')} onclick={copy} />
					<Button variant="plain" onclick={() => (created = null)}>{t('admin.invites.close')}</Button>
					<span role="status">{copied ? t('common.action.copied') : ''}</span>
				</div>
			</Panel>
		</div>
	{/if}

	<SectionHeading text={t('admin.invites.new')} level={3} />
	<form onsubmit={create} class="stack">
		<Field
			label={t('admin.invites.uses.label')}
			type="number"
			min={1}
			max={100}
			value={String(maxUses)}
			oninput={(event) => (maxUses = Number(event.currentTarget.value))}
			required
		/>
		<Select
			label={t('admin.invites.expires')}
			bind:value={expiry}
			options={EXPIRY_CHOICES.map((c) => ({ value: String(c.days), label: c.label }))}
		/>
		<Field label={t('admin.invites.note')} bind:value={note} maxlength={100} autocomplete="off" />
		<Button type="submit" disabled={busy}>{t('admin.invites.create')}</Button>
	</form>
</section>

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
	.rows > li {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		justify-items: end;
	}
	.rows > li > :global(:first-child) {
		justify-self: stretch;
	}
	.stack {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
		max-width: 28rem;
	}
	.actions {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}
	.link p {
		margin: 0 0 var(--space-2);
	}
	.note {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
	}
</style>
