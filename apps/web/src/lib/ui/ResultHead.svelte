<script lang="ts">
	// The head of a result or done view (v0.11.0 design §5, §9; RoundDone, LessonDone, CourseResult, CoursePlacement,
	// CourseNext boards): an optional kicker (13px, bold, muted, sentence case — only section headings are upper case: what was taken, "Unit 4 test"), the title as the
	// view's h1 (28px, 800: "Round done", "Passed · 85 %"), a muted line under it ("Tone pairs · 16 of 20 right") and an
	// optional score line (a ProgressLine with its value in words). Centred for a done view, at the start for a result
	// that is read like a page.
	//
	// API: <ResultHead title kicker? line? score? align? level? bind:heading? />
	//   level    the title's heading level: 1 (default, the view's heading) | 2 (a result inside a page: CourseNext)
	//   score    { value, max, text } — the line's value and its words ("16 of 20 right")
	//   align    'center' (default) | 'start'
	//   heading  bindable: the h1 (tabindex -1), so a view change can move focus to it
	import ProgressLine from './ProgressLine.svelte';

	let {
		title,
		kicker,
		line,
		score,
		align = 'center',
		level = 1,
		heading = $bindable()
	}: {
		title: string;
		kicker?: string;
		line?: string;
		score?: { value: number; max: number; text: string };
		align?: 'center' | 'start';
		level?: 1 | 2;
		heading?: HTMLElement | null;
	} = $props();
</script>

<header class="result-head" class:start={align === 'start'}>
	{#if kicker}<p class="kicker">{kicker}</p>{/if}
	<svelte:element this={level === 2 ? 'h2' : 'h1'} class="title" tabindex="-1" bind:this={heading}>
		{title}
	</svelte:element>
	{#if line}<p class="line">{line}</p>{/if}
	{#if score}
		<div class="score"><ProgressLine label={title} value={score.value} max={score.max} text={score.text} /></div>
	{/if}
</header>

<style>
	.result-head {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-1);
		margin-block: var(--space-6) var(--space-2);
		text-align: center;
	}
	.result-head.start {
		align-items: stretch;
		margin-block-start: 0;
		text-align: start;
	}
	.kicker {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-label);
		font-weight: var(--weight-bold);
	}
	.title {
		margin: 0;
		font-size: var(--font-size-xxl);
		font-weight: var(--weight-heavy);
		line-height: var(--line-tight);
		overflow-wrap: anywhere;
	}
	.title:focus {
		outline: none;
	}
	.line {
		margin: 0;
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.score {
		align-self: stretch;
		margin-top: var(--space-3);
	}
</style>
