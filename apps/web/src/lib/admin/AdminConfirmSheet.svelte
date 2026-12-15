<script lang="ts">
	// The admin sections' confirm sheet (#367; AdminConfirm board, design §12): the library ConfirmSheet wired to an
	// AdminConfirm — the action's title, text and label, the ways this administrator can confirm when the server
	// re-authenticates the action (password + code, a passkey, a linked account), the line that it is noted in the
	// activity log, and the way back from a linked-account sign-in. A plain confirmation (no re-authentication) is the
	// same sheet with the destructive action as red text.
	//
	// API: <AdminConfirmSheet confirm canConfirm?>children?</AdminConfirmSheet>
	//   confirm     the section's AdminConfirm (adminConfirm.svelte.ts)
	//   canConfirm  false keeps the action off until the children are complete (a typed name)
	//   children    content between the text and the fields (what goes, a field)
	import type { Snippet } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { ConfirmSheet } from '#lib/ui/index.ts';
	import type { AdminConfirm } from './adminConfirm.svelte.ts';

	let {
		confirm,
		canConfirm = true,
		children
	}: { confirm: AdminConfirm; canConfirm?: boolean; children?: Snippet } = $props();
</script>

<ConfirmSheet
	bind:this={confirm.sheet}
	bind:open={confirm.open}
	title={confirm.action?.title ?? ''}
	text={confirm.action?.text || undefined}
	confirmLabel={confirm.action?.confirmLabel ?? ''}
	offer={confirm.offer}
	providerConfirmed={confirm.providerConfirmed}
	note={t('admin.user.logged')}
	busy={confirm.busy}
	error={confirm.error}
	{canConfirm}
	onconfirm={(proof) => void confirm.confirm(proof)}
	oncancel={() => confirm.cancel()}
	onprovider={(slug) => void confirm.provider(slug)}
	confirmPasskey={confirm.confirmPasskey}
	{children}
/>
