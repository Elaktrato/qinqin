<script lang="ts">
	import { serverHost } from '#lib/api/origin.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { tick } from 'svelte';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { putEmail, type AuthOptions } from '#lib/api/account.ts';
	import { confirmEmailMethod, setEmailMethod, totpConfirm, totpSetup, type TotpSetup } from '#lib/api/mfa.ts';
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { Button, Field, OtpField, PasswordField, Row } from '#lib/ui/index.ts';
	import PasskeyConfirm from './PasskeyConfirm.svelte';
	import { codeFailure, otpAttrs, otpComplete, reconcileOtp } from './otpInput';
	// The TwoStepSetup board (#368): the two ways as rows with their hint, the scan step with the QR code beside the
	// key, the code as one-time-code cells.
	import { groupSecret, twoFactorChoices } from './mfaView';
	import EmailVerify from './EmailVerify.svelte';
	import QrCode from './QrCode.svelte';
	import RecoveryCodes from './RecoveryCodes.svelte';
	import { useApp } from '#lib/context/context.ts';
	import OwnCodeField from './OwnCodeField.svelte';
	import { ownCodeKind } from './ownCode';
	const app = useApp();

	// One component for the forced enrolment page and for Settings, Account.
	// `forced`: the session is an enrolment session: no password is asked (the
	// server skips it there) and finishing makes the session a full one.
	let {
		options,
		forced = false,
		site = serverHost(),
		onfinished
	}: { options: AuthOptions | null; forced?: boolean; site?: string; onfinished: () => void } = $props();

	type Step = 'choose' | 'password' | 'scan' | 'codes' | 'email';
	let step = $state<Step>('choose');
	let heading: HTMLElement | undefined = $state();
	let password = $state('');
	// An account whose second step is a passkey also gives a recovery code (or confirms with the passkey, #156).
	let recoveryCode = $state('');
	let setup = $state<TotpSetup | null>(null);
	let code = $state('');
	let recovery = $state<string[]>([]);
	let error = $state('');
	let busy = $state(false);
	let copied = $state(false);

	// email path
	let emailDraft = $state('');
	let verifying = $state(false);
	let confirming = $state(false);
	let verifyAddress = $state('');

	const choices = $derived(twoFactorChoices(options));
	const attrs = otpAttrs('totp');
	const emailReady = $derived(app.auth.user?.email && app.auth.user.emailVerified);
	const askRecovery = $derived((app.auth.user?.mfa?.passkeys ?? 0) > 0 && !app.auth.user?.mfa?.totp);
	// An account that signs in with an emailed code confirms with one mailed for the setup (#424).
	const emailCode = $derived(!forced && ownCodeKind(app.auth.user) === 'email');

	async function go(next: Step) {
		step = next;
		error = '';
		await tick();
		heading?.focus();
	}

	function fail(err: unknown, fallback: string) {
		const body = apiErrorBody(err);
		if (body?.error === 'wrong_password') return t('account.mfa.wrongPassword');
		if (body?.error === 'code_invalid') return codeFailure(body, fallback).text;
		return errorText(err, fallback);
	}

	async function startTotp(event?: SubmitEvent | null, passkeyConfirmation?: string) {
		event?.preventDefault();
		if (busy) return;
		busy = true;
		error = '';
		const proof = passkeyConfirmation
			? { passkeyConfirmation }
			: { password, ...(askRecovery || emailCode ? { code: recoveryCode.trim() } : {}) };
		try {
			setup = await totpSetup(forced ? {} : proof);
			password = recoveryCode = '';
			code = '';
			await go('scan');
		} catch (err) {
			error = fail(err, t('account.setup.startFailed'));
		} finally {
			busy = false;
		}
	}

	async function confirm(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !otpComplete(code, 'totp')) return;
		busy = true;
		error = '';
		try {
			recovery = (await totpConfirm(code)).recoveryCodes;
			setup = null;
			await go('codes');
		} catch (err) {
			const body = apiErrorBody(err);
			error =
				body?.error === 'setup_expired'
					? t('account.setup.expired')
					: fail(err, t('account.verify.checkFailed'));
			if (body?.error === 'setup_expired') await go('choose');
		} finally {
			busy = false;
		}
	}

	async function copySecret() {
		try {
			await navigator.clipboard.writeText(setup?.secret ?? '');
			copied = true;
		} catch {
			error = t('account.setup.copyFailed');
		}
	}

	async function finish() {
		await app.auth.loadMe();
		onfinished();
	}

	async function saveEmail(event: SubmitEvent) {
		event.preventDefault();
		if (busy) return;
		busy = true;
		error = '';
		try {
			const res = await putEmail(emailDraft.trim(), forced ? undefined : password);
			password = '';
			verifyAddress = emailDraft.trim();
			if (res.verification === 'sent') verifying = true;
			else error = t('account.setup.noMail');
			await app.auth.loadMe();
		} catch (err) {
			error = fail(err, t('account.setup.saveEmailFailed'));
		} finally {
			busy = false;
		}
	}

	// Adding emailed codes beside an authenticator or a passkey asks for that step too (#424 review).
	const emailOnCode = $derived(!forced && ownCodeKind(app.auth.user) !== 'none');

	async function enableEmail(event?: SubmitEvent | null, passkeyConfirmation?: string) {
		event?.preventDefault();
		if (busy) return;
		busy = true;
		error = '';
		const proof = forced
			? undefined
			: passkeyConfirmation
				? { passkeyConfirmation }
				: { password, ...(emailOnCode ? { code: recoveryCode.trim() } : {}) };
		try {
			const res = await setEmailMethod(true, proof);
			password = recoveryCode = '';
			// An enrolment session must first prove the mailbox with a code.
			if (res.confirm) confirming = true;
			else await finish();
		} catch (err) {
			error = fail(err, t('account.setup.emailOnFailed'));
		} finally {
			busy = false;
		}
	}
