<script lang="ts">
	// Blocking a person (#329; #364 BlockSheet board): a bottom sheet that says what a block does (both ways, silently,
	// undone in Settings) before it is set, with "Also report them to the admins" — on, it asks for the reason and
	// sends the report after the block. One primary Block. Every server rule stays (blocks are the server's).
	//
	// API: <BlockDialog userId name groupId? onclose />   onclose(blocked)
	import { errorText } from '#lib/api/apiErrors.ts';
	import { blockPerson, sendReport } from '#lib/api/safety.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, RadioList, Sheet, SwitchRow } from '#lib/ui/index.ts';
	import { REASONS, reasonLabel } from './rules';

	let {
		userId,
		name,
		groupId,
		onclose
	}: { userId: number; name: string; groupId?: number; onclose: (blocked: boolean) => void } = $props();
	let open = $state(true);
	let alsoReport = $state(false);
	let reason = $state('');
	let busy = $state(false);
	let error = $state('');
	let closed = false;

	function finish(blocked: boolean): void {
		if (closed) return;
		closed = true;
		open = false;
		onclose(blocked);
	}

	async function confirm(e: SubmitEvent): Promise<void> {
		e.preventDefault();
		if (busy || (alsoReport && reason === '')) return;
		busy = true;
		error = '';
		try {
			if (alsoReport)
				await sendReport({
					target: { kind: 'user', id: userId },
					reason,
					note: '',
					...(groupId ? { groupId } : {})
				});
			await blockPerson(userId);
			finish(true);
		} catch (err) {
			error = errorText(err, t('safety.block.error'));
			busy = false;
		}
	}
</script>

<Sheet
	bind:open
	label={t('safety.block.title', { name })}
	title={t('safety.block.title', { name })}
	onclose={() => finish(false)}
>
	<form class="block" onsubmit={confirm}>
		<ul class="what">
			<li>{t('safety.block.what')}</li>
			<li>{t('safety.block.silent')}</li>
			<li>{t('safety.block.undo')}</li>
		</ul>
		<SwitchRow label={t('safety.block.alsoReport', { name })} bind:checked={alsoReport} />
		{#if alsoReport}
			<RadioList
				label={t('safety.report.reason')}
				bind:value={reason}
				options={REASONS.map((r) => ({ value: r, label: reasonLabel(r) }))}
			/>
		{/if}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<Button type="submit" variant="primary" wide disabled={busy || (alsoReport && reason === '')} {busy}>
			{t('safety.block.confirm')}
		</Button>
	</form>
</Sheet>

<style>
	.block {
		display: grid;
		gap: var(--space-4);
	}
	.what {
		margin: 0;
		padding-inline-start: var(--space-4);
		display: grid;
		gap: var(--space-2);
		line-height: var(--line-body);
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
	}
</style>
