<script lang="ts">
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		completeProvider,
		listLinkedAccounts,
		setFirstPassword,
		startLink,
		startProviderConfirm,
		unlinkAccount,
		type LinkedAccounts,
		type ProviderProof
	} from '#lib/api/oidc.ts';
	import { t } from '#lib/i18n/index.ts';
	import { isShell } from '#lib/native/shell.ts';
	import { Button, Field, Row, Section } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';
	import { canUnlink, linkedRows, linkedSectionShown } from './linkedView';
	import { finishProviderFlow, flowStorage, goToProvider, type PendingAction } from './oidcFlow';
	import { keepAdminConfirmation, safeAdminBack } from '#lib/admin/providerReturn.ts';
	import { goto } from '$app/navigation';
	import { needsSecondStep } from './passkeysView';
	import { DEFAULT_POLICY, confirmProblem, passwordProblem, type PasswordPolicy } from './passwordRules';
	import PasswordRules from './PasswordRules.svelte';
	import { getAuthOptions } from '#lib/api/account.ts';
	import OwnCodeField from './OwnCodeField.svelte';
	import { ownCodeKind } from './ownCode';
	import PasskeyConfirm from './PasskeyConfirm.svelte';
	const app = useApp();

	// Settings, Account: linked sign-in accounts (#337). Linking and unlinking
	// re-ask the password (plus the second step), a passkey confirmation, or,
	// for an account without a password, a fresh sign-in at a linked provider.
	// That last one leaves the page: what to finish is kept for the return, and
	// the form comes back with "Confirmed with …" in place of the password.

	type Action =
		| { kind: 'none' }
		| { kind: 'link'; slug: string; name: string }
		| { kind: 'unlink'; id: number; name: string }
		| { kind: 'password' };
	let data = $state<LinkedAccounts | null>(null);
	let loadError = $state('');
	let action = $state<Action>({ kind: 'none' });
	let password = $state('');
	let code = $state('');
	let next = $state('');
	let again = $state('');
	let confirmation = $state('');
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);

	const shell = isShell();
	const rows = $derived(data ? linkedRows(data, new Date()) : []);
	const hasPassword = $derived(data?.hasPassword ?? true);
	const askCode = $derived(needsSecondStep(app.auth.user?.mfa));
	// An account that signs in with an emailed code confirms with one mailed for the change (#424).
	const emailCode = $derived(!askCode && ownCodeKind(app.auth.user) === 'email');
	const linked = $derived(data?.links.filter((l) => data?.providers.some((p) => p.slug === l.slug)) ?? []);
	// The first password follows the instance's password policy (#316).
	let policy = $state<PasswordPolicy>(DEFAULT_POLICY);
	const nextProblem = $derived(next ? passwordProblem(app.auth.user?.username ?? '', next, policy) : null);
	const againProblem = $derived(confirmProblem(next, again));

	async function load() {
		try {
			const got = await listLinkedAccounts();
			// An older server (no such route) or an odd answer: no section.
			data = got && Array.isArray(got.providers) && Array.isArray(got.links) ? got : null;
			loadError = '';
		} catch (err) {
			loadError = errorText(err, t('account.linked.failed'));
		}
	}

	onMount(() => {
		getAuthOptions().then(
			(o) => (policy = o?.passwordPolicy ?? DEFAULT_POLICY),
			() => undefined
		);
		void load().then(finishReturn);
	});

	/** Back from a provider: a link is done, a confirmation reopens the form it was for. */
	async function finishReturn() {
		const hash = location.hash;
		if (!hash.includes('oidc')) return;
		history.replaceState(history.state, '', location.pathname + location.search);
		await act(async () => {
			const out = await finishProviderFlow(hash, flowStorage(), (h, b) => completeProvider(h, b, true));
			if (!out) return;
			if (out.kind === 'error') {
				error = t(out.key);
				return;
			}
			const r = out.result;
			if (r.status === 'linked' && 'link' in r) {
				notice = t('account.linked.linkedNotice', { provider: r.link.name });
				return;
			}
			if (
				r.status === 'confirmed' &&
				'confirmation' in r &&
				out.pending?.kind === 'confirm' &&
				out.pending.then === 'admin'
			) {
				// An admin action (#367): its page reopens the confirm sheet with this confirmation.
				const p = out.pending;
				const back = safeAdminBack(p.back);
				if (
					back &&
					keepAdminConfirmation(flowStorage(), {
						back,
						action: p.action,
						provider: p.provider,
						confirmation: r.confirmation
					})
				) {
					await goto(back, { replace: true });
				}
				return;
			}
			if (r.status === 'confirmed' && 'confirmation' in r && out.pending?.kind === 'confirm') {
				confirmation = r.confirmation;
				const p = out.pending;
				if (p.then === 'password') action = { kind: 'password' };
				else if (p.then === 'link') action = { kind: 'link', slug: p.slug, name: nameOf(p.slug) };
				else if (p.then === 'unlink')
					action = {
						kind: 'unlink',
						id: p.linkId,
						name: data?.links.find((l) => l.id === p.linkId)?.name ?? ''
					};
				notice = t('account.linked.confirmedNotice');
			}
		});
	}

	function nameOf(slug: string): string {
		return data?.providers.find((p) => p.slug === slug)?.name ?? slug;
	}

	function open(nextAction: Action) {
		action = nextAction;
		password = code = next = again = error = notice = '';
		confirmation = '';
	}

	async function act(fn: () => Promise<void>) {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await fn();
			await Promise.all([load(), app.auth.loadMe()]);
		} catch (err) {
			error = errorText(err, t('account.linked.failed'));
		} finally {
			busy = false;
		}
	}

	function proof(passkeyConfirmation?: string): ProviderProof {
		const c = (askCode || emailCode) && code.trim() ? { code: code.trim() } : {};
		if (passkeyConfirmation) return { passkeyConfirmation };
		if (confirmation) return { providerConfirmation: confirmation, ...c };
		return { password, ...c };
	}

	const go = (start: () => Promise<{ url: string; binding: string; expiresAt: string }>, pending: PendingAction) =>
		goToProvider(start, pending, { storage: flowStorage(), assign: (url) => location.assign(url) });

	/** Leaves for a linked provider to confirm, then comes back to this form. */
	function confirmWith(slug: string) {
		const pending: PendingAction =
			action.kind === 'link'
				? { kind: 'confirm', then: 'link', slug: action.slug }
				: action.kind === 'unlink'
					? { kind: 'confirm', then: 'unlink', linkId: action.id }
					: { kind: 'confirm', then: 'password' };
		void act(() => go(() => startProviderConfirm(slug), pending));
	}

	function submit(event: SubmitEvent, passkeyConfirmation?: string) {
		event?.preventDefault();
		const a = action;
		if (a.kind === 'link') {
			void act(() => go(() => startLink(a.slug, proof(passkeyConfirmation)), { kind: 'link', slug: a.slug }));
		} else if (a.kind === 'unlink') {
			void act(async () => {
				await unlinkAccount(a.id, proof(passkeyConfirmation));
				action = { kind: 'none' };
				confirmation = '';
				notice = t('account.linked.unlinkedNotice', { provider: a.name });
			});
		} else if (a.kind === 'password') {
			if (nextProblem || againProblem || next !== again) return;
			void act(async () => {
				await setFirstPassword(next, proof(passkeyConfirmation));
				action = { kind: 'none' };
				confirmation = '';
				notice = t('account.linked.passwordSet');
			});
		}
	}
