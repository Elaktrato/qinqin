<script lang="ts">
	import { onMount } from 'svelte';
	import { ApiError } from '#lib/api/client.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		adminCreateProvider,
		adminDeleteProvider,
		adminListProviders,
		adminUpdateProvider,
		type AdminProvider,
		type AdminProviders
	} from '#lib/api/oidc.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Chip, Field, Section } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';
	import ReauthFields from './ReauthFields.svelte';
	import { reauthBody, reauthError, reauthNeedsCode } from './reauth';
	import { availabilityKey, blankDraft, draftOf, providerCreate, providerReauthNeeded, providerUpdate, type ProviderDraft } from './signInAdminView';
	const app = useApp();

	// Settings, Admin, Sign-in (#337): OpenID Connect providers. Each needs an
	// app registration at the provider with the callback URL shown here.
	// Creating and deleting a provider, and turning on what opens a way in,
	// ask for the administrator's own password (and code).

	type Mode = { kind: 'none' } | { kind: 'add' } | { kind: 'edit'; p: AdminProvider } | { kind: 'delete'; p: AdminProvider };
	let list = $state<AdminProviders | null>(null);
	let mode = $state<Mode>({ kind: 'none' });
	let draft = $state<ProviderDraft>(blankDraft());
	let password = $state('');
	let code = $state('');
	let passkey = $state('');
	let sawCodeInvalid = $state(false);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);

	const needsCode = $derived(reauthNeedsCode(app.auth.user?.mfa, sawCodeInvalid));
	const unavailable = $derived(list ? availabilityKey(list) : null);
	const askReauth = $derived(
		mode.kind === 'add' || mode.kind === 'delete' || (mode.kind === 'edit' && providerReauthNeeded(mode.p, providerUpdate(mode.p, draft)))
	);

	async function load() {
		try {
			list = await adminListProviders();
		} catch (err) {
			error = errorText(err, t('admin.signin.loadFailed'));
		}
	}
	onMount(load);

	function open(next: Mode) {
		mode = next;
		draft = next.kind === 'edit' ? draftOf(next.p) : blankDraft();
		password = code = error = notice = '';
	}

	async function act(fn: () => Promise<void>, done: string) {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await fn();
			mode = { kind: 'none' };
			notice = done;
			await load();
		} catch (err) {
			const c = err instanceof ApiError ? err.code : undefined;
			if (c === 'code_invalid') sawCodeInvalid = true;
			error = c && ['wrong_password', 'password_required', 'code_invalid', 'rate_limited', 'confirmation_invalid'].includes(c) ? reauthError(c) : errorText(err, t('admin.signin.saveFailed'));
		} finally {
			busy = false;
			passkey = ''; // a confirmation is spent by the attempt
		}
	}

	function submit(event: SubmitEvent) {
		event.preventDefault();
		const reauth = askReauth ? reauthBody(password, needsCode, code, passkey) : {};
		const m = mode;
		if (m.kind === 'add') void act(async () => void (await adminCreateProvider({ ...providerCreate(draft), ...reauth })), t('admin.signin.added'));
		else if (m.kind === 'edit') void act(async () => void (await adminUpdateProvider(m.p.id, { ...providerUpdate(m.p, draft), ...reauth })), t('admin.signin.saved'));
		else if (m.kind === 'delete') void act(() => adminDeleteProvider(m.p.id, reauthBody(password, needsCode, code, passkey)), t('admin.signin.deleted'));
	}
</script>

