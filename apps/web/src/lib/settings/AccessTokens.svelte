<script lang="ts">
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { listTokens, revokeAllTokens, revokeToken } from '#lib/api/tokens.ts';
	import {
		DEFAULT_LIFETIME,
		soonCount,
		tokenRows,
		type TokenDto,
		type TokenLifetime
	} from '#lib/account/tokensView.ts';
	import { ownCodeKind } from '#lib/account/ownCode.ts';
	import CreateTokenDialog from './CreateTokenDialog.svelte';
	import { ActionPair, Button, ConfirmSheet, Row, Section } from '#lib/ui/index.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	const session = useSession();
	const app = useApp();

	// Settings → Account → Access tokens: the list, revoke (one or all, each
	// confirmed) and "New token". oncount tells the page how many exist, for
	// the "your access tokens are revoked too" notes.
	let { oncount }: { oncount?: (n: number) => void } = $props();

	let tokens = $state<TokenDto[]>([]);
	let lifetime = $state<TokenLifetime>(DEFAULT_LIFETIME);
	let loaded = $state(false);
	let error = $state('');
	let busy = $state(false);
	let creating = $state(false);
	let confirmOne = $state<number | null>(null);
	let confirmAll = $state(false);

	const wsList = $derived(session.workspaces.list.map((w) => ({ id: w.id, name: w.name ?? '' })));
	const rows = $derived(tokenRows(tokens, wsList, new Date()));
	const soon = $derived(soonCount(rows));
	const confirmOneRow = $derived(rows.find((r) => r.id === confirmOne) ?? null);

	function set(list: TokenDto[]): void {
		tokens = list;
		oncount?.(list.length);
	}

	async function load(): Promise<void> {
		try {
			const out = await listTokens();
			lifetime = out.lifetime;
			set(out.tokens);
			error = '';
		} catch (err) {
			error = errorText(err, t('settings.tokens.error.load'));
		} finally {
			loaded = true;
		}
	}

	async function revokeOne(id: number): Promise<void> {
		if (busy) return;
		busy = true;
		try {
			await revokeToken(id);
			confirmOne = null;
			await load();
		} catch (err) {
			error = errorText(err, t('settings.tokens.error.revoke'));
		} finally {
			busy = false;
		}
	}

	async function revokeEvery(): Promise<void> {
		if (busy) return;
		busy = true;
		try {
			await revokeAllTokens();
			confirmAll = false;
			await load();
		} catch (err) {
			error = errorText(err, t('settings.tokens.error.revokeAll'));
		} finally {
			busy = false;
		}
	}

	onMount(() => void load());
</script>

<!-- Settings → Account → Access tokens (#366, the SettingsTokens board): what they are for, the tokens as rows (name,
     what it may do, where, when it expires; its secret only ever shown once, at creation), Revoke behind a
     confirmation, a new token, and Revoke all as red text at the bottom. -->
<p class="hint">{t('settings.tokens.intro')}</p>
{#if error}<p class="error" role="alert">{error}</p>{/if}
{#if soon > 0}<p class="soon-note" role="status">{t('settings.tokens.expiringSoon', { count: soon })}</p>{/if}
<Section title={t('settings.tokens.yours')}>
	{#if loaded && rows.length === 0 && !error}
		<p class="hint">{t('settings.tokens.none')}</p>
	{:else if rows.length > 0}
		<ul class="tokens" aria-label={t('settings.tokens.title')}>
			{#each rows as row (row.id)}
				<li>
					<Row
						label={row.name}
						sub="{row.masked} · {row.scopeLabel} · {row.workspaceLabel} · {row.expiryText}{row.expiresSoon
							? ` · ${t('settings.tokens.renewSoon')}`
							: ''}"
						value={row.lastUsedText}
						tone={row.expiresSoon ? 'bad' : 'muted'}
					>
						{#snippet trail()}
							<Button
								variant="plain"
								tone="danger"
								disabled={busy}
								aria-label={t('settings.tokens.revokeNamed', { name: row.name })}
								onclick={() => (confirmOne = row.id)}
							>
								{t('settings.tokens.revoke')}
							</Button>
						{/snippet}
					</Row>
				</li>
			{/each}
		</ul>
	{/if}
	<Row label={t('settings.tokens.new')} onclick={() => (creating = true)} disabled={busy} />
</Section>
{#if rows.length > 0}
	<ActionPair
		danger={{ label: t('settings.tokens.revokeAll'), disabled: busy, onclick: () => (confirmAll = true) }}
	/>
{/if}

{#if confirmOneRow}
	<ConfirmSheet
		open
		title={t('settings.tokens.confirmRevokeNamed', { name: confirmOneRow.name })}
		text={t('settings.tokens.confirmRevokeText', { name: confirmOneRow.name })}
		confirmLabel={t('settings.tokens.confirmRevokeYes')}
		{busy}
		onconfirm={() => revokeOne(confirmOneRow.id)}
		oncancel={() => (confirmOne = null)}
	/>
{/if}
<ConfirmSheet
	bind:open={confirmAll}
	title={t('settings.tokens.confirmRevokeAll')}
	text={t('settings.tokens.confirmRevokeAllText')}
	confirmLabel={t('settings.tokens.confirmRevokeAllYes')}
	{busy}
	onconfirm={revokeEvery}
/>

{#if creating}
	<CreateTokenDialog
		workspaces={wsList}
		{lifetime}
		needsCode={app.auth.user?.mfa?.totp === true || (app.auth.user?.mfa?.passkeys ?? 0) > 0}
		emailCode={ownCodeKind(app.auth.user) === 'email'}
		oncreated={(tok) => set([tok, ...tokens])}
		onclose={() => {
			creating = false;
			void load();
		}}
	/>
{/if}

<style>
	.tokens {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.hint {
		margin: 0 0 var(--space-3);
		color: var(--readable-muted);
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}

	.soon-note {
		margin: 0 0 var(--space-3);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--warn);
	}
</style>
