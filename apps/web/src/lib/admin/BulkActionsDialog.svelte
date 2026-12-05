<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { previewBulk, runBulk, type BulkPreview, type BulkResult, type BulkScope } from '#lib/api/adminUsers.ts';
	import PasskeyConfirm from '#lib/account/PasskeyConfirm.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import ReauthFields from './ReauthFields.svelte';
	import { bulkNeedsCode, bulkRequest, canApply, effectiveOptions, NO_OPTIONS, previewLines, type BulkOptions } from './bulkView';
	import { reauthError, reauthFocus, reauthReady } from './reauth';
	import { useApp } from '#lib/context/context.ts';
	const app = useApp();

	// Bulk account actions (#316): require new passwords and/or sign people out, for everyone or a selection.
	// The dialog counts first (preview), names the number of people and tokens, says that passkeys stay, and
	// confirms with the administrator's password plus second step, or a passkey.
	let {
		scope,
		groupName = '',
		onclose
	}: { scope: BulkScope; groupName?: string; onclose: (result: BulkResult | null) => void } = $props();

	const uid = $props.id();
	let preview = $state<BulkPreview | null>(null);
	let options = $state<BulkOptions>({ ...NO_OPTIONS });
	let password = $state('');
	let code = $state('');
	let sawCodeInvalid = $state(false);
	let busy = $state(false);
	let error = $state('');
	let fields = $state<ReturnType<typeof ReauthFields> | null>(null);
	let closed = false;

	const effective = $derived(effectiveOptions(options));
	const needsCode = $derived(bulkNeedsCode(app.auth.user?.mfa, sawCodeInvalid));
	const ready = $derived(!busy && preview !== null && canApply(options) && reauthReady(password, needsCode, code));
	const title = $derived(
		'all' in scope
			? t('admin.bulk.dialog.titleAll')
			: 'groupId' in scope
				? t('admin.bulk.dialog.titleGroup', { name: groupName })
				: t('admin.bulk.dialog.titleSelected', { count: scope.userIds.length })
	);

	onMount(async () => {
		try {
			preview = await previewBulk(scope);
		} catch (err) {
			error = errorText(err, t('admin.bulk.error.preview'));
		}
	});

	function finish(result: BulkResult | null): void {
		if (closed) return;
		closed = true;
		onclose(result);
	}

	async function apply(proof: { currentPassword: string; code?: string } | { passkeyConfirmation: string }): Promise<void> {
		if (busy || !preview || !canApply(options)) return;
		busy = true;
		error = '';
		try {
			const result = await runBulk(bulkRequest(scope, options, proof, preview.mail.configured));
			password = code = '';
			finish(result);
		} catch (err) {
			const kind = apiErrorBody(err)?.error;
			error = reauthError(kind, errorText(err, t('admin.bulk.error.apply')));
			if (kind === 'code_invalid') sawCodeInvalid = true;
			const f = reauthFocus(kind);
			if (f.clear === 'code') code = '';
			if (f.clear === 'password') password = '';
			busy = false;
			await tick();
			fields?.focusField(f.focus);
		}
	}

	function submit(event: SubmitEvent): void {
		event.preventDefault();
		if (!ready) return;
		const c = code.trim();
		void apply(needsCode && c ? { currentPassword: password, code: c } : { currentPassword: password });
	}
</script>

<Dialog open {title} describedBy="{uid}-what" dismissible={!busy} onclose={() => finish(null)}>
	<form id="{uid}-form" onsubmit={submit} class="bulk">
		<div id="{uid}-what">
			{#if preview}
				{#each previewLines(preview) as line (line)}<p>{line}</p>{/each}
			{:else if !error}
				<p class="hint" role="status">{t('admin.bulk.preview.loading')}</p>
			{/if}
		</div>
		{#if preview}
			<fieldset>
				<label class="choice">
					<input type="checkbox" bind:checked={options.requireChange} disabled={busy} />
					<span>{t('admin.bulk.option.requireChange')}</span>
				</label>
				{#if options.requireChange}<p class="hint">{t('admin.bulk.option.requireChangeHint')}</p>{/if}
				<label class="choice">
					<input type="checkbox" checked={effective.signOut} disabled={busy || options.requireChange} onchange={(e) => (options.signOut = e.currentTarget.checked)} />
					<span>{t('admin.bulk.option.signOut')}</span>
				</label>
				{#if preview.tokens > 0}
					<label class="choice">
						<input
							type="checkbox"
							checked={effective.revokeTokens}
							disabled={busy || options.requireChange}
							onchange={(e) => (options.revokeTokens = e.currentTarget.checked)}
						/>
						<span>{t('admin.bulk.option.revokeTokens')}</span>
					</label>
				{/if}
				{#if preview.mail.configured && preview.reachableByEmail > 0}
					<label class="choice">
						<input type="checkbox" bind:checked={options.notify} disabled={busy} />
						<span>{t('admin.bulk.option.notify', { count: preview.reachableByEmail })}</span>
					</label>
				{/if}
			</fieldset>
			<p class="hint">{t('admin.bulk.passkeys')}</p>
			<p class="hint">{t('admin.bulk.self')}</p>
			<ReauthFields bind:this={fields} bind:password bind:code {needsCode} offerPasskey={false} passwordLabel={t('admin.bulk.confirm.ownPassword')} />
			<PasskeyConfirm disabled={busy || !canApply(options)} onconfirmed={(c) => apply({ passkeyConfirmation: c })} />
		{/if}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</form>
	{#snippet actions()}
		<Button onclick={() => finish(null)} disabled={busy}>{t('common.action.cancel')}</Button>
		<Button type="submit" form="{uid}-form" variant="primary" tone="danger" disabled={!ready} {busy}
			>{t('admin.bulk.confirm.submit', { count: preview?.users ?? 0 })}</Button
		>
	{/snippet}
</Dialog>

<style>
	.bulk {
		display: grid;
		gap: var(--space-2);
	}

	fieldset {
		border: 0;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}

	.choice {
		display: flex;
		gap: var(--space-2);
		align-items: flex-start;
		min-height: var(--hit);
	}

	p {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.hint {
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
		font-weight: 600;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