</script>

<div class="twofactor">
	{#if step === 'choose'}
		<h2 tabindex="-1" bind:this={heading}>{t('account.mfa.setUp')}</h2>
		<p class="lead">{t('account.setup.pick')}</p>
		<div class="choices">
			{#if choices.totp}
				<Row
					label={t('account.setup.app')}
					sub={t('account.setup.appHint')}
					onclick={() => (forced ? startTotp() : go('password'))}
					chevron
				/>
			{:else if choices.totpWhy}
				<p class="hint">{choices.totpWhy}</p>
			{/if}
			{#if choices.email}
				<Row
					label={t('account.setup.email')}
					sub={t('account.setup.emailHint')}
					onclick={() => go('email')}
					chevron
				/>
			{:else if options}
				<p class="hint">{choices.emailWhy}</p>
			{/if}
		</div>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	{:else if step === 'password'}
		<h2 tabindex="-1" bind:this={heading}>{t('account.setup.confirmPassword')}</h2>
		<form onsubmit={startTotp}>
			<PasswordField
				label={t('account.field.password')}
				name="password"
				autocomplete="current-password"
				bind:value={password}
				required
			/>
			{#if askRecovery}
				<Field label={t('account.otp.recoveryCode')} name="code" autocomplete="off" bind:value={recoveryCode} />
				<PasskeyConfirm disabled={busy} onconfirmed={(c) => startTotp(null, c)} />
			{:else if emailCode}
				<OwnCodeField kind="email" disabled={busy} bind:value={recoveryCode} />
			{/if}
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<Button type="submit" variant="primary" {busy} disabled={!password}>{t('common.action.continue')}</Button>
			<Button variant="plain" onclick={() => go('choose')}>{t('common.action.back')}</Button>
		</form>
	{:else if step === 'scan' && setup}
		<h2 tabindex="-1" bind:this={heading}>{t('account.setup.scanTitle')}</h2>
		<div class="scan">
			<div class="qr"><QrCode text={setup.otpauthUri} /></div>
			<div class="key">
				<p>{t('account.setup.scanStep1')}</p>
				<p>{t('account.setup.scanStep2')}</p>
				<p><code class="secret" data-testid="secret">{groupSecret(setup.secret)}</code></p>
				<Button variant="plain" onclick={copySecret}>
					{copied ? t('common.action.copied') : t('common.action.copy')}
				</Button>
			</div>
		</div>
		<form onsubmit={confirm}>
			<p class="step">{t('account.setup.scanStep3')}</p>
			<OtpField
				label={attrs.label}
				name="code"
				bind:value={code}
				clean={(el, composing) => reconcileOtp(el, 'totp', composing)}
				required
			/>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<Button type="submit" variant="primary" wide {busy} disabled={!otpComplete(code, 'totp')}>
				{t('account.setup.turnOn')}
			</Button>
		</form>
	{:else if step === 'codes'}
		<RecoveryCodes codes={recovery} {site} oncontinue={finish} />
	{:else if step === 'email'}
		<h2 tabindex="-1" bind:this={heading}>{t('account.setup.email')}</h2>
		{#if confirming}
			<EmailVerify
				address={app.auth.user?.email ?? ''}
				verify={confirmEmailMethod}
				resend={async () => (await setEmailMethod(true)) as { resendAfter?: number }}
				submitLabel={t('account.setup.turnOnEmail')}
				onverified={finish}
			/>
		{:else if emailReady}
			<p>
				<Msg key="account.setup.codesGoTo" args={{ address: app.auth.user?.email ?? '' }}>
					{#snippet strong(text: string)}<strong>{text}</strong>{/snippet}
				</Msg>
			</p>
			<form onsubmit={enableEmail}>
				{#if !forced}
					<PasswordField
						label={t('account.field.password')}
						name="password"
						autocomplete="current-password"
						bind:value={password}
						required
					/>
					{#if emailOnCode}
						<OwnCodeField disabled={busy} bind:value={recoveryCode} />
					{/if}
					<PasskeyConfirm disabled={busy} onconfirmed={(c) => enableEmail(null, c)} />
				{/if}
				{#if error}<p class="error" role="alert">{error}</p>{/if}
				<Button type="submit" variant="primary" {busy} disabled={!forced && !password}>
					{t('account.setup.turnOnEmail')}
				</Button>
				<Button variant="plain" onclick={() => go('choose')}>{t('common.action.back')}</Button>
			</form>
		{:else if verifying}
			<EmailVerify
				address={verifyAddress}
				onverified={async () => {
					verifying = false;
					await app.auth.loadMe();
				}}
			/>
		{:else}
			<p>{t('account.setup.addEmailFirst')}</p>
			<form onsubmit={saveEmail}>
				<Field
					label={t('account.setup.emailAddress')}
					type="email"
					name="email"
					autocomplete="email"
					bind:value={emailDraft}
					required
				/>
				{#if !forced}
					<PasswordField
						label={t('account.field.password')}
						name="password"
						autocomplete="current-password"
						bind:value={password}
						required
					/>
				{/if}
				{#if error}<p class="error" role="alert">{error}</p>{/if}
				<Button type="submit" variant="primary" {busy}>{t('account.setup.sendCode')}</Button>
				<Button variant="plain" onclick={() => go('choose')}>{t('common.action.back')}</Button>
			</form>
		{/if}
	{/if}
</div>

<style>
	.twofactor {
		display: grid;
		gap: var(--space-4);
	}
	.twofactor :global(form) {
		display: grid;
		gap: var(--space-4);
	}
	h2 {
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
	}
	h2:focus {
		outline: none;
	}
	.lead,
	p {
		margin: 0;
	}
	.hint,
	.step {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.scan {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-4);
		align-items: center;
	}
	.qr {
		flex: none;
		width: 8.25rem;
	}
	.key {
		flex: 1;
		min-width: 10rem;
		display: grid;
		gap: var(--space-1);
		justify-items: start;
		font-size: var(--font-size-s);
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
	.error {
		margin: 0;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
	}
	.secret {
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		letter-spacing: 0.06em;
		color: var(--text);
		word-break: break-all;
	}
</style>
