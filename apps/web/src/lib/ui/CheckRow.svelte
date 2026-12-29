<script lang="ts">
	// A check row (v0.11.0 design §5, §9; the Lookups board; #361): the whole row is one checkbox — an 18px box
	// (a --line ring; checked: the accent fill with a tick in --on-accent), the label, a line beside it, a muted sub
	// line and a short value at the end (muted, or the accent where it marks something to act on; the text says it
	// too). The tick says the state besides the colour. A native checkbox under the drawing, named by the label and
	// described by the rest. A `trail` sits outside the checkbox at the row's end (an open link), with its own name.
	//
	// API: <CheckRow label bind:checked word? lang? text? sub? value? tone? disabled? onchange? trail? />
	//   word   the label is a word of the studied language: the CJK font at the dictionary row's size
	//   lang   the label's language
	//   text   a line beside the label (a meaning); sub a muted line under it (where, how often)
	//   value  a short value at the end; tone 'muted' (default) | 'accent'
	import type { Snippet } from 'svelte';
	import Icon from './Icon.svelte';

	let {
		label,
		checked = $bindable(false),
		word = false,
		lang,
		text,
		sub,
		value,
		tone = 'muted',
		disabled = false,
		onchange,
		trail
	}: {
		label: string;
		checked?: boolean;
		word?: boolean;
		lang?: string;
		text?: string;
		sub?: string;
		value?: string;
		tone?: 'muted' | 'accent';
		disabled?: boolean;
		onchange?: (checked: boolean) => void;
		trail?: Snippet;
	} = $props();

	const uid = $props.id();
	const described = $derived(
		[text ? `${uid}-t` : '', sub ? `${uid}-s` : '', value ? `${uid}-v` : ''].filter(Boolean).join(' ') || undefined
	);
</script>

<div class="check-row" class:checked class:disabled>
	<label class="hit" class:stack={!text && sub}>
		<span class="box">
			<input
				type="checkbox"
				bind:checked
				{disabled}
				aria-label={label}
				aria-describedby={described}
				onchange={() => onchange?.(checked)}
			/>
			{#if checked}<span class="tick" aria-hidden="true"><Icon name="check" size={14} /></span>{/if}
		</span>
		<span class="label" class:word {lang}>{label}</span>
		<span class="text">
			{#if text}<span class="line" id="{uid}-t">{text}</span>{/if}
			{#if sub}<span class="sub" id="{uid}-s">{sub}</span>{/if}
		</span>
		{#if value}<span class="value {tone}" id="{uid}-v">{value}</span>{/if}
	</label>
	{#if trail}<span class="trail">{@render trail()}</span>{/if}
</div>

<style>
	.check-row {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		min-height: var(--row-min);
		border-bottom: 1px solid var(--hair);
	}
	.hit {
		flex: 1 1 auto;
		min-width: 0;
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-height: calc(var(--row-min) + 0.5rem);
		padding: var(--space-2) 0;
		color: var(--text);
		cursor: pointer;
	}
	/* Only a sub (no line beside the label): it goes under the label, full width, rather than squeezed beside it. */
	.hit.stack {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		column-gap: var(--space-3);
		row-gap: calc(var(--space-1) / 2);
	}
	.stack .box {
		grid-row: 1;
	}
	.stack .label {
		grid-column: 2;
	}
	.stack .text {
		grid-column: 2;
		grid-row: 2;
	}
	.stack .value {
		grid-column: 3;
		grid-row: 1 / span 2;
	}
	.disabled .hit {
		cursor: not-allowed;
		color: var(--readable-muted);
	}
	.box {
		position: relative;
		flex: none;
		display: flex;
		align-items: center;
		justify-content: center;
		box-sizing: border-box;
		width: 1.125rem;
		height: 1.125rem;
		border: var(--outline-width) solid var(--line);
		border-radius: calc(var(--radius) / 2);
		color: var(--on-accent);
	}
	.checked .box {
		border-color: var(--accent);
		background: var(--accent);
	}
	/* The native box stays in the tree for every reader; the row is its drawing (a 44px target: the whole row). */
	input {
		position: absolute;
		inset: -0.75rem;
		inline-size: auto;
		block-size: auto;
		margin: 0;
		border: 0;
		appearance: none;
		opacity: 0;
		cursor: inherit;
	}
	.hit:has(input:focus-visible) {
		outline: var(--focus-ring);
		outline-offset: calc(-1 * var(--focus-ring-offset));
	}
	.label {
		flex: none;
		max-width: 50%;
		font-size: var(--font-size-m);
		font-weight: var(--weight-strong);
		overflow-wrap: anywhere;
	}
	.label.word {
		min-width: 3.625rem;
		font-family: var(--font-hanzi);
		font-size: calc(var(--font-size-l) * min(var(--study-scale, 1), 1.5));
		font-weight: var(--weight-medium);
		line-height: 1.15;
	}
	.text {
		flex: 1 1 auto;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: calc(var(--space-1) / 4);
	}
	.line {
		font-size: var(--font-size-s);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.sub {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.value {
		flex: none;
		font-size: var(--font-size-xs);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	.value.accent {
		color: var(--reading-accent);
	}
	.tick {
		position: absolute;
		inset: 0;
		display: flex;
		align-items: center;
		justify-content: center;
		pointer-events: none;
	}
	/* A bolder tick than the interface icons: at 14px their 1.5 stroke is under a pixel. */
	.tick :global(svg) {
		stroke-width: 3.5;
	}
	.trail {
		flex: none;
		display: flex;
	}
	@media (forced-colors: active) {
		.box {
			border-color: CanvasText;
		}
		.checked .box {
			background: Highlight;
			color: HighlightText;
		}
	}
</style>
