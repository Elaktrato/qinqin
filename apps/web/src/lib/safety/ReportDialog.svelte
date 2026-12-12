<script lang="ts">
	// Report (#329; #364 ReportSheet board), reused by every social feature: a bottom sheet — who reads the report, the
	// reason as a radio list, an optional note, for a person "Also block them" (both silently), and one primary Send.
	// The reported person never learns who sent it. The server answers alike whether or not the report was kept, so
	// "sent" is all it says. Every server rule stays: the reasons, the note's limits and who reads it are the server's.
	//
	// API: <ReportDialog target name? groupId? onclose />
	//   target   { kind, id }: 'user' and the account's id, or a content kind a social feature registered
	//   name     the person's name (or the content's title) shown in the title
	//   groupId  the group it happened in: its group admins read the report too
	//   onclose  called with what happened: { sent, blocked }
	import { errorText } from '#lib/api/apiErrors.ts';
	import { blockPerson, sendReport, type ReportTarget } from '#lib/api/safety.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, RadioList, Sheet, SwitchRow } from '#lib/ui/index.ts';
	import { NOTE_MAX, REASONS, reasonLabel, textProblem } from './rules';

	let {
		target,
		name = '',
		groupId,
		onclose
	}: {
		target: ReportTarget;
		name?: string;
		groupId?: number;
		onclose: (done: { sent: boolean; blocked: boolean }) => void;
	} = $props();

	let open = $state(true);
	let reason = $state('');
	let note = $state('');
	let alsoBlock = $state(false);
	let busy = $state(false);
	let error = $state('');
	let closed = false;
	const person = $derived(target.kind === 'user');
	const problem = $derived(textProblem(note, NOTE_MAX));
	const ready = $derived(reason !== '' && problem === '' && !busy);
	const title = $derived(
		name
			? t('safety.report.titleNamed', { name })
			: person
				? t('safety.report.titlePerson')
				: t('safety.report.titleContent')
	);

	function finish(done: { sent: boolean; blocked: boolean }): void {
		if (closed) return;
		closed = true;
		open = false;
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
					// The report went; the block can be tried again from the person's menu.
				}
			}
			finish({ sent: true, blocked });
		} catch (err) {
			error = errorText(err, t('safety.report.error'));
			busy = false;
		}
	}
</script>

<Sheet bind:open label={title} {title} onclose={() => finish({ sent: false, blocked: false })}>
	<form class="report" onsubmit={submit}>
		<p class="quiet">{groupId ? t('safety.report.whoGroup') : t('safety.report.whoServer')}</p>
		<p class="quiet">{t('safety.report.private')}</p>
		<RadioList
			label={t('safety.report.reason')}
			bind:value={reason}
			options={REASONS.map((r) => ({ value: r, label: reasonLabel(r) }))}
		/>
		<Field
			label={t('safety.report.note')}
			hint={t('safety.report.noteHint')}
			multiline
			maxlength={NOTE_MAX}
			bind:value={note}
			error={problem === 'control'
				? t('safety.report.noteControl')
				: problem === 'long'
					? t('safety.report.noteLong', { max: NOTE_MAX })
					: ''}
		/>
		{#if person}
			<SwitchRow
				label={name ? t('safety.report.alsoBlockNamed', { name }) : t('safety.report.alsoBlock')}
				sub={t('safety.block.short')}
				bind:checked={alsoBlock}
			/>
		{/if}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<Button type="submit" variant="primary" wide disabled={!ready} {busy}>{t('safety.report.send')}</Button>
	</form>
</Sheet>

<style>
	.report {
		display: grid;
		gap: var(--space-3);
	}
	.quiet,
	.error {
		margin: 0;
		font-size: var(--font-size-s);
	}
	.quiet {
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
	}
</style>
