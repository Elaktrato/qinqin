<script lang="ts">
	// A slider row (design §5, §9): the label at the start and the value in the accent at the end (15px, 800), a
	// full-width native range under them (the accent), and an optional note under it that may change with the
	// value ("Fewer reviews, more forgetting"). The native input keeps the keyboard and the screen-reader value;
	// `format` gives aria-valuetext.
	//
	// API: <SliderRow label bind:value min max step? format? note? onchange? />
	let {
		label,
		value = $bindable(0),
		min,
		max,
		step = 1,
		format = (n: number) => String(n),
		note,
		onchange
	}: {
		label: string;
		value?: number;
		min: number;
		max: number;
		step?: number;
		format?: (n: number) => string;
		note?: string;
		onchange?: (value: number) => void;
	} = $props();

	const uid = $props.id();
</script>

<div class="slider-row">
	<div class="head">
		<label class="label" for="{uid}-r">{label}</label>
		<span class="value" aria-hidden="true">{format(value)}</span>
	</div>
	<input
		id="{uid}-r"
		type="range"
		{min}
		{max}
		{step}
		bind:value
		aria-valuetext={format(value)}
		aria-describedby={note ? `${uid}-n` : undefined}
		onchange={() => onchange?.(value)}
	/>
	{#if note}<p class="note" id="{uid}-n">{note}</p>{/if}
</div>

<style>
	.slider-row {
		display: grid;
		gap: var(--space-2);
		padding: var(--space-3) 0;
		border-bottom: 1px solid var(--hair);
	}
	.head {
		display: flex;
		justify-content: space-between;
		gap: var(--space-3);
	}
	.label {
		font-size: 0.9375rem;
		font-weight: var(--weight-strong);
	}
	.value {
		font-size: 0.9375rem;
		font-weight: var(--weight-heavy);
		color: var(--reading-accent);
		font-variant-numeric: tabular-nums;
	}
	input {
		width: 100%;
		min-height: var(--hit);
		margin: 0;
		accent-color: var(--accent);
		cursor: pointer;
	}
	input:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.note {
		margin: 0;
		font-size: var(--font-size-xs);
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
</style>
