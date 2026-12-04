<script lang="ts">
	// The confirm sheet (v0.11.0 design §5, §9; AdminConfirm, "Delete this note?"): a bottom sheet with a title, one
	// line of why, and the action. Two kinds from one part:
	//   a plain confirmation (no `offer`): the destructive action as red text at the end, "Cancel" as muted text
	//     at the start (ActionPair) — never a big red button;
	//   a re-authentication (`offer`, lib/account/reauthOffer): whichever ways the server accepts and the person
	//     has — their own password (+ an authenticator or recovery code), a passkey confirmation (#156), or a fresh
	//     sign-in at a linked account (#337) — and the 52px primary "Confirm".
	// The sheet never calls the server for the action: it hands one proof (ReauthProof) to `onconfirm`, and the
	// caller shapes it for its route (ownProofBody / adminReauthBody) and shows the server's refusal in `error`. A
	// linked-account sign-in leaves the page: `onprovider(slug)` starts it, and the caller reopens the sheet with
	// `providerConfirmed` when the browser comes back.
	//
	// API: <ConfirmSheet bind:open title text? confirmLabel offer? providerConfirmed? note? busy? error?
	//        onconfirm oncancel? onprovider? confirmPasskey? />
	//   offer              null/undefined: a plain confirmation
	//   providerConfirmed  { name, confirmation } — a provider sign-in already done for this action
	//   note               a small line under the fields ("It's noted in the activity log")
	//   confirmPasskey     runs the browser passkey ceremony (default: lib/account/passkeyFlow)
	import { tick } from 'svelte';
	import { t } from '$lib/i18n';
	import { browserPasskeys, PasskeyCancelled, passkeyConfirm } from '$lib/account/passkeyFlow';
	import type { ReauthOffer, ReauthProof } from '$lib/account/reauthOffer';
	import ActionPair from './ActionPair.svelte';
	import Button from './Button.svelte';
	import Field from './Field.svelte';
	import Sheet from './Sheet.svelte';

	let {
		open = $bindable(false),
		title,
		text,
		confirmLabel,
		offer = null,
		providerConfirmed = null,
		note,
		busy = false,
		error = '',
		onconfirm,
		oncancel,
		onprovider,
		confirmPasskey = defaultPasskey
	}: {
		open?: boolean;
		title: string;
		text?: string;
		confirmLabel: string;
		offer?: ReauthOffer | null;
		providerConfirmed?: { name: string; confirmation: string } | null;
		note?: string;
		busy?: boolean;
		error?: string;
		onconfirm: (proof: ReauthProof | null) => void;
		oncancel?: () => void;
		onprovider?: (slug: string) => void;
		confirmPasskey?: () => Promise<string>;
	} = $props();

	const uid = $props.id();
	let password = $state('');
	let code = $state('');
	let passkeyError = $state('');
	let passkeyBusy = $state(false);
	let wasOpen = false;

	// A fresh sheet every time it opens: nothing typed survives a close.
	$effect(() => {
		if (open && !wasOpen) {
			password = '';
			code = '';
			passkeyError = '';
		}
		wasOpen = open;
	});

	const askCode = $derived(!!offer && offer.code !== 'none' && (offer.password || !!providerConfirmed));
	const codeLabel = $derived(t(offer?.code === 'recovery' ? 'common.confirm.recoveryCode' : 'common.confirm.code'));
	const viaProvider = $derived(!!offer && !!providerConfirmed);
	const ready = $derived(
		!busy &&
			!!offer &&
			(viaProvider || (offer.password && password !== '')) &&
			(!askCode || code.trim() !== '')
	);

	async function defaultPasskey(): Promise<string> {
		const deps = browserPasskeys(window);
		if (!deps) throw new Error('passkeys unavailable');
		return passkeyConfirm(deps);
	}

	function close(): void {
		open = false;
		oncancel?.();
	}

	function submit(e: SubmitEvent): void {
		e.preventDefault();
		if (!ready) return;
		if (viaProvider) onconfirm({ kind: 'provider', confirmation: providerConfirmed!.confirmation, code: askCode ? code : undefined });
		else onconfirm({ kind: 'password', password, code: askCode ? code : undefined });
	}

	async function withPasskey(): Promise<void> {
		if (passkeyBusy || busy) return;
		passkeyBusy = true;
		passkeyError = '';
		try {
			onconfirm({ kind: 'passkey', confirmation: await confirmPasskey() });
		} catch (err) {
			passkeyError = err instanceof PasskeyCancelled ? t('account.passkeys.cancelled') : t('account.passkeys.confirmFailed');
		} finally {
			passkeyBusy = false;
		}
	}

	/** The caller clears a wrong password after a refusal and calls this. */
	export async function focusField(which: 'password' | 'code'): Promise<void> {
		if (which === 'password') password = '';
		else code = '';
		await tick();
		document.getElementById(`${uid}-${which}`)?.focus();
	}
