<script lang="ts">
	import { serverHost } from '#lib/api/origin.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { onMount } from 'svelte';
	import { getAuthOptions, type AuthOptions } from '#lib/api/account.ts';
	import { emailMethodOff, newRecoveryCodes, totpDisable } from '#lib/api/mfa.ts';
	import { t } from '#lib/i18n/index.ts';
	import { recoveryWarning, stateSentence, twoFactorChoices } from './mfaView';
	import RecoveryCodes from './RecoveryCodes.svelte';
	import TwoFactorSetup from './TwoFactorSetup.svelte';
	import PasskeyConfirm from './PasskeyConfirm.svelte';
	import { Button, Field, Row, Section } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';
	import OwnCodeField from './OwnCodeField.svelte';
	const app = useApp();

	// Settings → Account → Two-step sign-in: the two-factor state and its changes. The server's options load here
	// unless the caller passes them.
	let { options: given }: { options?: AuthOptions | null } = $props();
	let loadedOptions = $state<AuthOptions | null>(null);
	const options = $derived(given === undefined ? loadedOptions : given);
	onMount(() => {
		if (given === undefined)
			getAuthOptions().then(
				(o) => (loadedOptions = o),
				() => undefined
			);
	});

	type Action = 'none' | 'setup' | 'disable' | 'regen' | 'emailOff';
	let action = $state<Action>('none');
	let password = $state('');
	let code = $state('');
	let error = $state('');
	let busy = $state(false);
	let fresh = $state<string[] | null>(null);

	const mfa = $derived(app.auth.user?.mfa);
	const ACTION_TITLES: Partial<Record<Action, string>> = {
		disable: t('account.mfa.turnOffApp'),
		regen: t('account.mfa.makeRecovery'),
		emailOff: t('account.mfa.turnOffEmail')
	};
	const actionTitle = $derived(ACTION_TITLES[action] ?? '');
	const choices = $derived(twoFactorChoices(options));
	const warning = $derived(recoveryWarning(mfa));
	const nothingToOffer = $derived(!choices.totp && !choices.email && !mfa?.totp && !mfa?.email);

	function open(next: Action) {
		action = next;
		password = code = error = '';
	}

	async function submit(event: SubmitEvent | null, passkeyConfirmation?: string) {
		event?.preventDefault();
		if (busy) return;
		busy = true;
		error = '';
		// A passkey confirmation replaces the password and the code (#156).
		const proof = passkeyConfirmation ? { passkeyConfirmation } : { password, code };
		try {
			if (action === 'disable') await totpDisable(proof);
			else if (action === 'regen') fresh = (await newRecoveryCodes(proof)).recoveryCodes;
			else if (action === 'emailOff')
				await emailMethodOff(
					passkeyConfirmation ? { passkeyConfirmation } : { password, code: code.trim() || undefined }
				);
			action = 'none';
			await app.auth.loadMe();
		} catch (err) {
			const body = apiErrorBody(err);
			error =
				body?.error === 'wrong_password'
					? t('account.mfa.wrongPassword')
					: body?.error === 'code_invalid' || body?.error === 'code_required'
						? t('account.mfa.codeWrong')
						: errorText(err, t('account.mfa.failed'));
		} finally {
			busy = false;
		}
	}
</script>

<!-- Settings → Account → Two-step sign-in (#366, the SettingsTwoStep board): the state, the ways to confirm it's you,
     the recovery codes, and turning a way off as red text at the bottom. Every change asks for the password and the
     code (or a passkey confirmation instead); codes are shown once and never logged. -->
<p class="state">{stateSentence(mfa)}</p>
{#if warning}<p class="error" role="status">{warning}</p>{/if}
{#if nothingToOffer && options}
	<p class="hint">{choices.totpWhy} {choices.emailWhy}</p>
{/if}
{#if fresh}
	<RecoveryCodes codes={fresh} site={serverHost()} oncontinue={() => (fresh = null)} />
{:else if action === 'setup'}
	<TwoFactorSetup {options} onfinished={() => open('none')} />
{:else if action === 'disable' || action === 'regen' || action === 'emailOff'}
	<Section title={actionTitle}>
		<form onsubmit={submit} class="stack">
			<Field
				label={t('account.field.yourPassword')}
				type="password"
				autocomplete="current-password"
				bind:value={password}
				required
			/>
			{#if action !== 'emailOff'}
				<Field
					label={t('account.mfa.codeOrRecovery')}
					name="code"
					autocomplete="one-time-code"
					spellcheck="false"
					autocapitalize="off"
					bind:value={code}
					required
				/>
				<PasskeyConfirm disabled={busy} onconfirmed={(c) => submit(null, c)} />
			{:else}
				<!-- The second step turning email off asks for (#424): an authenticator or recovery code, or a code
				     mailed for this when email is the only one. -->
				<OwnCodeField disabled={busy} bind:value={code} />
				<PasskeyConfirm disabled={busy} onconfirmed={(c) => submit(null, c)} />
			{/if}
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<div class="actions">
				<Button variant="plain" tone="muted" onclick={() => open('none')}>{t('common.action.cancel')}</Button>
				<Button
					type="submit"
					variant={action === 'regen' ? 'primary' : 'plain'}
					tone={action === 'regen' ? 'default' : 'danger'}
					disabled={busy}
				>
					{actionTitle}
				</Button>
			</div>
		</form>
	</Section>
{:else}
	<Section title={t('account.mfa.ways')}>
		<Row
			label={t('account.mfa.app')}
			value={mfa?.totp ? t('settings.account.rows.on') : t('settings.account.rows.off')}
			tone={mfa?.totp ? 'good' : 'muted'}
		/>
		<Row
			label={t('account.mfa.emailCodes')}
			value={mfa?.email ? t('settings.account.rows.on') : t('settings.account.rows.off')}
			tone={mfa?.email ? 'good' : 'muted'}
		/>
		<Row
			label={t('account.passkeys.title')}
			value={String(mfa?.passkeys ?? 0)}
			href="/settings?tab=signin#passkeys"
		/>
		{#if (choices.totp || choices.email) && !mfa?.totp}
			<Row label={t('account.mfa.setUp')} onclick={() => open('setup')} />
		{:else if mfa?.totp && !mfa?.email && choices.email && app.auth.user?.emailVerified}
			<Row label={t('account.mfa.addEmail')} onclick={() => open('setup')} />
		{/if}
	</Section>
	{#if mfa?.totp || (mfa?.passkeys ?? 0) > 0}
		<Section title={t('account.mfa.recoveryTitle')}>
			<Row label={t('account.mfa.codesLeft')} value={String(mfa?.recoveryCodesLeft ?? 0)} />
			<Row
				label={t('account.mfa.newRecovery')}
				sub={t('account.mfa.newRecoverySub')}
				onclick={() => open('regen')}
			/>
			<p class="hint">{t('account.mfa.recoveryNote')}</p>
		</Section>
	{/if}
	{#if mfa?.totp || mfa?.email}
		<div class="actions end">
			{#if mfa?.totp}<Button variant="plain" tone="danger" onclick={() => open('disable')}>
					{t('account.mfa.turnOffApp')}
				</Button>{/if}
			{#if mfa?.email}<Button variant="plain" tone="danger" onclick={() => open('emailOff')}>
					{t('account.mfa.turnOffEmail')}
				</Button>{/if}
		</div>
	{/if}
{/if}

<style>
	.state {
		margin: 0;
		font-weight: var(--weight-strong);
	}
	.stack {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-2);
	}
	.end {
		justify-content: flex-end;
	}
</style>
