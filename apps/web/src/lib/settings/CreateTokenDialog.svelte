<script lang="ts">
	import { serverOrigin } from '#lib/api/origin.ts';
	import { tick } from 'svelte';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import InlineChoice from '#lib/ui/InlineChoice.svelte';
	import Select from '#lib/ui/Select.svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { createToken } from '#lib/api/tokens.ts';
	import OwnCodeField from '#lib/account/OwnCodeField.svelte';
	import PasskeyConfirm from '#lib/account/PasskeyConfirm.svelte';
	import {
		DEFAULT_LIFETIME,
		expiryChoices,
		exampleCommand,
		scopeText,
		validateTokenForm,
		type TokenDto,
		type TokenLifetime
	} from '#lib/account/tokensView.ts';

	// "New token": the form, then a one-time view of the token. The token
	// lives in this component's state only; closing drops it (it is never
	// put in localStorage, the outbox or a cache).
	// needsCode: the user has an authenticator, so the server also asks for a
	// current code (or a recovery code) before it mints a token (#325);
	// emailCode: the account signs in with an emailed code, so it asks for one
	// mailed for this token (#424).
	let {
		workspaces,
		lifetime = DEFAULT_LIFETIME,
		needsCode = false,
		emailCode = false,
		oncreated,
		onclose
	}: {
		workspaces: { id: number; name: string }[];
		/** The server's default and longest token lifetime (#328). */
		lifetime?: TokenLifetime;
		needsCode?: boolean;
		emailCode?: boolean;
		oncreated: (t: TokenDto) => void;
		onclose: () => void;
	} = $props();

	const uid = $props.id();
	let nameInput = $state<HTMLInputElement | undefined>(undefined);
	let passwordInput = $state<HTMLInputElement | undefined>(undefined);
	let codeInput = $state<HTMLInputElement | undefined>(undefined);
	let name = $state('');
	let scopeValue = $state('read');
	const scope = $derived<'read' | 'write'>(scopeValue === 'write' ? 'write' : 'read');
	let workspace = $state('');
	// The form starts at the server's default lifetime; it is read once.
	// svelte-ignore state_referenced_locally
	let days = $state(String(lifetime.defaultDays));
	const choices = $derived(expiryChoices(lifetime));
	let password = $state('');
	let code = $state('');
	let busy = $state(false);
	let error = $state('');
	let token = $state('');
	let copied = $state(false);
	let closed = false;

	function finish(): void {
		if (closed) return;
		closed = true;
		token = '';
		password = '';
		code = '';
		onclose();
	}

	async function submit(event: SubmitEvent | null, passkeyConfirmation?: string): Promise<void> {
		event?.preventDefault();
		if (busy) return;
		error = '';
		// A passkey confirmation stands in for the password (#156).
		const form = { name, scope, days: Number(days), password: passkeyConfirmation ? '-' : password };
		const check = validateTokenForm(form, lifetime.maxDays);
		if (!check.ok) {
			error = check.message;
			await tick();
			(check.field === 'password' ? passwordInput : nameInput)?.focus();
			return;
		}
		busy = true;
		try {
			const out = await createToken({
				name: name.trim(),
				scope,
				workspaceId: workspace === '' ? null : Number(workspace),
				expiresInDays: Number(days),
				...(passkeyConfirmation
					? { passkeyConfirmation }
					: { currentPassword: password, ...(needsCode || emailCode ? { code: code.trim() } : {}) })
			});
			password = '';
			code = '';
			token = out.token;
			oncreated(out.accessToken);
		} catch (err) {
			error = errorText(err, t('settings.tokens.create.error'));
			busy = false;
			const wrongCode = ['code_invalid', 'code_required'].includes(apiErrorBody(err)?.error ?? '');
			if (wrongCode) code = '';
			await tick();
			(wrongCode && codeInput ? codeInput : passwordInput)?.focus();
		} finally {
			busy = false;
		}
	}

	async function copy(): Promise<void> {
		try {
			await navigator.clipboard.writeText(token);
			copied = true;
		} catch {
			error = t('settings.tokens.create.copyFailed');
		}
	}
