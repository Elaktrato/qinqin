<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { confirmCodeSend } from '#lib/api/mfa.ts';
	import { existingApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field } from '#lib/ui/index.ts';
	import { ownCodeKind, type OwnCodeKind } from './ownCode';

	// The code an own-account change asks for besides the password (ownCode.ts): an authenticator's or recovery
	// code, or, when the account signs in with an emailed code, one mailed for this change with "Email me a code"
	// (#424). Nothing when the account has no second step. The form sends `code` when it is not empty.
	let {
		value = $bindable(''),
		element = $bindable<HTMLInputElement | undefined>(undefined),
		kind: forced,
		disabled = false
	}: {
		value?: string;
		element?: HTMLInputElement | undefined;
		/** The kind, when the form knows it better than the signed-in user's state (tests). */
		kind?: OwnCodeKind;
		disabled?: boolean;
	} = $props();

	const app = existingApp();
	const kind = $derived(forced ?? ownCodeKind(app?.auth.user));
	const label = $derived(
		kind === 'email'
			? t('account.confirmCode.label')
			: kind === 'recovery'
				? t('settings.account.email.recoveryCode')
				: t('account.mfa.codeOrRecovery')
	);
	let sending = $state(false);
	let sent = $state(false);
	let error = $state('');

	async function send(): Promise<void> {
		if (sending) return;
		sending = true;
		error = '';
		try {
			await confirmCodeSend();
			sent = true;
			element?.focus();
		} catch (err) {
			error = errorText(err, t('account.confirmCode.failed'));
		} finally {
			sending = false;
		}
	}
</script>

{#if kind !== 'none'}
	<Field {label} autocomplete="one-time-code" spellcheck="false" autocapitalize="off" bind:element bind:value />
	{#if kind === 'email'}
		<div class="send">
			<Button variant="plain" busy={sending} {disabled} onclick={() => void send()}>
				{sent ? t('account.confirmCode.again') : t('account.confirmCode.send')}
			</Button>
			{#if sent}<p class="hint" role="status">{t('account.confirmCode.sent')}</p>{/if}
			{#if error}<p class="error" role="alert">{error}</p>{/if}
		</div>
	{/if}
{/if}

<style>
	.send {
		display: grid;
		gap: var(--space-1);
		justify-items: start;
	}
	.send p {
		margin: 0;
	}
</style>
