<script lang="ts">
	// A group's invite links, for its group admins (#313): make one (uses, an expiry of 1 to 90 days: a group
	// invite always expires, a note), show it once, list and revoke. The register link appears only when the
	// server administrator lets the group's invites create accounts.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { createGroupInvite, groupInvites, revokeGroupInvite } from '#lib/api/groups.ts';
	import type { InviteDto } from '#lib/api/adminSettings.ts';
	import { inviteLink, invitePayload, inviteRows } from '#lib/admin/invitesView.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Chip, Field, IconButton, Section, Select } from '#lib/ui/index.ts';
	import { GROUP_INVITE_DAYS } from './rules';

	let { groupId }: { groupId: number } = $props();

	let invites = $state<InviteDto[]>([]);
	let loaded = $state(false);
	let error = $state('');
	let busy = $state(false);
	let maxUses = $state(1);
	let expiry = $state('7');
	let note = $state('');
	// Shown once, in full; closing forgets them.
	let created = $state<{ join: string; register: string | null } | null>(null);
	let copied = $state('');

	const rows = $derived(inviteRows(invites));

	async function load(): Promise<void> {
		try {
			invites = await groupInvites(groupId);
			error = '';
		} catch (err) {
			error = errorText(err, t('admin.invites.error.load'));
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
			const p = invitePayload(Number(maxUses), Number(expiry), note);
			const out = await createGroupInvite(groupId, { maxUses: p.maxUses, expiresInDays: Number(expiry), note: p.note });
			created = {
				join: inviteLink(location.origin, out.joinPath),
				register: out.registerPath ? inviteLink(location.origin, out.registerPath) : null
			};
			copied = '';
			note = '';
			await load();
		} catch (err) {
			error = errorText(err, t('admin.invites.error.create'));
		} finally {
			busy = false;
		}
	}

	async function revoke(id: number): Promise<void> {
		if (busy) return;
		busy = true;
		try {
			await revokeGroupInvite(groupId, id);
			await load();
		} catch (err) {
			error = errorText(err, t('admin.invites.error.revoke'));
		} finally {
			busy = false;
		}
	}

	async function copy(which: 'join' | 'register', text: string): Promise<void> {
		try {
			await navigator.clipboard.writeText(text);
			copied = which;
		} catch {
			error = t('admin.invites.error.copy');
		}
	}
</script>

<Section title={t('groups.invites.title')} level={2}>
	<p class="muted">{t('groups.invites.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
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
			options={GROUP_INVITE_DAYS.map((d) => ({ value: String(d), label: t('admin.invites.expiry.days', { count: d }) }))}
		/>
		<Field label={t('admin.invites.note')} bind:value={note} maxlength={100} autocomplete="off" />
		<Button type="submit" variant="primary" disabled={busy}>{t('admin.invites.create')}</Button>
	</form>

	{#if created}
		<div class="link" role="group" aria-label={t('admin.invites.newLink')}>
			<p>{t('admin.invites.shownOnce')}</p>
			<Field label={t('groups.invites.joinLink')} readonly value={created.join} onfocus={(e) => e.currentTarget.select()} />
			<div class="actions">
				<IconButton icon="copy" label={t('groups.invites.copyJoin')} onclick={() => copy('join', created!.join)} />
				<span role="status">{copied === 'join' ? t('common.action.copied') : ''}</span>
			</div>
			{#if created.register}
				<Field label={t('groups.invites.registerLink')} readonly value={created.register} onfocus={(e) => e.currentTarget.select()} />
				<div class="actions">
					<IconButton icon="copy" label={t('groups.invites.copyRegister')} onclick={() => copy('register', created!.register!)} />
					<span role="status">{copied === 'register' ? t('common.action.copied') : ''}</span>
				</div>
			{:else}
				<p class="muted">{t('groups.invites.noNewAccounts')}</p>
			{/if}
			<div class="actions">
				<Button onclick={() => (created = null)}>{t('admin.invites.close')}</Button>
			</div>
		</div>
	{/if}

	{#if loaded && rows.length > 0}
		<ul class="rows" aria-label={t('groups.invites.title')}>
			{#each rows as row (row.id)}
				<li>
					<span class="note">{row.note}</span>
					<Chip>{row.state}</Chip>
					<span class="muted">{row.uses} · {row.expires}</span>
					{#if row.canRevoke}
						<Button disabled={busy} aria-label={t('admin.invites.revokeNamed', { note: row.note })} onclick={() => revoke(row.id)}
							>{t('admin.invites.revoke')}</Button
						>
					{/if}
				</li>
			{/each}
		</ul>
	{:else if loaded}
		<p class="muted">{t('admin.invites.none')}</p>
	{/if}
</Section>

<style>
	.stack {
		display: grid;
		gap: var(--space-3);
		max-width: 22rem;
		margin-bottom: var(--space-4);
	}

	.link {
		display: grid;
		gap: var(--space-2);
		margin-bottom: var(--space-4);
	}

	.link p {
		margin: 0;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}

	.rows {
		list-style: none;
		margin: 0;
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

	.note {
		overflow-wrap: anywhere;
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