<Section title={t('admin.signin.title')}>
	<p>{t('admin.signin.intro')}</p>
	{#if unavailable}
		<p class="warn" role="status">{t(unavailable)}</p>
	{/if}
	{#if list?.callbackUrl}
		<p>{t('admin.signin.callback')}</p>
		<p><code class="url">{list.callbackUrl}</code></p>
	{/if}
	{#if list && !list.secretsAvailable}
		<p class="hint">{t('admin.signin.noSecret')}</p>
	{/if}
	<details class="help">
		<summary>{t('admin.signin.help.title')}</summary>
		<ul>
			<li>{t('admin.signin.help.keycloak')}</li>
			<li>{t('admin.signin.help.authentik')}</li>
			<li>{t('admin.signin.help.authelia')}</li>
			<li>{t('admin.signin.help.google')}</li>
			<li>{t('admin.signin.help.microsoft')}</li>
			<li>{t('admin.signin.help.private')}</li>
		</ul>
	</details>

	{#if list}
		{#if list.providers.length === 0}
			<p class="hint">{t('admin.signin.none')}</p>
		{:else}
			<ul class="providers">
				{#each list.providers as p (p.id)}
					<li>
						<div class="what">
							<strong>{p.name}</strong>
							<span class="hint">{p.issuer}</span>
							<span class="chips">
								<Chip>{p.enabled ? t('admin.signin.enabled') : t('admin.signin.disabled')}</Chip>
								{#if p.allowSignup}<Chip>{t('admin.signin.signupOn')}</Chip>{/if}
								{#if p.trustMfa}<Chip>{t('admin.signin.trustOn')}</Chip>{/if}
								{#if p.secret === 'undecryptable'}<Chip>{t('admin.signin.secretUnreadable')}</Chip>{/if}
							</span>
							{#if p.links > 0}<span class="hint">{t('admin.signin.links', { count: p.links })}</span>{/if}
							{#if p.onlyMethod > 0}
								<span class="hint">{t('admin.signin.onlyMethod', { count: p.onlyMethod })}</span>
							{/if}
						</div>
						{#if mode.kind === 'none'}
							<div class="actions">
								<Button variant="plain" onclick={() => open({ kind: 'edit', p })} aria-label={t('admin.signin.editOf', { provider: p.name })}
									>{t('admin.signin.edit')}</Button
								>
								<Button
									variant="plain"
									tone="danger"
									disabled={p.links > 0}
									onclick={() => open({ kind: 'delete', p })}
									aria-label={t('admin.signin.deleteOf', { provider: p.name })}>{t('common.action.delete')}</Button
								>
							</div>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
		{#if notice}<p class="hint" role="status">{notice}</p>{/if}
		{#if error && mode.kind === 'none'}<p class="error" role="alert">{error}</p>{/if}

		{#if mode.kind === 'none'}
			<Button onclick={() => open({ kind: 'add' })}>{t('admin.signin.add')}</Button>
		{:else}
			<form class="stack" onsubmit={submit}>
				{#if mode.kind === 'delete'}
					<p>{t('admin.signin.deleteConfirm', { provider: mode.p.name })}</p>
				{:else}
					<Field label={t('admin.signin.field.name')} hint={t('admin.signin.field.nameHint')} maxlength={64} bind:value={draft.name} required />
					{#if mode.kind === 'add'}
						<Field
							label={t('admin.signin.field.slug')}
							hint={t('admin.signin.field.slugHint')}
							maxlength={32}
							autocapitalize="off"
							spellcheck="false"
							bind:value={draft.slug}
							required
						/>
						<Field
							label={t('admin.signin.field.issuer')}
							hint={t('admin.signin.field.issuerHint')}
							type="url"
							spellcheck="false"
							bind:value={draft.issuer}
							required
						/>
					{:else}
						<p class="hint">{t('admin.signin.field.issuerFixed', { issuer: mode.p.issuer })}</p>
					{/if}
					<Field label={t('admin.signin.field.clientId')} spellcheck="false" autocapitalize="off" bind:value={draft.clientId} required />
					<Field
						label={t('admin.signin.field.clientSecret')}
						hint={mode.kind === 'edit' && mode.p.secret !== 'none' ? t('admin.signin.field.secretKeep') : t('admin.signin.field.secretHint')}
						type="password"
						autocomplete="off"
						bind:value={draft.clientSecret}
					/>
					{#if mode.kind === 'edit' && mode.p.secret !== 'none'}
						<label class="check">
							<input type="checkbox" bind:checked={draft.removeSecret} />
							<span>{t('admin.signin.field.removeSecret')}</span>
						</label>
					{/if}
					<Field label={t('admin.signin.field.scopes')} hint={t('admin.signin.field.scopesHint')} spellcheck="false" bind:value={draft.scopes} />
					<label class="check">
						<input type="checkbox" bind:checked={draft.enabled} />
						<span>{t('admin.signin.field.enabled')}</span>
					</label>
					<label class="check">
						<input type="checkbox" bind:checked={draft.allowSignup} />
						<span>{t('admin.signin.field.allowSignup')}</span>
					</label>
					<p class="hint">{t('admin.signin.field.allowSignupHint')}</p>
					<label class="check">
						<input type="checkbox" bind:checked={draft.trustMfa} />
						<span>{t('admin.signin.field.trustMfa')}</span>
					</label>
					<p class="hint">{t('admin.signin.field.trustMfaHint')}</p>
				{/if}
				{#if askReauth}
					<ReauthFields bind:password bind:code bind:passkey {needsCode} />
				{/if}
				{#if error}<p class="error" role="alert">{error}</p>{/if}
				<div class="actions">
					<Button type="submit" variant="primary" tone={mode.kind === 'delete' ? 'danger' : 'default'} {busy} disabled={busy}>
						{mode.kind === 'delete' ? t('common.action.delete') : busy ? t('common.state.saving') : t('common.action.save')}
					</Button>
					<Button onclick={() => open({ kind: 'none' })} disabled={busy}>{t('common.action.cancel')}</Button>
				</div>
			</form>
		{/if}
	{/if}
</Section>

<style>
	.providers {
		list-style: none;
		padding: 0;
		margin: 0;
		display: grid;
		gap: var(--space-3);
	}
	.providers li {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-2);
	}
	.what {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.chips,
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.url {
		overflow-wrap: anywhere;
		user-select: all;
	}
	.check {
		display: flex;
		gap: var(--space-2);
		align-items: center;
		min-height: 44px;
	}
	.help ul {
		padding-inline-start: var(--space-4);
	}
	.warn,
	.error {
		color: var(--readable-bad);
	}
</style>
