<script lang="ts">
	// Server admin → Sign-in providers (#337; AdminSignIn board, #367): OpenID Connect providers, and GitHub, Discord
	// and X through built-in adapters (#343: picked when adding; no issuer and no group rules). The providers as rows
	// (state, issuer, linked accounts) that open their form; "Add a provider"; the callback URL each needs at the
	// provider. Creating and deleting a provider, and turning on what opens a way in, go through the confirm sheet with
	// the administrator's re-authentication (admin-reauth.json oidcProvider); delete is red text at the end of the
	// form. The client secret is never shown, and the linked-account way is not offered while a form holds one.
	//
	// API: <SignInAdmin />
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { adminGroups, type AdminGroup } from '#lib/api/groups.ts';
	import {
		adminCreateProvider,
		adminDeleteProvider,
		adminListProviders,
		adminUpdateProvider,
		type AdminProvider,
		type AdminProviders,
		type ProviderKind
	} from '#lib/api/oidc.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, Icon, Row, SectionHeading, Select, SwitchRow } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';
	import AdminConfirmSheet from './AdminConfirmSheet.svelte';
	import ProviderGroupRules from './ProviderGroupRules.svelte';
	import { AdminConfirm, type AdminAction } from './adminConfirm.svelte.ts';
	import { adminSectionHref } from './sections';
	import {
		PROVIDER_KINDS,
		adapterScopes,
		availabilityKey,
		blankDraft,
		draftOf,
		incompleteRule,
		providerCreate,
		providerReauthNeeded,
		providerUpdate,
		withKind,
		type ProviderDraft
	} from './signInAdminView';

	const app = useApp();
	const confirm = new AdminConfirm({ here: () => adminSectionHref('signin'), mfa: () => app.auth.user?.mfa });

	type Mode = { kind: 'none' } | { kind: 'add' } | { kind: 'edit'; p: AdminProvider };
	let list = $state<AdminProviders | null>(null);
	let groups = $state<AdminGroup[]>([]);
	let groupsFailed = $state(false);
	let mode = $state<Mode>({ kind: 'none' });
	let draft = $state<ProviderDraft>(blankDraft());
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);

	const unavailable = $derived(list ? availabilityKey(list) : null);
	const kindOptions = $derived(PROVIDER_KINDS.map((k) => ({ value: k.kind, label: t(k.label) })));
	const fixedScopes = $derived(adapterScopes(draft.kind));

	async function load() {
		try {
			[list, groups] = await Promise.all([
				adminListProviders(),
				adminGroups().catch(() => {
					groupsFailed = true;
					return [];
				})
			]);
		} catch (err) {
			error = errorText(err, t('admin.signin.loadFailed'));
		}
	}

	onMount(() => {
		void load().then(() => confirm.resume(deleteAction));
	});

	function open(next: Mode) {
		mode = next;
		draft = next.kind === 'edit' ? draftOf(next.p) : blankDraft();
		error = notice = '';
	}

	function done(text: string): void {
		mode = { kind: 'none' };
		notice = text;
		void load();
	}

	/** Deleting `id` ("delete:<provider>"), also for the way back from a linked-account sign-in. */
	function deleteAction(id: string): AdminAction | null {
		const p = list?.providers.find((x) => `delete:${x.id}` === id);
		if (!p) return null;
		return {
			id,
			title: t('admin.signin.deleteTitle', { provider: p.name }),
			text: t('admin.signin.deleteConfirm', { provider: p.name }),
			confirmLabel: t('common.action.delete'),
			reauth: true,
			failed: t('admin.signin.saveFailed'),
			run: async (proof) => {
				await adminDeleteProvider(p.id, proof ?? { currentPassword: '' });
				done(t('admin.signin.deleted'));
			}
		};
	}

	async function save(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const m = mode;
		if (busy || m.kind === 'none') return;
		if (incompleteRule(draft.rules)) {
			error = t('admin.signin.rules.pickFirst');
			return;
		}
		const run =
			m.kind === 'add'
				? async (proof: object) => void (await adminCreateProvider({ ...providerCreate(draft), ...proof }))
				: async (proof: object) =>
						void (await adminUpdateProvider(m.p.id, { ...providerUpdate(m.p, draft), ...proof }));
		const saved = m.kind === 'add' ? t('admin.signin.added') : t('admin.signin.saved');
		const needsReauth = m.kind === 'add' || providerReauthNeeded(m.p, providerUpdate(m.p, draft));
		if (needsReauth) {
			confirm.ask({
				id: m.kind === 'add' ? 'add' : `edit:${m.p.id}`,
				title:
					m.kind === 'add' ? t('admin.signin.addTitle') : t('admin.signin.saveTitle', { provider: m.p.name }),
				text: t('admin.signin.reauthText'),
				confirmLabel: t('common.action.save'),
				reauth: true,
				staysOnPage: true,
				failed: t('admin.signin.saveFailed'),
				run: async (proof) => {
					await run(proof ?? {});
					done(saved);
				}
			});
			return;
		}
		busy = true;
		error = '';
		try {
			await run({});
			done(saved);
		} catch (err) {
			error = errorText(err, t('admin.signin.saveFailed'));
		} finally {
			busy = false;
		}
	}

	function stateLine(p: AdminProvider): string {
		return [
			p.issuer,
			p.allowSignup ? t('admin.signin.signupOn') : '',
			p.trustMfa ? t('admin.signin.trustOn') : '',
			p.secret === 'undecryptable' ? t('admin.signin.secretUnreadable') : '',
			p.links > 0 ? t('admin.signin.links', { count: p.links }) : '',
			p.onlyMethod > 0 ? t('admin.signin.onlyMethod', { count: p.onlyMethod }) : ''
		]
			.filter(Boolean)
			.join(' · ');
	}
