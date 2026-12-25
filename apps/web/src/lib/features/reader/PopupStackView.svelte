<script lang="ts">
	import { untrack } from 'svelte';
	import { useSession } from '#lib/context/context.ts';
	import { aiOn } from '#lib/features/index.ts';
	import { PHONE_MEDIA_QUERY } from '#lib/frame/breakpoint.ts';
	import ExplainSheet from './ExplainSheet.svelte';
	import LookupSheet from './LookupSheet.svelte';
	import PickedBar from './PickedBar.svelte';
	import PopupFrameView from './PopupFrameView.svelte';
	import type { HighlightActions } from './highlightUi';
	import type { SentenceExplainer } from './sentenceExplainer.svelte';
	import type { LookupController } from './useLookup.svelte';

	// The lookup popups, root first: each nested popup was opened by
	// Shift+hover inside the one before it and sits above it (z-index by
	// depth). Keyed by frame id, so a replaced child is a new popup with its
	// own "show more" state. On the phone frame (lib/frame/breakpoint.ts) the
	// root frame is a bottom sheet instead (LookupSheet); nested frames need
	// a mouse and keep the popup path. A finger or pen selection brings up the
	// selection bar (PickedBar) instead of a lookup. With an `explainer` (the Reader) and the learner's AI on and
	// available, the bar and the root popup offer Explain this sentence: the lookup closes and ExplainSheet opens.
	let {
		lookup,
		studyWorkspaceId = null,
		highlighter = null,
		stateLine = null,
		explainer = null
	}: {
		lookup: LookupController;
		studyWorkspaceId?: number | null;
		highlighter?: HighlightActions | null;
		stateLine?: ((entryId: number) => string) | null;
		explainer?: SentenceExplainer | null;
	} = $props();

	const session = useSession();
	// The AI status, read when the reader opens and again when the device comes back online.
	$effect(() => {
		const ex = explainer;
		if (!ex) return;
		const check = (): void => void ex.check();
		untrack(check);
		window.addEventListener('online', check);
		return () => window.removeEventListener('online', check);
	});
	const explain = $derived.by(() => {
		const ex = explainer;
		if (!ex || !ex.available || !aiOn(session.features.list)) return null;
		return (sentence: string): void => {
			lookup.close();
			// The page's selection goes too: the phone's own handles and Copy menu do not stay over the sheet.
			window.getSelection()?.removeAllRanges();
			ex.open(sentence);
		};
	});

	let phone = $state(typeof matchMedia === 'function' && matchMedia(PHONE_MEDIA_QUERY).matches);
	$effect(() => {
		if (typeof matchMedia !== 'function') return;
		const query = matchMedia(PHONE_MEDIA_QUERY);
		phone = query.matches;
		const change = (e: { matches: boolean }): void => void (phone = e.matches);
		query.addEventListener('change', change);
		return () => query.removeEventListener('change', change);
	});
	// A sheet has no nesting: the nested frames are closed when the phone frame
	// takes over (and never rendered outside the modal before the effect runs).
	$effect(() => {
		if (phone) untrack(() => lookup.closeNested());
	});
</script>

{#if lookup.picked}
	<PickedBar {lookup} {highlighter} {explain} />
{/if}
{#if explainer?.sentence}
	<ExplainSheet {explainer} returnFocus={() => lookup.wordParagraph()} />
{/if}
{#if lookup.info}
	{#each lookup.stack.frames as frame (frame.id)}
		{#if phone}
			{#if frame.depth === 1}
				<LookupSheet
					{frame}
					info={lookup.info}
					{lookup}
					{studyWorkspaceId}
					{highlighter}
					{stateLine}
					{explain}
				/>
			{/if}
		{:else}
			<PopupFrameView
				{frame}
				info={lookup.info}
				{lookup}
				{studyWorkspaceId}
				{highlighter}
				{stateLine}
				{explain}
			/>
		{/if}
	{/each}
{/if}
