<script lang="ts">
	// A moderator's warning or suspension (#329; #364 ModerateSheet board): a bottom sheet — what happens to the person,
	// the message to them (a warning; they see it as a banner, never who reported), that it goes into the activity log,
	// and one primary. The queue chose the action (it offers only what the scope may do); every server rule stays.
	//
	// API: <ModerationDialog action name onconfirm onclose />
	//   action     'warn' | 'suspend'
	//   onconfirm  called with the message; resolves when done (it throws to show the error)
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, Sheet } from '#lib/ui/index.ts';
	import { MESSAGE_MAX, textProblem } from './rules';

	let {
		action,
		name,
		onconfirm,
		onclose
	}: {
		action: 'warn' | 'suspend';
		name: string;
		onconfirm: (message: string) => Promise<void>;
		onclose: () => void;
	} = $props();
	let open = $state(true);
	let message = $state('');
	let busy = $state(false);
	let error = $state('');
	const isWarn = $derived(action === 'warn');
	const problem = $derived(isWarn ? textProblem(message, MESSAGE_MAX) : '');
	const title = $derived(isWarn ? t('safety.queue.warnTitle', { name }) : t('safety.queue.suspendTitle', { name }));

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (busy || problem !== '') return;
		busy = true;
		error = '';
		try {
			await onconfirm(message.trim());
			open = false;
			onclose();
		} catch (err) {
			error = errorText(err, t('safety.queue.actionError'));
			busy = false;
		}
	}
</script>

<Sheet bind:open label={title} {title} onclose={() => !busy && onclose()}>
	<form class="moderate" onsubmit={submit}>
		<p>{isWarn ? t('safety.queue.warnWhat') : t('safety.queue.suspendWhat')}</p>
		{#if isWarn}
			<Field
				label={t('safety.queue.messageTo', { name })}
				hint={t('safety.queue.messageHint')}
				multiline
				maxlength={MESSAGE_MAX}
				bind:value={message}
				error={problem === 'control'
					? t('safety.report.noteControl')
					: problem === 'long'
						? t('safety.report.noteLong', { max: MESSAGE_MAX })
						: ''}
			/>
		{/if}
		<p class="quiet">{t('safety.queue.logged')}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<Button type="submit" variant="primary" wide disabled={problem !== ''} {busy}>
			{isWarn ? t('safety.action.warn') : t('safety.action.suspend')}
		</Button>
	</form>
</Sheet>

<style>
	.moderate {
		display: grid;
		gap: var(--space-4);
	}
	p {
		margin: 0;
	}
	.quiet {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.error {
		color: var(--readable-bad);
	}
</style>
