<script lang="ts">
	import { serverOrigin } from '#lib/api/origin.ts';
	// A group's invite links (#313; #364 GroupManage "Invite link" and GroupInvite boards), for its group admins: make
	// one (how many uses, an expiry of 1 to 90 days — a group invite always expires — and a note), shown once in full
	// with Copy, then listed with its state, uses and expiry, and revoked as text. The register link appears only when
	// the server administrator lets the group's invites create accounts.
	//
	// API: <GroupInvites groupId />
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { createGroupInvite, groupInvites, revokeGroupInvite } from '#lib/api/groups.ts';
	import type { InviteDto } from '#lib/api/adminSettings.ts';
	import { inviteLink, invitePayload, inviteRows } from '#lib/admin/invitesView.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, IconButton, InlineChoice, Row, Section, Stepper } from '#lib/ui/index.ts';
	import { GROUP_INVITE_DAYS } from './rules';

	let { groupId }: { groupId: number } = $props();

	let invites = $state<InviteDto[]>([]);
	let loaded = $state(false);
	let error = $state('');
	let busy = $state(false);
	let maxUses = $state(10);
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
			const out = await createGroupInvite(groupId, {
				maxUses: p.maxUses,
				expiresInDays: Number(expiry),
				note: p.note
			});
			created = {
				join: inviteLink(serverOrigin(), out.joinPath),
				register: out.registerPath ? inviteLink(serverOrigin(), out.registerPath) : null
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

<p class="quiet">{t('groups.invites.intro')}</p>
{#if error}<p class="error" role="alert">{error}</p>{/if}

{#if created}
	<Section title={t('admin.invites.newLink')}>
		<p class="quiet">{t('admin.invites.shownOnce')}</p>
		<Field
			label={t('groups.invites.joinLink')}
			readonly
			value={created.join}
			onfocus={(e) => e.currentTarget.select()}
		>
			{#snippet end()}<IconButton
					icon="copy"
					label={t('groups.invites.copyJoin')}
					onclick={() => copy('join', created!.join)}
				/>{/snippet}
		</Field>
		{#if created.register}
			<Field
				label={t('groups.invites.registerLink')}
				readonly
				value={created.register}
				onfocus={(e) => e.currentTarget.select()}
			>
				{#snippet end()}<IconButton
						icon="copy"
						label={t('groups.invites.copyRegister')}
						onclick={() => copy('register', created!.register!)}
					/>{/snippet}
			</Field>
		{:else}
			<p class="quiet">{t('groups.invites.noNewAccounts')}</p>
		{/if}
		<p class="status" role="status">{copied ? t('common.action.copied') : ''}</p>
		<Button variant="plain" onclick={() => (created = null)}>{t('admin.invites.close')}</Button>
	</Section>
{/if}

<Section title={t('admin.invites.create')}>
	<form class="make" onsubmit={create}>
		<Stepper
			label={t('admin.invites.uses.label')}
			bind:value={maxUses}
			min={1}
			max={100}
			lessLabel={t('groups.invites.fewer')}
			moreLabel={t('groups.invites.more')}
		/>
		<InlineChoice
			label={t('admin.invites.expires')}
			bind:value={expiry}
			options={GROUP_INVITE_DAYS.map((d) => ({
				value: String(d),
				label: t('admin.invites.expiry.days', { count: d })
			}))}
		/>
		<Field label={t('admin.invites.note')} bind:value={note} maxlength={100} autocomplete="off" />
		<Button type="submit" variant="primary" wide {busy}>{t('admin.invites.create')}</Button>
	</form>
</Section>

{#if loaded}
	<Section title={t('groups.invites.title')}>
		{#each rows as row (row.id)}
			<Row label={row.note} sub={`${row.uses} · ${row.expires}`} value={row.state}>
				{#snippet trail()}
					{#if row.canRevoke}
						<Button
							variant="plain"
							tone="muted"
							disabled={busy}
							aria-label={t('admin.invites.revokeNamed', { note: row.note })}
							onclick={() => revoke(row.id)}
						>
							{t('admin.invites.revoke')}
						</Button>
					{/if}
				{/snippet}
			</Row>
		{:else}
			<p class="quiet">{t('admin.invites.none')}</p>
		{/each}
	</Section>
{/if}

<style>
	.make {
		display: grid;
		gap: var(--space-3);
	}
	.quiet,
	.status,
	.error {
		margin: 0;
		font-size: var(--font-size-s);
	}
	.quiet,
	.status {
		color: var(--readable-muted);
	}
	.status:empty {
		display: none;
	}
	.error {
		color: var(--readable-bad);
	}
</style>
