<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { ActionBar, type IconName } from '#lib/ui/index.ts';
	import { copyText } from './copySelection';
	import { sentenceAround } from './sentence';
	import type { HighlightActions } from './highlightUi';
	import type { LookupController } from './useLookup.svelte';

	// The selection bar (touch screens): a finger or pen selection in the text keeps the page selected (so the
	// phone's own Copy menu and selection handles keep working) and brings this bar up at the foot of the screen
	// instead of the lookup: Look up opens the lookup of the selection, Copy puts it on the clipboard, and in a book
	// Highlight (the last used colour) and Listen; with `explain`, Explain opens the explanation of the sentence the
	// selection is in. A tap elsewhere, or Escape, closes it. While it shows, the page
	// gets its height of room under its end (--lookup-sheet-space), so a selection on the last line stays above it.
	let {
		lookup,
		highlighter = null,
		explain = null
	}: {
		lookup: LookupController;
		highlighter?: HighlightActions | null;
		explain?: ((sentence: string) => void) | null;
	} = $props();

	/** The copy result, read out (the status region), for STATUS_MS. */
	let status = $state('');
	const STATUS_MS = 3000;
	let statusTimer: ReturnType<typeof setTimeout> | undefined;
	$effect(() => () => clearTimeout(statusTimer));
	/** A highlight's notice (still loading, too long): shown only, the reader's own live region reads it. */
	let notice = $state('');
	let bar = $state<HTMLElement | null>(null);

	// From the bar's top edge to the foot of the screen (the bar and the bottom bar under it): the page's room under
	// its end while the bar shows.
	function keepSpace(): void {
		const top = bar?.getBoundingClientRect().top ?? window.innerHeight;
		document.documentElement.style.setProperty(
			'--lookup-sheet-space',
			`${Math.max(0, window.innerHeight - top)}px`
		);
	}

	$effect(() => {
		if (!bar) return;
		keepSpace();
		const observer = typeof ResizeObserver === 'function' ? new ResizeObserver(keepSpace) : null;
		observer?.observe(bar);
		// The phone's toolbars come and go, the screen turns: the space from the bar down changes with them.
		const visual = window.visualViewport;
		window.addEventListener('resize', keepSpace);
		visual?.addEventListener('resize', keepSpace);
		return () => {
			observer?.disconnect();
			window.removeEventListener('resize', keepSpace);
			visual?.removeEventListener('resize', keepSpace);
			document.documentElement.style.removeProperty('--lookup-sheet-space');
		};
	});

	// A new selection starts without the last one's status.
	const spanKey = $derived(
		lookup.picked ? `${lookup.picked.span.p}:${lookup.picked.span.start}:${lookup.picked.span.end}` : ''
	);
	$effect(() => {
		void spanKey;
		status = '';
		notice = '';
	});

	// A selection low on the screen scrolls up above the bar when the bar comes up, once: the page stays free to
	// scroll on, and the selection's handles are not fought. The room under the page's end comes first, for the last
	// line.
	let scrolled = false;
	$effect(() => {
		const el = bar;
		if (!el || scrolled) return;
		scrolled = true;
		untrack(() => {
			keepSpace();
			lookup.keepWordAbove(el.getBoundingClientRect().top);
		});
	});

	async function copy(): Promise<void> {
		const ok = await copyText(lookup.picked?.copy ?? '');
		// Emptied first, so a second Copy is read out again.
		status = '';
		await tick();
		status = ok ? t('reader.picked.copied') : t('reader.picked.copyFailed');
		// It has been read out; it does not stay over the page.
		clearTimeout(statusTimer);
		statusTimer = setTimeout(() => (status = ''), STATUS_MS);
	}

	// A highlight made: the bar has done its job. One that could not be made (still loading, too long) says why.
	async function highlight(marks: HighlightActions): Promise<void> {
		const mine = spanKey;
		const made = await marks.pick(marks.color);
		if (!made) notice = marks.notice;
		// A new selection made meanwhile keeps its bar.
		else if (spanKey === mine) lookup.dismissPicked(false);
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
		const ask = explain;
		if (ask)
			list.push({
				id: 'explain',
				label: t('reader.picked.explain'),
				icon: 'ai',
				onclick: () => {
					const at = lookup.picked;
					if (at) ask(sentenceAround(at.paragraph, at.span.start, at.span.end));
				}
			});
		const marks = highlighter;
		if (marks) {
			list.push({
				id: 'highlight',
				label: t('reader.picked.highlight'),
				icon: 'highlight',
				onclick: () => void highlight(marks)
			});
			const readAloud = marks.readAloud;
			if (readAloud)
				list.push({ id: 'listen', label: t('reader.picked.listen'), icon: 'sound', onclick: readAloud });
		}
		return list;
	});
</script>

<!-- A press anywhere on it (the status too) keeps the page's selection. -->
<div
	class="picked"
	data-lookup-popup
	data-picked-bar
	role="presentation"
	onpointerdown={(e) => e.preventDefault()}
	onmousedown={(e) => e.preventDefault()}
>
	<ActionBar label={t('reader.picked.label')} {actions} floating bind:element={bar} />
	<!-- Always there, so a status written into it is read out. -->
	<p class="said" class:empty={!status && !notice} role="status">
		{status}{#if !status && notice}<span aria-hidden="true">{notice}</span>{/if}
	</p>
</div>

<style>
	/* The status floats just above the bar. */
	.said {
		position: fixed;
		left: var(--space-3);
		right: var(--space-3);
		bottom: calc(max(var(--lookup-sheet-space, 0px), var(--safe-bottom)) + var(--space-2));
		z-index: calc(var(--layer-float) - 10);
		margin: 0;
		padding: var(--space-2) var(--space-3);
		border-radius: var(--radius-large);
		background: var(--panel);
		box-shadow: var(--shadow-float);
		font-size: var(--font-size-s);
		text-align: center;
	}
	.said.empty {
		padding: 0;
		box-shadow: none;
		clip-path: inset(50%);
	}
</style>
