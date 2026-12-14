<script lang="ts">
	// Settings → Account → Ways to sign in → Email (#366, the SignInMethods board; #378): the address and its change.
	// Changing or removing it needs the password, and with a second step the code (or a passkey confirmation instead);
	// a confirmed address's change waits for the old address's link and the new one's code (EmailChangePending). The
	// section follows the server's email policy (off: nothing personal is asked).
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { getAuthOptions, getEmailChange, putEmail, type AuthOptions, type EmailChange } from '#lib/api/account.ts';
	import EmailChangePending from '#lib/account/EmailChangePending.svelte';
	import EmailVerify from '#lib/account/EmailVerify.svelte';
	import OwnCodeField from '#lib/account/OwnCodeField.svelte';
	import { ownCodeKind } from '#lib/account/ownCode.ts';
	import PasskeyConfirm from '#lib/account/PasskeyConfirm.svelte';
	import { emailSection } from '#lib/account/emailView.ts';
	import { mailAvailable } from '#lib/account/mfaView.ts';
	import { t } from '#lib/i18n/index.ts';
	import { ActionPair, Button, Field, Section } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';

	const app = useApp();
	let policy = $state<AuthOptions['emailPolicy'] | null>(null);
	let options = $state<AuthOptions | null>(null);
	let draft = $state('');
	let password = $state('');
	let code = $state('');
	let error = $state('');
	let done = $state('');
	let busy = $state(false);
	let verifying = $state(false);
	// A pending change of a confirmed address (#378): it waits for the old address's link and the new one's code.
	let change = $state<EmailChange | null>(null);
	const view = $derived(emailSection(policy, app.auth.user?.email ?? null));

	// The address is the recovery channel: a full session gives the second step too, whatever it is (#330 review):
	// an authenticator or recovery code, a recovery code when it is a passkey, or a passkey confirmation instead.
	const mfa = $derived(app.auth.user?.mfa);
	const needsCode = $derived(!!mfa?.totp || (mfa?.passkeys ?? 0) > 0);

	onMount(() => {
		getEmailChange().then(
			(s) => (change = s.emailChange),
			() => undefined
		);
		getAuthOptions().then(
			(o) => ((policy = o.emailPolicy), (options = o)),
			() => undefined
		);
	});

	async function save(next: string | null, passkeyConfirmation?: string): Promise<void> {
		if (busy) return;
		error = done = '';
		busy = true;
		try {
			const res = passkeyConfirmation
				? await putEmail(next, undefined, undefined, passkeyConfirmation)
				: await putEmail(next, password, code.trim() || undefined);
			change = res.emailChange ?? null;
			verifying = !change && res.verification === 'sent';
			done = change
				? change.newEmail === null
					? t('account.emailChange.removeStarted')
					: t('account.emailChange.started')
				: next === null
					? t('settings.account.email.removed')
					: verifying
						? t('settings.account.email.savedConfirm')
						: t('settings.account.email.saved');
			password = draft = code = '';
			await app.auth.loadMe();
		} catch (err) {
			error = errorText(err, t('settings.account.email.error'));
		} finally {
			busy = false;
		}
	}

	const address = $derived(draft.trim() === '' ? null : draft.trim());
</script>

{#if view.visible}
	<Section title={t('settings.account.rows.email')} headingId="email">
		<p class="hint">
			{#if app.auth.user?.email}{t('settings.account.email.current', { email: app.auth.user.email })}{:else}{t(
					'settings.account.email.none'
				)}{/if}
		</p>
		{#if change && app.auth.user?.email}
			<EmailChangePending
				{change}
				current={app.auth.user.email}
				onchanged={async (next, status) => {
					change = next;
					if (status) done = status;
					await app.auth.loadMe();
				}}
			/>
		{/if}
		{#if app.auth.user?.email && !app.auth.user.emailVerified && mailAvailable(options)}
			{#if verifying}
				<EmailVerify
					address={app.auth.user.email}
					onverified={async () => {
						verifying = false;
						await app.auth.loadMe();
					}}
				/>
			{:else}
				<p class="hint">
					{t('settings.account.email.unconfirmed')}
					<Button variant="plain" onclick={() => (verifying = true)}>
						{t('settings.account.email.confirm')}
					</Button>
				</p>
			{/if}
		{/if}
		<form
			class="stack"
			onsubmit={(event) => {
				event.preventDefault();
				void save(address);
			}}
		>
			<Field label={view.label} type="email" autocomplete="email" bind:value={draft} />
			<Field
				label={t('account.field.yourPassword')}
				type="password"
				autocomplete="current-password"
				bind:value={password}
				required
			/>
			{#if needsCode}
				<Field
					label={t(mfa?.totp ? 'settings.account.email.code' : 'settings.account.email.recoveryCode')}
					name="email-code"
					autocomplete="one-time-code"
					spellcheck="false"
					autocapitalize="off"
					bind:value={code}
					required
				/>
			{:else if ownCodeKind(app.auth.user) === 'email'}
				<OwnCodeField kind="email" disabled={busy} bind:value={code} />
			{/if}
			<PasskeyConfirm disabled={busy || address === null} onconfirmed={(c) => save(address, c)} />
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<p class="ok" role="status">{done}</p>
			<Button type="submit" variant="primary" wide disabled={busy || address === null}>
				{t('settings.account.email.save')}
			</Button>
			{#if view.canClear}
				<ActionPair
					danger={{
						label: t('settings.account.email.remove'),
						disabled: busy || password === '',
						onclick: () => save(null)
					}}
				/>
			{/if}
		</form>
	</Section>
{/if}

<style>
	.stack {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
	}

	.hint {
		margin: 0;
		color: var(--readable-muted);
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}

	.ok {
		margin: 0;
		min-height: 1.2em;
	}
</style>
