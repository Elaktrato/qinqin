<script lang="ts">
	// Confirms a warning (with an optional message to the person) or a suspension (#329).
	//
	// API: <ModerationDialog action name onconfirm onclose />
	//   action     'warn' | 'suspend'
	//   onconfirm  called with the message; resolves when done (it throws to show the error)
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Dialog, Field } from '#lib/ui/index.ts';
	import { MESSAGE_MAX, textProblem } from './rules';

	let {
		action,
		name,
		onconfirm,
		onclose
	}: { action: 'warn' | 'suspend'; name: string; onconfirm: (message: string) => Promise<void>; onclose: () => void } = $props();
	const uid = $props.id();
	let message = $state('');
	let busy = $state(false);
	let error = $state('');
	const isWarn = $derived(action === 'warn');
	const problem = $derived(isWarn ? textProblem(message, MESSAGE_MAX) : '');

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (busy || problem !== '') return;
		busy = true;
		error = '';
		try {
			await onconfirm(message.trim());
			onclose();
		} catch (err) {
			error = errorText(err, t('safety.queue.actionError'));
			busy = false;
		}
	}
</script>

<Dialog
	open
	title={isWarn ? t('safety.queue.warnTitle', { name }) : t('safety.queue.suspendTitle', { name })}
	describedBy="{uid}-what"
	dismissible={!busy}
	{onclose}
>
	<form id="{uid}-form" class="form" onsubmit={submit}>
		<p id="{uid}-what">{isWarn ? t('safety.queue.warnWhat') : t('safety.queue.suspendWhat')}</p>
		{#if isWarn}
			<Field
				label={t('safety.queue.message')}
				hint={t('safety.queue.messageHint')}
				multiline
				maxlength={MESSAGE_MAX}
				bind:value={message}
				error={problem === 'control' ? t('safety.report.noteControl') : problem === 'long' ? t('safety.report.noteLong', { max: MESSAGE_MAX }) : ''}
			/>
		{/if}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</form>
	{#snippet actions()}
		<Button onclick={onclose} disabled={busy}>{t('common.action.cancel')}</Button>
		<Button type="submit" form="{uid}-form" variant="primary" tone={isWarn ? undefined : 'danger'} disabled={problem !== ''} {busy}
			>{isWarn ? t('safety.action.warn') : t('safety.action.suspend')}</Button
		>
	{/snippet}
</Dialog>

<style>
	.form {
		display: grid;
		gap: var(--space-3);
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
	}
</style>