</script>

<Dialog
	open
	title={token ? t('settings.tokens.created.title') : t('settings.tokens.create.title')}
	description={token ? undefined : t('settings.tokens.create.intro')}
	initialFocus="input"
	dismissible={!busy}
	onclose={finish}
>
	{#if token}
		<div class="stack">
			<div class="token">
				<Field
					label={t('settings.tokens.created.title')}
					readonly
					value={token}
					onfocus={(e) => (e.currentTarget as HTMLInputElement).select()}
				/>
				<div class="buttons">
					<IconButton icon="copy" label={t('common.action.copy')} onclick={copy} />
					<span role="status">{copied ? t('common.action.copied') : ''}</span>
				</div>
			</div>
			<p class="warn">
				<Msg key="settings.tokens.created.once">
					{#snippet strong(text: string)}<strong>{text}</strong>{/snippet}
				</Msg>
			</p>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<p>{t('settings.tokens.created.tryIt')}</p>
			<pre class="mono">{exampleCommand(serverOrigin(), token)}</pre>
		</div>
	{:else}
		<form id="{uid}-form" onsubmit={submit} class="stack">
			<Field
				label={t('settings.tokens.colName')}
				bind:element={nameInput}
				bind:value={name}
				maxlength={64}
				autocomplete="off"
			/>
			<InlineChoice
				label={t('settings.tokens.colAccess')}
				bind:value={scopeValue}
				options={[
					{ value: 'read', label: scopeText('read') },
					{ value: 'write', label: scopeText('write') }
				]}
			/>
			<Select
				label={t('settings.tokens.create.workspace')}
				bind:value={workspace}
				options={[
					{ value: '', label: t('settings.tokens.allWorkspaces') },
					...workspaces.map((ws) => ({
						value: String(ws.id),
						label: ws.name.trim() || t('settings.tokens.workspaceN', { id: ws.id })
					}))
				]}
			/>
			<Select
				label={t('settings.tokens.create.expiresAfter')}
				bind:value={days}
				options={choices.map((d) => ({
					value: String(d),
					label: t('settings.tokens.create.days', { count: d })
				}))}
			/>
			<Field
				label={t('account.field.yourPassword')}
				type="password"
				autocomplete="current-password"
				bind:element={passwordInput}
				bind:value={password}
			/>
			{#if needsCode}
				<Field
					label={t('settings.account.email.code')}
					autocomplete="one-time-code"
					spellcheck="false"
					autocapitalize="off"
					bind:element={codeInput}
					bind:value={code}
				/>
			{:else if emailCode}
				<OwnCodeField kind="email" disabled={busy} bind:element={codeInput} bind:value={code} />
			{/if}
			<PasskeyConfirm disabled={busy} onconfirmed={(c) => submit(null, c)} />
			{#if error}<p class="error" role="alert">{error}</p>{/if}
		</form>
	{/if}
	{#snippet actions()}
		{#if token}
			<Button variant="primary" onclick={finish}>{t('settings.tokens.created.done')}</Button>
		{:else}
			<Button variant="plain" tone="muted" onclick={finish} disabled={busy}>{t('common.action.cancel')}</Button>
			<Button type="submit" form="{uid}-form" variant="primary" {busy}>
				{busy ? t('settings.tokens.create.creating') : t('settings.tokens.create.submit')}
			</Button>
		{/if}
	{/snippet}
</Dialog>

<style>
	.stack {
		display: grid;
		gap: var(--space-3);
	}

	.token {
		display: grid;
		gap: var(--space-2);
	}

	.mono {
		font-family: ui-monospace, monospace;
		word-break: break-all;
		white-space: pre-wrap;
	}

	pre {
		margin: 0;
		padding: var(--space-2);
		border: 1px solid var(--hair);
		border-radius: var(--radius);
	}

	.warn,
	.error {
		margin: 0;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}

	.buttons {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}
</style>
