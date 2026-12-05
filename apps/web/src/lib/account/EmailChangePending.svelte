<script lang="ts">
	// The pending change of a confirmed address (#378, docs/contracts/auth/email-change.json), from library parts
	// only (#366 restyles the account screen): what it waits for, the new address's code, and cancelling it.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { cancelEmailChange, type EmailChange } from '#lib/api/account.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Notice } from '#lib/ui/index.ts';
	import EmailVerify from './EmailVerify.svelte';
	import { emailChangeSteps } from './emailChangeView';

	let {
		change,
		current,
		onchanged
	}: {
		change: EmailChange;
		/** The account's current (old) address. */
		current: string;
		/** After a step: the new state (null when the change applied or was cancelled) and a status line. */
		onchanged: (next: EmailChange | null, status: string) => void;
	} = $props();

	const steps = $derived(emailChangeSteps(change, current));
	let busy = $state(false);
	let error = $state('');

	async function cancel() {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await cancelEmailChange();
			onchanged(null, t('account.emailChange.cancelled'));
		} catch (err) {
			error = errorText(err, t('account.emailChange.cancelError'));
		} finally {
			busy = false;
		}
	}
</script>

<div class="pending">
	<Notice icon="info" title={steps.title} text={steps.old.text} />
	{#if steps.needsCode && change.newEmail}
		<EmailVerify
			address={change.newEmail}
			onverified={(res) => onchanged(res?.emailChange ?? null, res?.emailChange ? '' : t('account.emailChange.changed'))}
		/>
	{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<div>
		<Button variant="plain" tone="danger" busy={busy} onclick={cancel}>{t('account.emailChange.cancel')}</Button>
	</div>
</div>

<style>
	.pending {
		display: grid;
		gap: var(--space-4);
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
	}
</style>
