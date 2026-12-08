<script lang="ts">
	// The progress line (v0.11.0 design §9; Session, LessonStep, Setup): a 6px rounded line in the accent over a --hair
	// track. Three looks from one part: a continuous line (`value` of `max`: a session's 7 of 20), segments (`steps`:
	// a lesson's 4 steps, the done ones filled) and dots (`steps` with `dots`: setup, the current step a wider
	// pill). A progressbar with its value in words (`text`, e.g. "7 of 20"), optionally shown beside it.
	//
	// API: <ProgressLine label value max steps? dots? text? showText? />
	//   value / max  the progress (steps: the current step, 1-based)
	//   steps        draw max segments instead of one line
	//   dots         the steps as dots, the current one a 22px pill (needs steps)
	//   text         aria-valuetext and the visible count ("7/20", "2 of 4")
	//   showText     show `text` at the end
	let {
		label,
		value,
		max,
		steps = false,
		dots = false,
		text,
		showText = false
	}: {
		label: string;
		value: number;
		max: number;
		steps?: boolean;
		dots?: boolean;
		text?: string;
		showText?: boolean;
	} = $props();

	const v = $derived(Math.max(0, Math.min(max, value)));
	const pct = $derived(max > 0 ? (v / max) * 100 : 0);
	const parts = $derived(Array.from({ length: Math.max(0, max) }, (_, i) => i + 1));
</script>

<div class="progress-line">
	<div
		class="bar"
		class:segmented={steps && !dots}
		class:dots={steps && dots}
		role="progressbar"
		aria-label={label}
		aria-valuemin={steps ? 1 : 0}
		aria-valuemax={max}
		aria-valuenow={v}
		aria-valuetext={text}
	>
		{#if steps}
			{#each parts as n (n)}<span class="seg" class:done={n <= v} class:current={n === v}></span>{/each}
		{:else}
			<span class="fill" style:width="{pct}%"></span>
		{/if}
	</div>
	{#if showText && text}<span class="text" aria-hidden="true">{text}</span>{/if}
</div>

<style>
	.progress-line {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-width: 0;
	}
	.bar {
		flex: 1;
		display: flex;
		height: 6px;
		border-radius: 3px;
		background: var(--hair);
		overflow: hidden;
	}
	.fill {
		height: 100%;
		border-radius: 3px;
		background: var(--accent);
		transition: width var(--motion-medium) var(--ease-standard);
	}
	.segmented,
	.dots {
		gap: var(--space-1);
		background: none;
		overflow: visible;
	}
	.dots {
		justify-content: center;
		gap: 0.375rem;
	}
	.seg {
		flex: 1;
		height: 6px;
		border-radius: 3px;
		background: var(--hair);
	}
	.dots .seg {
		flex: none;
		width: 6px;
		transition: width var(--motion-medium) var(--ease-standard);
	}
	.dots .seg.current {
		width: 22px;
	}
	.seg.done {
		background: var(--accent);
	}
	.text {
		flex: none;
		min-width: 2.5rem;
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
		text-align: end;
		font-variant-numeric: tabular-nums;
	}
	@media (forced-colors: active) {
		.bar,
		.seg {
			border: 1px solid CanvasText;
		}
		.fill,
		.seg.done {
			background: Highlight;
		}
	}
</style>
