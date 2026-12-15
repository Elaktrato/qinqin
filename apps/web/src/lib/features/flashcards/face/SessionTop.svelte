<script lang="ts">
	// The session top (#101; v0.11.0 Session board): close (end the session: back where it was started, with the
	// study modal open; `onend`), the 6px progress line (lib/ui ProgressLine), the count in bold and, with `onmenu`,
	// the card's options (the long-press menu, #359: a press cannot be discovered, so it has a button too; between
	// cards it stays in place, disabled, #486). The link to /study works without the handler too.
	import { t } from '#lib/i18n/index.ts';
	import IconButton from '#lib/ui/IconButton.svelte';
	import ProgressLine from '#lib/ui/ProgressLine.svelte';

	let {
		progress,
		countText,
		onend,
		onmenu,
		menuOpen = false,
		menuDisabled = false
	}: {
		progress: { position: number; total: number };
		countText: string;
		onend?: () => void;
		/** Opens the card menu; absent: no options button. */
		onmenu?: () => void;
		menuOpen?: boolean;
		/** No card shown (between cards): the button stays, disabled, so the top bar does not jump. */
		menuDisabled?: boolean;
	} = $props();

	const doneCount = $derived(Math.max(0, Math.min(progress.total, progress.position - 1)));
</script>

<div class="session-top">
	<IconButton
		href="/study"
		icon="close"
		label={t('study.session.end')}
		onclick={(e: MouseEvent) => {
			if (!onend) return;
			e.preventDefault();
			onend();
		}}
	/>
	<div class="line">
		<ProgressLine label={t('study.session.progressBar')} value={doneCount} max={progress.total} />
	</div>
	<span class="count" aria-live="polite" aria-atomic="true">{countText}</span>
	{#if onmenu}
		<IconButton
			icon="more"
			label={t('study.menu.open')}
			placement="below-end"
			aria-haspopup="dialog"
			aria-expanded={menuOpen}
			disabled={menuDisabled}
			onclick={menuDisabled ? undefined : onmenu}
		/>
	{/if}
</div>

<style>
	.session-top {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: 3.75rem;
		color: var(--readable-muted);
	}
	.line {
		flex: 1;
		min-width: 0;
	}
	.count {
		min-width: 3rem;
		text-align: end;
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
</style>
