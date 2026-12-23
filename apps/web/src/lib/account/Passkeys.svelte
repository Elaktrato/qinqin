<script lang="ts">
	import { serverHost } from '#lib/api/origin.ts';
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { listPasskeys, removePasskey, renamePasskey, type OwnProof, type PasskeyList } from '#lib/api/passkeys.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, Row, Section } from '#lib/ui/index.ts';
	import { useApp } from '#lib/context/context.ts';
	import { browserPasskeys, PasskeyAlreadyHere, PasskeyCancelled, passkeyRegister } from './passkeyFlow';
	import { defaultPasskeyName, needsSecondStep, passkeyRows, passkeySection } from './passkeysView';
	import { passkeysSupported } from './webauthn';
	import OwnCodeField from './OwnCodeField.svelte';
	import { ownCodeKind } from './ownCode';
	import PasskeyConfirm from './PasskeyConfirm.svelte';
	import RecoveryCodes from './RecoveryCodes.svelte';
	const app = useApp();

	// Settings, Account: the account's passkeys (#156). Adding and removing
	// re-ask the password (plus the second step), or a passkey confirmation.

	type Action =
		| { kind: 'none' }
		| { kind: 'add' }
		| { kind: 'rename'; id: number }
		| { kind: 'remove'; id: number; name: string };
	let list = $state<PasskeyList | null>(null);
	let loadError = $state('');
	let action = $state<Action>({ kind: 'none' });
	let name = $state('');
	let password = $state('');
	let code = $state('');
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let fresh = $state<string[] | null>(null);

	const supported = passkeysSupported(typeof window === 'undefined' ? undefined : window);
	const section = $derived(list ? passkeySection(list, supported) : null);
	const rows = $derived(list ? passkeyRows(list.passkeys, new Date()) : []);
	const askCode = $derived(needsSecondStep(app.auth.user?.mfa));
	// An account that signs in with an emailed code confirms with one mailed for the change (#424).
	const emailCode = $derived(!askCode && ownCodeKind(app.auth.user) === 'email');

	async function load() {
		try {
			list = await listPasskeys();
			loadError = '';
		} catch (err) {
			loadError = errorText(err, t('account.passkeys.failed'));
		}
	}
	onMount(load);

	function open(next: Action) {
		action = next;
		password = code = error = '';
		notice = '';
		name =
			next.kind === 'add'
				? defaultPasskeyName(navigator.userAgent)
				: next.kind === 'rename'
					? (list?.passkeys.find((p) => p.id === next.id)?.name ?? '')
					: '';
	}

	async function act(fn: () => Promise<void>) {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await fn();
			await Promise.all([load(), app.auth.loadMe()]);
		} catch (err) {
			error =
				err instanceof PasskeyCancelled
					? t('account.passkeys.cancelled')
					: err instanceof PasskeyAlreadyHere
						? t('account.passkeys.alreadyHere')
						: errorText(err, t('account.passkeys.failed'));
		} finally {
			busy = false;
		}
	}

	function proof(confirmation?: string): OwnProof {
		return confirmation
			? { passkeyConfirmation: confirmation }
			: { password, ...(askCode || emailCode ? { code: code.trim() } : {}) };
	}

	function add(confirmation?: string) {
		const deps = browserPasskeys(window);
		if (!deps) return;
		void act(async () => {
			const out = await passkeyRegister(deps, name, proof(confirmation));
			action = { kind: 'none' };
			notice = t('account.passkeys.added');
			if (out.recoveryCodes?.length) fresh = out.recoveryCodes;
		});
	}

	function remove(id: number, confirmation?: string) {
		void act(async () => {
			await removePasskey(id, proof(confirmation));
			action = { kind: 'none' };
			notice = t('account.passkeys.removed');
		});
	}

	function rename(id: number) {
		void act(async () => {
			await renamePasskey(id, name);
			action = { kind: 'none' };
		});
	}

	function submit(event: SubmitEvent) {
		event.preventDefault();
		if (action.kind === 'add') add();
		else if (action.kind === 'remove') remove(action.id);
		else if (action.kind === 'rename') rename(action.id);
	}
</script>

<Section title={t('account.passkeys.title')} headingId="passkeys">
	<p class="hint">{t('account.passkeys.intro')}</p>
	{#if loadError}
		<p class="hint">{loadError}</p>
	{:else if section && section.kind !== 'ready'}
		<p class="hint">{section.text}</p>
	{/if}
	{#if fresh}
		<p>{t('account.passkeys.recoveryIntro')}</p>
		<RecoveryCodes codes={fresh} site={serverHost()} oncontinue={() => (fresh = null)} />
	{:else if list && section?.kind === 'ready'}
		{#if rows.length === 0}
			<p class="hint">{t('account.passkeys.none')}</p>
		{:else}
			<ul class="passkeys">
				{#each rows as row (row.id)}
					<li>
						<Row label={row.name} sub="{row.kind} · {row.created} · {row.lastUsed}">
							{#snippet trail()}
								<Button variant="plain" onclick={() => open({ kind: 'rename', id: row.id })}>
									{t('account.passkeys.rename')}
								</Button>
								<Button
									variant="plain"
									tone="danger"
									onclick={() => open({ kind: 'remove', id: row.id, name: row.name })}
								>
									{t('account.passkeys.remove')}
								</Button>
							{/snippet}
						</Row>
					</li>
				{/each}
			</ul>
			<p class="hint">{t('account.passkeys.secondStepNote')}</p>
		{/if}
		{#if notice}<p class="hint" role="status">{notice}</p>{/if}

		{#if action.kind === 'none'}
			{#if section.canAdd}
				<Row label={t('account.passkeys.add')} onclick={() => open({ kind: 'add' })} />
			{:else}
				<p class="hint">{t('account.passkeys.limit')}</p>
			{/if}
		{:else}
			<form onsubmit={submit} class="stack">
				{#if action.kind === 'remove'}
					<p>{t('account.passkeys.removeConfirm', { name: action.name })}</p>
				{:else}
					<Field
						label={t('account.passkeys.name')}
						name="passkey-name"
						maxlength={64}
						bind:value={name}
						required
					/>
				{/if}
				{#if action.kind !== 'rename'}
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
					<PasskeyConfirm
						disabled={busy}
						onconfirmed={(c) =>
							action.kind === 'add'
								? add(c)
								: action.kind === 'remove'
									? remove(action.id, c)
									: undefined}
					/>
				{/if}
				{#if error}<p class="error" role="alert">{error}</p>{/if}
				<div class="actions">
					<Button
						type="submit"
						variant="primary"
						tone={action.kind === 'remove' ? 'danger' : 'default'}
						{busy}
						disabled={busy}
					>
						{action.kind === 'add'
							? busy
								? t('account.passkeys.adding')
								: t('account.passkeys.addSubmit')
							: action.kind === 'remove'
								? t('account.passkeys.removeSubmit')
								: t('account.passkeys.renameSubmit')}
					</Button>
					<Button variant="plain" tone="muted" onclick={() => open({ kind: 'none' })} disabled={busy}>
						{t('common.action.cancel')}
					</Button>
				</div>
			</form>
		{/if}
		{#if list.origin}<p class="hint">{t('account.passkeys.rpNote', { origin: list.origin })}</p>{/if}
	{/if}
</Section>

<style>
	.passkeys {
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