</script>

{#if linkedSectionShown(data) || loadError}
	<Section title={t('account.linked.title')}>
		<p class="hint">{t('account.linked.intro')}</p>
		{#if loadError}
			<p class="hint">{loadError}</p>
		{/if}
		{#if shell}
			<p class="hint">{t('account.linked.shellHint')}</p>
		{/if}
		{#if data}
			{#if !hasPassword}
				<p class="hint">{t('account.linked.noPassword')}</p>
			{/if}
			<ul class="linked">
				{#each rows as row (row.slug)}
					<li>
						<Row label={row.name} sub={row.detail}>
							{#snippet trail()}
								{#if !shell && action.kind === 'none'}
									{#if row.link}
										<Button
											variant="plain"
											tone="danger"
											disabled={busy || !data || !canUnlink(data)}
											onclick={() =>
												row.link && open({ kind: 'unlink', id: row.link.id, name: row.name })}
											aria-label={t('account.linked.unlinkOf', { provider: row.name })}
										>
											{t('account.linked.unlink')}
										</Button>
									{:else if row.canLink && data?.available}
										<Button
											variant="plain"
											disabled={busy}
											onclick={() => open({ kind: 'link', slug: row.slug, name: row.name })}
											aria-label={t('account.linked.linkOf', { provider: row.name })}
										>
											{t('account.linked.link')}
										</Button>
									{/if}
								{/if}
							{/snippet}
						</Row>
					</li>
				{/each}
			</ul>
			{#if data.links.length > 0 && !canUnlink(data)}
				<p class="hint">{t('account.linked.lastMethod')}</p>
			{/if}
			{#if notice}<p class="hint" role="status">{notice}</p>{/if}
			{#if error && action.kind === 'none'}<p class="error" role="alert">{error}</p>{/if}

			{#if !shell && action.kind === 'none' && !hasPassword}
				<Row label={t('account.linked.setPassword')} onclick={() => open({ kind: 'password' })} />
			{:else if !shell && action.kind !== 'none'}
				<form onsubmit={(e) => submit(e)} class="stack">
					{#if action.kind === 'link'}
						<p>{t('account.linked.linkConfirm', { provider: action.name })}</p>
					{:else if action.kind === 'unlink'}
						<p>{t('account.linked.unlinkConfirm', { provider: action.name })}</p>
					{:else}
						<Field
							label={t('settings.account.password.new')}
							type="password"
							autocomplete="new-password"
							aria-describedby="linked-password-rules"
							bind:value={next}
							required
						/>
						<PasswordRules
							id="linked-password-rules"
							password={next}
							username={app.auth.user?.username ?? ''}
							{policy}
						/>
						<Field
							label={t('settings.account.password.repeat')}
							type="password"
							autocomplete="new-password"
							bind:value={again}
							required
						/>
						{#if nextProblem}<p class="error">{nextProblem}</p>{/if}
						{#if againProblem}<p class="error">{againProblem}</p>{/if}
					{/if}

					{#if confirmation}
						<p class="hint" role="status">{t('account.linked.confirmedReady')}</p>
						{#if askCode}
							<Field
								label={t('account.mfa.codeOrRecovery')}
								name="code"
								autocomplete="one-time-code"
								bind:value={code}
							/>
						{:else if emailCode}
							<OwnCodeField kind="email" disabled={busy} bind:value={code} />
						{/if}
					{:else if hasPassword}
						<Field
							label={t('account.field.yourPassword')}
							type="password"
							autocomplete="current-password"
							bind:value={password}
						/>
						{#if askCode}
							<Field
								label={t('account.mfa.codeOrRecovery')}
								name="code"
								autocomplete="one-time-code"
								bind:value={code}
							/>
						{:else if emailCode}
							<OwnCodeField kind="email" disabled={busy} bind:value={code} />
						{/if}
						<PasskeyConfirm disabled={busy} onconfirmed={(c) => submit(new SubmitEvent('submit'), c)} />
					{:else}
						<p class="hint">{t('account.linked.confirmIntro')}</p>
						<div class="actions">
							{#each linked as l (l.id)}
								<Button disabled={busy} onclick={() => confirmWith(l.slug)}>
									{t('account.linked.confirmWith', { provider: l.name })}
								</Button>
							{/each}
						</div>
						<PasskeyConfirm disabled={busy} onconfirmed={(c) => submit(new SubmitEvent('submit'), c)} />
					{/if}

					{#if error}<p class="error" role="alert">{error}</p>{/if}
					<div class="actions">
						{#if confirmation || hasPassword}
							<Button
								type="submit"
								variant="primary"
								tone={action.kind === 'unlink' ? 'danger' : 'default'}
								{busy}
								disabled={busy}
							>
								{action.kind === 'link'
									? t('account.linked.linkSubmit', { provider: action.name })
									: action.kind === 'unlink'
										? t('account.linked.unlinkSubmit')
										: t('account.linked.setPasswordSubmit')}
							</Button>
						{/if}
						<Button variant="plain" tone="muted" onclick={() => open({ kind: 'none' })} disabled={busy}>
							{t('common.action.cancel')}
						</Button>
					</div>
				</form>
			{/if}
		{/if}
	</Section>
{/if}

<style>
	.linked {
		list-style: none;
		padding: 0;
		margin: 0;
	}
	.stack {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.error {
		color: var(--readable-bad);
	}
</style>
