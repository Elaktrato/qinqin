<script lang="ts">
	// Approve or deny one waiting sign-up (#321): approval may add the new account to groups; either may send an
	// optional message with the decision mail (never stored). Says when no mail can go out, and why.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { approveRegistration, denyRegistration, type RegistrationRequest } from '#lib/api/registrations.ts';
	import type { AdminGroup } from '#lib/api/groups.ts';
	import { t } from '#lib/i18n/index.ts';
	import { ActionPair, Button, Field, Sheet, SwitchRow } from '#lib/ui/index.ts';
	import { MAX_MESSAGE, noMailReason, preselectedGroups, preselectedWhy } from './registrationsView';

	let {
		kind,
		request,
		groups,
		mailConfigured,
		onclose
	}: {
		kind: 'approve' | 'deny';
		request: RegistrationRequest;
		groups: readonly AdminGroup[];
		mailConfigured: boolean;
		onclose: (decided: { notified: boolean } | null) => void;
	} = $props();

	let message = $state('');
	// svelte-ignore state_referenced_locally (the pre-selection is read once, when the dialog opens)
	let picked = $state<number[]>(
		preselectedGroups(
			request,
			groups.map((g) => g.id)
		)
	);
	let busy = $state(false);
	let error = $state('');
	let closed = false;
	let open = $state(true);
	const noMail = $derived(noMailReason(request, mailConfigured));
	const approving = $derived(kind === 'approve');
	const title = $derived(
		approving
			? t('admin.signups.approveTitle', { username: request.username })
			: t('admin.signups.denyTitle', { username: request.username })
	);

	function finish(decided: { notified: boolean } | null): void {
		if (closed) return;
		closed = true;
		onclose(decided);
	}

	function toggle(id: number, on: boolean): void {
		picked = on ? [...picked.filter((g) => g !== id), id] : picked.filter((g) => g !== id);
	}

	async function submit(event?: Event): Promise<void> {
		event?.preventDefault();
		if (busy) return;
		busy = true;
		error = '';
		try {
			const text = noMail ? '' : message.trim();
			const out = approving
				? await approveRegistration(request.id, { groupIds: picked, message: text })
				: await denyRegistration(request.id, text);
			finish({ notified: out.notified });
		} catch (err) {
			error = errorText(err, approving ? t('admin.signups.error.approve') : t('admin.signups.error.deny'));
			busy = false;
		}
	}
</script>

<Sheet bind:open label={title} {title} onclose={() => !busy && finish(null)}>
	<form class="stack" onsubmit={submit}>
		<p class="muted">
			{#if !approving}
				{t('admin.signups.denyWhat')}
			{:else if request.provider}
				{t('admin.signups.approveWhatProvider', { provider: request.provider.name })}
			{:else}
				{t('admin.signups.approveWhat')}
			{/if}
		</p>
		{#if approving && request.provider && request.providerAdmin}
			<p class="muted" role="note">{t('admin.signups.providerAdmin', { provider: request.provider.name })}</p>
		{/if}
		{#if approving && groups.length > 0}
			<div class="groups" role="group" aria-label={t('admin.signups.groups')}>
				{#each groups as g (g.id)}
					<SwitchRow
						label={g.name}
						sub={preselectedWhy(request, g.id) || undefined}
						checked={picked.includes(g.id)}
						onchange={(on) => toggle(g.id, on)}
					/>
				{/each}
			</div>
		{/if}
		{#if noMail}
			<p class="muted">{noMail}</p>
		{:else}
			<Field
				label={t('admin.signups.message')}
				hint={t('admin.signups.messageHint')}
				multiline
				maxlength={MAX_MESSAGE}
				bind:value={message}
			/>
		{/if}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		{#if approving}
			<Button type="submit" variant="primary" wide {busy}>{t('admin.signups.approve')}</Button>
			<Button variant="plain" tone="muted" wide disabled={busy} onclick={() => finish(null)}>
				{t('common.action.cancel')}
			</Button>
		{:else}
			<ActionPair
				quiet={{ label: t('common.action.cancel'), onclick: () => finish(null), disabled: busy }}
				danger={{ label: t('admin.signups.deny'), onclick: () => void submit(), disabled: busy }}
			/>
		{/if}
	</form>
</Sheet>

<style>
	.stack {
		display: grid;
		gap: var(--space-3);
	}

	.stack p {
		margin: 0;
	}

	.groups {
		display: grid;
	}

	.muted {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
