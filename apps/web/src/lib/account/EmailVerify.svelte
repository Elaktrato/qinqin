<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { onDestroy, onMount } from 'svelte';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { resendEmailCode, verifyEmailCode } from '#lib/api/mfa.ts';
	import type { EmailChange } from '#lib/api/account.ts';
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { Button } from '#lib/ui/index.ts';
	import { codeFailure, otpAttrs, otpComplete, resendText, reconcileOtp } from './otpInput';

	// Confirms a self-entered address with the six-digit code the server mailed
	// to it. 403 code_invalid / challenge_expired: this is a signed-in route.
	let {
		address,
		resendAfter = 60,
		onverified,
		verify = verifyEmailCode,
		resend: resendCode = resendEmailCode,
		submitLabel = t('account.verify.confirmAddress')
	}: {
		address: string;
		resendAfter?: number;
		/** The verify answer; `emailChange` is the pending change of a confirmed address after this code (#378). */
		onverified: (result?: { emailChange?: EmailChange | null }) => void;
		verify?: (code: string) => Promise<unknown>;
		resend?: () => Promise<{ resendAfter?: number }>;
		submitLabel?: string;
	} = $props();

	const attrs = otpAttrs('email');
	let code = $state('');
	let error = $state('');
	let busy = $state(false);
	let left = $state(0);
	let live = $state('');
	let timer: ReturnType<typeof setInterval> | undefined;

	function countdown(seconds: number) {
		clearInterval(timer);
		left = seconds;
		timer = setInterval(() => {
			left = Math.max(0, left - 1);
			if (left === 0) clearInterval(timer);
		}, 1000);
	}
	onMount(() => {
		// A code was just mailed when this opens.
		countdown(resendAfter);
		live = t('account.verify.codeSent', { address });
	});
	onDestroy(() => clearInterval(timer));

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !otpComplete(code, 'email')) return;
		busy = true;
		error = '';
		try {
			const res = await verify(code);
			onverified((res ?? undefined) as { emailChange?: EmailChange | null } | undefined);
		} catch (err) {
			error = codeFailure(apiErrorBody(err), t('account.verify.checkFailed')).text;
		} finally {
			busy = false;
		}
	}

	async function resend() {
		if (busy || left > 0) return;
		busy = true;
		error = '';
		try {
			const res = await resendCode();
			countdown(res.resendAfter ?? 60);
			live = t('account.verify.newCodeSent', { address });
		} catch (err) {
			error = errorText(err, t('account.verify.resendFailed'));
		} finally {
			busy = false;
		}
	}
</script>

<form onsubmit={submit} class="verify">
	<p>
		<Msg key="account.verify.intro" args={{ address }}>{#snippet strong(text: string)}<strong>{text}</strong>{/snippet}</Msg>
	</p>
	<label>
		{attrs.label}
		<input
			name="verify-code"
			inputmode={attrs.inputmode}
			autocomplete={attrs.autocomplete}
			maxlength={attrs.maxlength}
			value={code}
			oninput={(e) => (code = reconcileOtp(e.currentTarget, 'email', (e as unknown as InputEvent).isComposing))}
			oncompositionend={(e) => (code = reconcileOtp(e.currentTarget, 'email', false))}
			required
		/>
	</label>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<Button type="submit" variant="primary" busy={busy} disabled={!otpComplete(code, 'email')}
		>{submitLabel}</Button
	>
	<p class="hint">
		{resendText(left)}
		<Button variant="plain" disabled={busy || left > 0} onclick={resend}>{t('account.verify.sendNew')}</Button>
	</p>
	<p class="sr-only" aria-live="polite">{live}</p>
</form>

<style>
	form {
		display: grid;
		gap: var(--space-4);
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
	}
	.error {
		margin: 0;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
	}
</style>