</script>

<p class="hint">{t('admin.signin.intro')}</p>
{#if unavailable}<p class="warn" role="status">{t(unavailable)}</p>{/if}
{#if list && !list.secretsAvailable}<p class="hint">{t('admin.signin.noSecret')}</p>{/if}
<p class="ok" role="status">{notice}</p>
{#if error && mode.kind === 'none'}<p class="error" role="alert">{error}</p>{/if}

{#if list}
	<section aria-labelledby="signin-providers">
		<SectionHeading text={t('admin.signin.providers')} id="signin-providers" />
		{#if list.providers.length === 0}
			<p class="hint">{t('admin.signin.none')}</p>
		{:else}
			<ul class="rows">
				{#each list.providers as p (p.id)}
					<li>
						<Row
							label={p.name}
							sub={stateLine(p)}
							value={p.enabled ? t('admin.signin.enabled') : t('admin.signin.disabled')}
							tone={p.enabled ? 'good' : 'muted'}
							onclick={() =>
								open(
									mode.kind === 'edit' && mode.p.id === p.id ? { kind: 'none' } : { kind: 'edit', p }
								)}
						/>
					</li>
				{/each}
			</ul>
		{/if}
		{#if mode.kind === 'none'}
			<Row label={t('admin.signin.add')} onclick={() => open({ kind: 'add' })}>
				{#snippet lead()}<span class="add"><Icon name="add" /></span>{/snippet}
			</Row>
		{/if}
	</section>

	{#if mode.kind !== 'none'}
		{@const editing = mode.kind === 'edit' ? mode.p : null}
		<section aria-labelledby="signin-form">
			<SectionHeading text={editing ? editing.name : t('admin.signin.new')} id="signin-form" />
			<form class="stack" onsubmit={save}>
				{#if !editing}
					<Select
						label={t('admin.signin.field.kind')}
						hint={t('admin.signin.field.kindHint')}
						options={kindOptions}
						value={draft.kind}
						onchange={(e) => (draft = withKind(draft, e.currentTarget.value as ProviderKind))}
					/>
				{/if}
				<Field
					label={t('admin.signin.field.name')}
					hint={t('admin.signin.field.nameHint')}
					maxlength={64}
					bind:value={draft.name}
					required
				/>
				{#if !editing}
					<Field
						label={t('admin.signin.field.slug')}
						hint={t('admin.signin.field.slugHint')}
						maxlength={32}
						autocapitalize="off"
						spellcheck="false"
						bind:value={draft.slug}
						required
					/>
					{#if draft.kind === 'oidc'}
						<Field
							label={t('admin.signin.field.issuer')}
							hint={t('admin.signin.field.issuerHint')}
							type="url"
							spellcheck="false"
							bind:value={draft.issuer}
							required
						/>
					{/if}
				{:else}
					<Row label={t('admin.signin.field.issuer')} sub={editing.issuer} />
				{/if}
				<Field
					label={t('admin.signin.field.clientId')}
					spellcheck="false"
					autocapitalize="off"
					bind:value={draft.clientId}
					required
				/>
				<Field
					label={t('admin.signin.field.clientSecret')}
					hint={editing && editing.secret !== 'none'
						? t('admin.signin.field.secretKeep')
						: draft.kind === 'github'
							? t('admin.signin.field.secretHintGitHub')
							: t('admin.signin.field.secretHint')}
					type="password"
					autocomplete="off"
					required={draft.kind === 'github' && (!editing || editing.secret === 'none')}
					bind:value={draft.clientSecret}
				/>
				{#if editing && editing.secret !== 'none' && draft.kind !== 'github'}
					<SwitchRow label={t('admin.signin.field.removeSecret')} bind:checked={draft.removeSecret} />
				{/if}
				<Field
					label={t('admin.signin.field.scopes')}
					hint={fixedScopes
						? t('admin.signin.field.scopesHintOAuth', { scopes: fixedScopes })
						: t('admin.signin.field.scopesHint')}
					spellcheck="false"
					bind:value={draft.scopes}
				/>
				<SwitchRow label={t('admin.signin.field.enabled')} bind:checked={draft.enabled} />
				<SwitchRow
					label={t('admin.signin.field.allowSignup')}
					sub={t('admin.signin.field.allowSignupHint')}
					bind:checked={draft.allowSignup}
				/>
				<SwitchRow
					label={t('admin.signin.field.trustMfa')}
					sub={t('admin.signin.field.trustMfaHint')}
					bind:checked={draft.trustMfa}
				/>
				{#if draft.kind === 'oidc'}
					<ProviderGroupRules
						bind:claim={draft.groupsClaim}
						bind:rules={draft.rules}
						{groups}
						{groupsFailed}
					/>
				{:else}
					<p class="hint">{t('admin.signin.oauthConfirmNote')}</p>
				{/if}
				{#if error}<p class="error" role="alert">{error}</p>{/if}
				<Button type="submit" variant="primary" wide {busy}>
					{busy ? t('common.state.saving') : t('common.action.save')}
				</Button>
				<Button variant="plain" tone="muted" wide disabled={busy} onclick={() => open({ kind: 'none' })}>
					{t('common.action.cancel')}
				</Button>
			</form>
			{#if editing}
				<div class="end">
					<Button
						variant="plain"
						tone="danger"
						disabled={editing.links > 0 || busy}
						onclick={() => {
							const a = deleteAction(`delete:${editing.id}`);
							if (a) confirm.ask(a);
						}}
						aria-label={t('admin.signin.deleteOf', { provider: editing.name })}
					>
						{t('common.action.delete')}
					</Button>
				</div>
			{/if}
		</section>
	{/if}

	<section aria-labelledby="signin-setup">
		<SectionHeading text={t('admin.signin.setup')} id="signin-setup" />
		{#if list.callbackUrl}
			<Row label={t('admin.signin.callback')} />
			<p><code class="url">{list.callbackUrl}</code></p>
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
		<details class="help">
			<summary>{t('admin.signin.help.oauthTitle')}</summary>
			<ul>
				<li>{t('admin.signin.help.github')}</li>
				<li>{t('admin.signin.help.discord')}</li>
				<li>{t('admin.signin.help.x')}</li>
			</ul>
		</details>
	</section>
{/if}

<AdminConfirmSheet {confirm} />

<style>
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
		margin-bottom: var(--space-5);
	}
	.rows {
		list-style: none;
		padding: 0;
		margin: 0;
	}
	.stack {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
		max-width: 32rem;
	}
	.end {
		display: flex;
		justify-content: flex-end;
	}
	.add {
		display: inline-flex;
		color: var(--accent);
	}
	.url {
		overflow-wrap: anywhere;
		user-select: all;
	}
	summary {
		min-height: var(--hit);
		display: flex;
		align-items: center;
		cursor: pointer;
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
	}
	.help ul {
		margin: 0;
		padding-inline-start: var(--space-4);
		font-size: var(--font-size-s);
	}
	p {
		margin: 0;
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.ok:empty {
		display: none;
	}
	.warn,
	.error {
		color: var(--readable-bad);
	}
</style>
