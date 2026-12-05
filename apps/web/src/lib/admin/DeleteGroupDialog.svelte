<script lang="ts">
	// Deleting a group (#313): says what goes (the memberships and the group's invite links, never anyone's
	// account or study data), asks for the group's name to be typed and the administrator's own password.
	import { tick } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { apiErrorBody } from '#lib/api/client.ts';
	import { adminDeleteGroup } from '#lib/api/groups.ts';
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Dialog, Field } from '#lib/ui/index.ts';
	import ReauthFields from './ReauthFields.svelte';
	import { reauthBody, reauthError, reauthFocus, reauthNeedsCode, reauthReady } from './reauth';

	let { id, name, members, onclose }: { id: number; name: string; members: number; onclose: (deleted: boolean) => void } =
		$props();
	const app = useApp();
	const uid = $props.id();

	let typed = $state('');
	let password = $state('');
	let code = $state('');
	let passkey = $state('');
	let sawCodeInvalid = $state(false);
	let busy = $state(false);
	let error = $state('');
	let input = $state<HTMLInputElement | HTMLTextAreaElement | undefined>(undefined);
	let fields = $state<ReturnType<typeof ReauthFields> | null>(null);
	let closed = false;
	const needsCode = $derived(reauthNeedsCode(app.auth.user?.mfa, sawCodeInvalid));
	const ready = $derived(typed === name && reauthReady(password, needsCode, code, passkey) && !busy);

	function finish(deleted: boolean): void {
		if (closed) return;
		closed = true;
		onclose(deleted);
	}

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!ready) return;
		busy = true;
		error = '';
		try {
			await adminDeleteGroup(id, typed, reauthBody(password, needsCode, code, passkey));
			finish(true);
		} catch (err) {
			const b = apiErrorBody(err);
			error = reauthError(b?.error, errorText(err, t('admin.groups.delete.error')));
			busy = false;
			if (b?.error === 'code_invalid') sawCodeInvalid = true;
			passkey = '';
			const f = reauthFocus(b?.error);
			if (f.clear === 'code') code = '';
			if (f.clear === 'password') password = '';
			await tick();
			if (f.clear || b?.error === 'password_required') fields?.focusField(f.focus);
			else input?.focus();
		}
	}
</script>

<Dialog
	open
	title={t('admin.groups.delete.title', { name })}
	describedBy="{uid}-what"
	initialFocus="input"
	dismissible={!busy}
	onclose={() => finish(false)}
>
	<form id="{uid}-form" onsubmit={submit}>
		<div id="{uid}-what">
			<p>{t('admin.groups.delete.what', { count: members })}</p>
			<p>{t('admin.groups.delete.keeps')}</p>
			<p>{t('admin.groups.delete.cannotUndo')}</p>
		</div>
		<Field label={t('admin.groups.delete.typeToConfirm', { name })} bind:element={input} bind:value={typed} autocomplete="off" />
		<ReauthFields bind:this={fields} bind:password bind:code bind:passkey {needsCode} />
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</form>
	{#snippet actions()}
		<Button onclick={() => finish(false)} disabled={busy}>{t('common.action.cancel')}</Button>
		<Button type="submit" form="{uid}-form" variant="primary" tone="danger" disabled={!ready} {busy}
			>{t('admin.groups.delete.submit')}</Button
		>
	{/snippet}
</Dialog>

<style>
	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
