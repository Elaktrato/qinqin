<script lang="ts">
	// A stepper row (design §5, §9): a label with an optional sub line, then round minus and plus buttons (36px
	// drawn, 44px to touch) around a big number (17px, 800). The number is a live region, so a change is read out;
	// the buttons are named ("Fewer: New words a day"), disabled at the ends. Arrow keys on a button step too.
	//
	// API: <Stepper label sub? bind:value min max step? format? lessLabel moreLabel onchange? />
	//   format     how the number reads (default: the number); also its accessible text
	//   lessLabel  the minus button's name (t(…), e.g. "Fewer"); the label is appended for context
	//   moreLabel  the plus button's name
	import Icon from './Icon.svelte';

	let {
		label,
		sub,
		value = $bindable(0),
		min,
		max,
		step = 1,
		format = (n: number) => String(n),
		lessLabel,
		moreLabel,
		onchange
	}: {
		label: string;
		sub?: string;
		value?: number;
		min: number;
		max: number;
		step?: number;
		format?: (n: number) => string;
		lessLabel: string;
		moreLabel: string;
		onchange?: (value: number) => void;
	} = $props();

	const uid = $props.id();

	function set(next: number): void {
		const v = Math.min(max, Math.max(min, next));
		if (v === value) return;
		value = v;
		onchange?.(v);
	}

	function onkeydown(e: KeyboardEvent): void {
		if (e.key === 'ArrowUp' || e.key === 'ArrowRight') set(value + step);
		else if (e.key === 'ArrowDown' || e.key === 'ArrowLeft') set(value - step);
		else return;
		e.preventDefault();
	}
</script>

<div class="stepper" role="group" aria-labelledby="{uid}-l">
	<span class="text">
		<span class="label" id="{uid}-l">{label}</span>
		{#if sub}<span class="sub">{sub}</span>{/if}
	</span>
	<button
		type="button"
		class="step"
		aria-label="{lessLabel}: {label}"
		disabled={value <= min}
		onclick={() => set(value - step)}
		{onkeydown}><Icon name="minus" size="m" /></button
	>
	<output class="value" aria-live="polite" aria-atomic="true">{format(value)}</output>
	<button
		type="button"
		class="step"
		aria-label="{moreLabel}: {label}"
		disabled={value >= max}
		onclick={() => set(value + step)}
		{onkeydown}><Icon name="add" size="m" /></button
	>
</div>

<style>
	.stepper {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: calc(var(--row-min) + 0.5rem);
		border-bottom: 1px solid var(--hair);
	}
	.text {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 1px;
		min-width: 0;
	}
	.label {
		font-size: 0.9375rem;
		font-weight: var(--weight-strong);
	}
	.sub {
		font-size: var(--font-size-xs);
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
	/* 36px drawn inside a 44px target: the transparent margin is part of the button. */
	.step {
		position: relative;
		flex: none;
		box-sizing: border-box;
		display: grid;
		place-items: center;
		width: var(--hit);
		height: var(--hit);
		padding: 0;
		border: 0;
		border-radius: 50%;
		background: transparent;
		color: var(--text);
		cursor: pointer;
	}
	.step::before {
		content: '';
		position: absolute;
		inset: 0.25rem;
		border: var(--outline-width) solid var(--line);
		border-radius: 50%;
	}
	.step:focus-visible {
		outline: var(--focus-ring);
		outline-offset: calc(-1 * var(--focus-ring-offset));
	}
	.step:disabled {
		color: var(--readable-muted);
		cursor: not-allowed;
	}
	.value {
		min-width: 2.5rem;
		font-size: 1.0625rem;
		font-weight: var(--weight-heavy);
		font-variant-numeric: tabular-nums;
		text-align: center;
	}
	@media (forced-colors: active) {
		.step::before {
			border-color: ButtonText;
		}
		.step:disabled {
			color: GrayText;
		}
	}
</style>
