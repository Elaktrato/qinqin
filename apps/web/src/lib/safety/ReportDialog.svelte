<script lang="ts">
	// The report dialog (#329), reused by every social feature: report a person or a piece of content to the
	// moderators with a reason and an optional note. It says who reads the report and that the reported person never
	// learns who sent it. The server answers alike whether or not the report was kept, so "sent" is all it says.
	// For a person it also offers to block them in the same step.
	//
	// API: <ReportDialog target name? groupId? onclose />
	//   target   { kind, id }: 'user' and the account's id, or a content kind a social feature registered
	//   name     the person's name (or the content's title) shown in the title
	//   groupId  the group it happened in: its group admins read the report too
	//   onclose  called with what happened: { sent, blocked }
	import { tick } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { blockPerson, sendReport, type ReportTarget } from '#lib/api/safety.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Dialog, Field, Select } from '#lib/ui/index.ts';
	import { NOTE_MAX, REASONS, reasonLabel, textProblem } from './rules';

	let {
		target,
		name = '',
		groupId,
		onclose
	}: { target: ReportTarget; name?: string; groupId?: number; onclose: (done: { sent: boolean; blocked: boolean }) => void } = $props();
	const uid = $props.id();

	let reason = $state('');
	let note = $state('');
	let alsoBlock = $state(false);
	let busy = $state(false);
	let error = $state('');
	let closed = false;
	const person = $derived(target.kind === 'user');
	const problem = $derived(textProblem(note, NOTE_MAX));
	const ready = $derived(reason !== '' && problem === '' && !busy);

	function finish(done: { sent: boolean; blocked: boolean }): void {
		if (closed) return;
		closed = true;
		onclose(done);
	}

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!ready) return;
		busy = true;
		error = '';
		try {
			await sendReport({ target, reason, note: note.trim(), ...(groupId ? { groupId } : {}) });
			let blocked = false;
			if (person && alsoBlock) {
				try {
					await blockPerson(target.id);
					blocked = true;
				} catch {
					// The report went; the block can be tried again from the person's row.
				}
			}
			finish({ sent: true, blocked });
		} catch (err) {
			error = errorText(err, t('safety.report.error'));
			busy = false;
			await tick();
		}
	}
</script>

<Dialog
	open
	title={name ? t('safety.report.titleNamed', { name }) : person ? t('safety.report.titlePerson') : t('safety.report.titleContent')}
	describedBy="{uid}-who"
	initialFocus="select"
	dismissible={!busy}
	onclose={() => finish({ sent: false, blocked: false })}
>
	<form id="{uid}-form" class="form" onsubmit={submit}>
		<p id="{uid}-who" class="muted">{groupId ? t('safety.report.whoGroup') : t('safety.report.whoServer')}</p>
		<Select
			label={t('safety.report.reason')}
			bind:value={reason}
			options={[{ value: '', label: t('safety.report.choose') }, ...REASONS.map((r) => ({ value: r, label: reasonLabel(r) }))]}
		/>
		<Field
			label={t('safety.report.note')}
			hint={t('safety.report.noteHint')}
			multiline
			maxlength={NOTE_MAX}
			bind:value={note}
			error={problem === 'control' ? t('safety.report.noteControl') : problem === 'long' ? t('safety.report.noteLong', { max: NOTE_MAX }) : ''}
		/>
		{#if person}
			<label class="check">
				<input type="checkbox" bind:checked={alsoBlock} />
				<span>{name ? t('safety.report.alsoBlockNamed', { name }) : t('safety.report.alsoBlock')}</span>
			</label>
		{/if}
		<p class="muted">{t('safety.report.private')}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</form>
	{#snippet actions()}
		<Button onclick={() => finish({ sent: false, blocked: false })} disabled={busy}>{t('common.action.cancel')}</Button>
		<Button type="submit" form="{uid}-form" variant="primary" disabled={!ready} {busy}>{t('safety.report.send')}</Button>
	{/snippet}
</Dialog>

<style>
	.form {
		display: grid;
		gap: var(--space-3);
	}

	.check {
		display: flex;
		gap: var(--space-2);
		align-items: center;
		min-height: 44px;
	}

	.muted {
		margin: 0;
		color: var(--readable-muted);
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
	}
</style>
