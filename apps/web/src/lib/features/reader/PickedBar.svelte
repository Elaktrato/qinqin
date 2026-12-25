<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { ActionBar, type IconName } from '#lib/ui/index.ts';
	import type { HighlightActions } from './highlightUi';
	import type { LookupController } from './useLookup.svelte';

	// The selection bar (touch screens): a finger or pen selection in the text keeps the page selected (so the
	// phone's own Copy menu and selection handles keep working) and brings this bar up at the foot of the screen
	// instead of the lookup: Look up opens the lookup of the selection, Copy puts it on the clipboard, and in a book
	// Highlight (the last used colour) and Listen. A tap elsewhere, or Escape, closes it. While it shows, the page
	// gets its height of room under its end (--lookup-sheet-space), so a selection on the last line stays above it.
	let { lookup, highlighter = null }: { lookup: LookupController; highlighter?: HighlightActions | null } = $props();

	let status = $state('');
	let bar = $state<HTMLElement | null>(null);

	// A new selection starts without the last one's status.
	const spanKey = $derived(
		lookup.picked ? `${lookup.picked.span.p}:${lookup.picked.span.start}:${lookup.picked.span.end}` : ''
	);
	$effect(() => {
		void spanKey;
		status = '';
	});

	$effect(() => {
		if (!bar) return;
		const root = document.documentElement;
		// From the bar's top edge to the foot of the screen: the bar and the bottom bar under it.
		const keep = (): void => {
			const top = bar?.getBoundingClientRect().top ?? window.innerHeight;
			root.style.setProperty('--lookup-sheet-space', `${Math.max(0, window.innerHeight - top)}px`);
		};
		keep();
		const observer = typeof ResizeObserver === 'function' ? new ResizeObserver(keep) : null;
		observer?.observe(bar);
		return () => {
			observer?.disconnect();
			root.style.removeProperty('--lookup-sheet-space');
		};
	});

	async function copy(): Promise<void> {
		status = (await lookup.copyPicked()) ? t('reader.picked.copied') : t('reader.picked.copyFailed');
	}

	type Action = { id: string; label: string; icon: IconName; onclick: () => void };
	const actions = $derived.by((): Action[] => {
		const list: Action[] = [
			{
				id: 'look-up',
				label: t('reader.picked.lookUp'),
				icon: 'search',
				onclick: () => void lookup.lookUpPicked()
			},
			{ id: 'copy', label: t('reader.picked.copy'), icon: 'copy', onclick: () => void copy() }
		];
		const marks = highlighter;
		if (marks) {
			list.push({
				id: 'highlight',
				label: t('reader.picked.highlight'),
				icon: 'highlight',
				onclick: () => marks.pick(marks.color)
			});
			const readAloud = marks.readAloud;
			if (readAloud)
				list.push({ id: 'listen', label: t('reader.picked.listen'), icon: 'sound', onclick: readAloud });
		}
		return list;
	});
	// The highlighter's notice (still loading, too long) or the copy result, read out once.
	const said = $derived(highlighter?.notice || status);
</script>

<div class="picked" data-lookup-popup data-picked-bar>
	<ActionBar label={t('reader.picked.label')} {actions} floating bind:element={bar} />
	{#if said}<p class="said" role="status">{said}</p>{/if}
</div>

<style>
	/* The status floats just above the bar. */
	.said {
		position: fixed;
		left: var(--space-3);
		right: var(--space-3);
		bottom: calc(max(var(--lookup-sheet-space, 0px), var(--safe-bottom)) + var(--space-2));
		z-index: 40;
		margin: 0;
		padding: var(--space-2) var(--space-3);
		border-radius: var(--radius-large);
		background: var(--panel);
		box-shadow: var(--shadow-float);
		font-size: var(--font-size-s);
		text-align: center;
	}
</style>
