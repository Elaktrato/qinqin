<script lang="ts">
	// Bulk account actions (#316; AdminBulk and AdminConfirm boards, #367): require new passwords and/or sign people
	// out, for everyone, a selection or a group. One confirm sheet: it counts first (preview) and names how many people,
	// sessions and tokens it reaches, says that passkeys stay, offers the options as switches, and confirms with the
	// administrator's re-authentication (password + code, a passkey or a linked account; the server's rule,
	// admin-bulk.json). After a linked-account sign-in, opening the same bulk action again on the same page finds the
	// confirmation kept (AdminConfirm.resume).
	//
	// API: <BulkActionsDialog scope here groupName? onclose />
	//   here     the page the sheet lives on (its address, for the way back from a linked-account sign-in)
	//   onclose  called with the result after it ran, or null when closed without running
	import { onMount } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { previewBulk, runBulk, type BulkPreview, type BulkResult, type BulkScope } from '#lib/api/adminUsers.ts';
	import { useApp } from '#lib/context/context.ts';
	import { SwitchRow } from '#lib/ui/index.ts';
	import AdminConfirmSheet from './AdminConfirmSheet.svelte';
	import { AdminConfirm, type AdminAction } from './adminConfirm.svelte.ts';
	import { bulkRequest, canApply, effectiveOptions, NO_OPTIONS, previewLines, type BulkOptions } from './bulkView';

	let {
		scope,
		here,
		groupName = '',
		onclose
	}: { scope: BulkScope; here: string; groupName?: string; onclose: (result: BulkResult | null) => void } = $props();

	const app = useApp();
	// `here` is read once: the page does not change while the sheet is open.
	const confirm = new AdminConfirm({ here: () => here, mfa: () => app.auth.user?.mfa });
	let preview = $state<BulkPreview | null>(null);
	let options = $state<BulkOptions>({ ...NO_OPTIONS });
	let loadError = $state('');
	let closed = false;

	const effective = $derived(effectiveOptions(options));
	const title = $derived(
		'all' in scope
			? t('admin.bulk.dialog.titleAll')
			: 'groupId' in scope
				? t('admin.bulk.dialog.titleGroup', { name: groupName })
				: t('admin.bulk.dialog.titleSelected', { count: scope.userIds.length })
	);

	function finish(result: BulkResult | null): void {
		if (closed) return;
		closed = true;
		onclose(result);
	}

	const action = (): AdminAction => ({
		id: 'bulk',
		title,
		confirmLabel: t('admin.bulk.confirm.submit', { count: preview?.users ?? 0 }),
		reauth: true,
		failed: t('admin.bulk.error.apply'),
		oncancel: () => finish(null),
		run: async (proof) => {
			if (!preview) return;
			const result = await runBulk(
				bulkRequest(scope, options, proof ?? { currentPassword: '' }, preview.mail.configured)
			);
			finish(result);
		}
	});

	onMount(async () => {
		confirm.ask(action());
		try {
			preview = await previewBulk(scope);
			confirm.ask(action());
			confirm.resume((id) => (id === 'bulk' ? action() : null));
		} catch (err) {
			loadError = errorText(err, t('admin.bulk.error.preview'));
		}
	});
</script>

<AdminConfirmSheet {confirm} canConfirm={preview !== null && canApply(options)}>
	{#if preview}
		<div class="what">
			{#each previewLines(preview) as line (line)}<p>{line}</p>{/each}
		</div>
		<div class="options">
			<SwitchRow
				label={t('admin.bulk.option.requireChange')}
				sub={t('admin.bulk.option.requireChangeHint')}
				bind:checked={options.requireChange}
			/>
			<SwitchRow
				label={t('admin.bulk.option.signOut')}
				checked={effective.signOut}
				disabled={options.requireChange}
				onchange={(on) => (options.signOut = on)}
			/>
			{#if preview.tokens > 0}
				<SwitchRow
					label={t('admin.bulk.option.revokeTokens')}
					checked={effective.revokeTokens}
					disabled={options.requireChange}
					onchange={(on) => (options.revokeTokens = on)}
				/>
			{/if}
			{#if preview.mail.configured && preview.reachableByEmail > 0}
				<SwitchRow
					label={t('admin.bulk.option.notify', { count: preview.reachableByEmail })}
					bind:checked={options.notify}
				/>
			{/if}
		</div>
		<p class="hint">{t('admin.bulk.passkeys')}</p>
		<p class="hint">{t('admin.bulk.self')}</p>
	{:else if loadError}
		<p class="error" role="alert">{loadError}</p>
	{:else}
		<p class="hint" role="status">{t('admin.bulk.preview.loading')}</p>
	{/if}
</AdminConfirmSheet>

<style>
	.what,
	.options {
		display: grid;
		gap: var(--space-1);
	}
	p {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.error {
		color: var(--readable-bad);
	}
</style>
