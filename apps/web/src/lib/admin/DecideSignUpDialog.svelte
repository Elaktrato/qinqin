<script lang="ts">
	// Approve or deny one waiting sign-up (#321): approval may add the new account to groups; either may send an
	// optional message with the decision mail (never stored). Says when no mail can go out, and why.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { approveRegistration, denyRegistration, type RegistrationRequest } from '#lib/api/registrations.ts';
	import type { AdminGroup } from '#lib/api/groups.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Dialog, Field } from '#lib/ui/index.ts';
	import { MAX_MESSAGE, noMailReason, preselectedGroups } from './registrationsView';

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
	const uid = $props.id();

	let message = $state('');
	// svelte-ignore state_referenced_locally (the pre-selection is read once, when the dialog opens)
	let picked = $state<number[]>(preselectedGroups(request, groups.map((g) => g.id)));
	let busy = $state(false);
	let error = $state('');
	let closed = false;
	const noMail = $derived(noMailReason(request, mailConfigured));
	const approving = $derived(kind === 'approve');
	const title = $derived(
		approving ? t('admin.signups.approveTitle', { username: request.username }) : t('admin.signups.denyTitle', { username: request.username })
	);

	function finish(decided: { notified: boolean } | null): void {
		if (closed) return;
		closed = true;
		onclose(decided);
	}

	function toggle(id: number, on: boolean): void {
		picked = on ? [...picked.filter((g) => g !== id), id] : picked.filter((g) => g !== id);
	}

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (busy) return;
		busy = true;
		error = '';
		try {
			const text = noMail ? '' : message.trim();
			const out =
				approving
					? await approveRegistration(request.id, { groupIds: picked, message: text })
					: await denyRegistration(request.id, text);
			finish({ notified: out.notified });
		} catch (err) {
			error = errorText(err, approving ? t('admin.signups.error.approve') : t('admin.signups.error.deny'));
			busy = false;
		}
	}
</script>

<Dialog
	open
	{title}
	describedBy="{uid}-what"
	dismissible={!busy}
	onclose={() => finish(null)}
>
	<form id="{uid}-form" class="stack" onsubmit={submit}>
		<p id="{uid}-what">{approving ? t('admin.signups.approveWhat') : t('admin.signups.denyWhat')}</p>
		{#if approving && groups.length > 0}
			<fieldset>
				<legend>{t('admin.signups.groups')}</legend>
				{#each groups as g (g.id)}
					<label class="check">
						<input
							type="checkbox"
							checked={picked.includes(g.id)}
							onchange={(e) => toggle(g.id, e.currentTarget.checked)}
						/>
						{g.name}{#if request.group?.id === g.id}<span class="muted"> · {t('admin.signups.fromInvite')}</span>{/if}
					</label>
				{/each}
			</fieldset>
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
	</form>
	{#snippet actions()}
		<Button onclick={() => finish(null)} disabled={busy}>{t('common.action.cancel')}</Button>
		<Button type="submit" form="{uid}-form" variant="primary" tone={approving ? 'default' : 'danger'} {busy}
			>{approving ? t('admin.signups.approve') : t('admin.signups.deny')}</Button
		>
	{/snippet}
</Dialog>

<style>
	.stack {
		display: grid;
		gap: var(--space-3);
	}

	.stack p {
		margin: 0;
	}

	fieldset {
		border: 0;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}

	legend {
		font-weight: var(--weight-strong);
		padding: 0;
		margin-bottom: var(--space-1);
	}

	.check {
		display: flex;
		gap: var(--space-2);
		align-items: center;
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
