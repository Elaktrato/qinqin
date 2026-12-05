<script lang="ts">
	// Blocking a person (#329): says what a block does (both ways, silently) before it is set.
	//
	// API: <BlockDialog userId name onclose />   onclose(blocked)
	import { errorText } from '#lib/api/apiErrors.ts';
	import { blockPerson } from '#lib/api/safety.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Dialog } from '#lib/ui/index.ts';

	let { userId, name, onclose }: { userId: number; name: string; onclose: (blocked: boolean) => void } = $props();
	const uid = $props.id();
	let busy = $state(false);
	let error = $state('');
	let closed = false;

	function finish(blocked: boolean): void {
		if (closed) return;
		closed = true;
		onclose(blocked);
	}

	async function confirm(): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await blockPerson(userId);
			finish(true);
		} catch (err) {
			error = errorText(err, t('safety.block.error'));
			busy = false;
		}
	}
</script>

<Dialog open title={t('safety.block.title', { name })} describedBy="{uid}-what" dismissible={!busy} onclose={() => finish(false)}>
	<div id="{uid}-what">
		<p>{t('safety.block.what')}</p>
		<p>{t('safety.block.silent')}</p>
		<p>{t('safety.block.undo')}</p>
	</div>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#snippet actions()}
		<Button onclick={() => finish(false)} disabled={busy}>{t('common.action.cancel')}</Button>
		<Button variant="primary" tone="danger" onclick={confirm} {busy}>{t('safety.block.confirm')}</Button>
	{/snippet}
</Dialog>

<style>
	.error {
		color: var(--readable-bad);
	}
</style>