</script>

<Sheet bind:open label={title} {title} onclose={() => oncancel?.()} initialFocus={offer?.password ? `#${uid}-password` : undefined}>
	{#if text}<p class="text">{text}</p>{/if}
	{#if offer}
		<form class="reauth" onsubmit={submit}>
			{#if !offer.available}
				<p class="text" role="alert">{t('common.confirm.noWay')}</p>
			{:else}
				{#if providerConfirmed}
					<p class="confirmed" role="status">{t('account.linked.confirmedReady')}</p>
				{:else if offer.password}
					<Field
						id="{uid}-password"
						label={t('common.confirm.password')}
						type="password"
						autocomplete="current-password"
						bind:value={password}
					/>
				{/if}
				{#if askCode}
					<Field
						id="{uid}-code"
						label={codeLabel}
						autocomplete="one-time-code"
						spellcheck="false"
						autocapitalize="off"
						bind:value={code}
					/>
				{/if}
				{#if note}<p class="note">{note}</p>{/if}
				{#if !providerConfirmed && (offer.passkey || offer.providers.length > 0)}
					<div class="other">
						{#if offer.passkey}
							<Button variant="plain" busy={passkeyBusy} disabled={busy} onclick={() => void withPasskey()}
								>{t('account.passkeys.confirmInstead')}</Button
							>
						{/if}
						{#each offer.providers as provider (provider.slug)}
							<Button variant="plain" disabled={busy} onclick={() => onprovider?.(provider.slug)}
								>{t('account.linked.confirmWith', { provider: provider.name })}</Button
							>
						{/each}
					</div>
				{/if}
				{#if passkeyError}<p class="error" role="alert">{passkeyError}</p>{/if}
			{/if}
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<div class="actions">
				<Button variant="primary" type="submit" wide {busy} disabled={!ready}>{confirmLabel}</Button>
				<Button variant="plain" tone="muted" wide disabled={busy} onclick={close}>{t('common.action.cancel')}</Button>
			</div>
		</form>
	{:else}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<ActionPair
			quiet={{ label: t('common.action.cancel'), onclick: close, disabled: busy }}
			danger={{ label: confirmLabel, onclick: () => onconfirm(null), disabled: busy }}
		/>
	{/if}
</Sheet>

<style>
	.text {
		margin: 0;
		font-size: var(--font-size-s);
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
	.reauth {
		display: grid;
		gap: var(--space-3);
		margin-top: var(--space-4);
	}
	.confirmed {
		margin: 0;
		font-weight: var(--weight-bold);
	}
	.note {
		margin: 0;
		font-size: var(--font-size-xs);
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
	.other {
		display: flex;
		flex-wrap: wrap;
		gap: 0 var(--space-3);
	}
	.other :global(.button) {
		padding-inline: 0;
	}
	.error {
		margin: 0;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
		color: var(--readable-bad);
		font-size: var(--font-size-s);
	}
	.actions {
		display: grid;
		gap: var(--space-1);
		margin-top: var(--space-3);
	}
</style>
