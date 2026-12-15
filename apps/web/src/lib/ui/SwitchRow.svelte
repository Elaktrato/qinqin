<script lang="ts">
	// A switch row (design §5, §9): the whole row is one switch (role="switch", aria-checked), a label (15px, 600)
	// with an optional sub line, and the 44×26 track with a 20px knob at the end: the accent with --on-accent knob
	// when on, --line with a --panel knob when off. The knob's side says the state too (never colour alone).
	//
	// API: <SwitchRow label sub? value? bind:checked disabled? onchange? />
	//   value  a short muted value before the switch (Start's mix-in counts: "58"), part of the switch's name
	let {
		label,
		sub,
		value,
		checked = $bindable(false),
		disabled = false,
		onchange
	}: {
		label: string;
		sub?: string;
		value?: string;
		checked?: boolean;
		disabled?: boolean;
		onchange?: (checked: boolean) => void;
	} = $props();

	function toggle(): void {
		if (disabled) return;
		checked = !checked;
		onchange?.(checked);
	}
</script>

<button
	type="button"
	class="switch-row"
	role="switch"
	aria-checked={checked ? 'true' : 'false'}
	{disabled}
	onclick={toggle}
>
	<span class="text">
		<span class="label">{label}</span>
		{#if sub}<span class="sub">{sub}</span>{/if}
	</span>
	{#if value}<span class="value">{value}</span>{/if}
	<span class="track" aria-hidden="true"><span class="knob"></span></span>
</button>

<style>
	.switch-row {
		box-sizing: border-box;
		display: flex;
		align-items: center;
		gap: var(--space-3);
		width: 100%;
		min-height: calc(var(--row-min) + 0.5rem);
		padding: var(--space-2) 0;
		border: 0;
		border-bottom: 1px solid var(--hair);
		background: transparent;
		color: var(--text);
		font: inherit;
		text-align: start;
		cursor: pointer;
	}
	.switch-row:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	/* A word that does not fit beside the value and the switch is hyphenated, not split anywhere (#489). */
	.text {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 0;
		hyphens: auto;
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
	.value {
		flex: none;
		font-size: var(--font-size-s);
		font-weight: var(--weight-strong);
		font-variant-numeric: tabular-nums;
		color: var(--readable-muted);
	}
	.track {
		flex: none;
		box-sizing: border-box;
		display: flex;
		align-items: center;
		width: 2.75rem;
		height: 1.625rem;
		padding: 3px;
		border-radius: 0.8125rem;
		background: var(--line);
		transition: background-color var(--motion-fast) var(--ease-standard);
	}
	.knob {
		width: 1.25rem;
		height: 1.25rem;
		border-radius: 50%;
		background: var(--panel);
		transition: translate var(--motion-fast) var(--ease-standard);
	}
	[aria-checked='true'] .track {
		background: var(--accent);
	}
	[aria-checked='true'] .knob {
		background: var(--on-accent);
		translate: 1.125rem 0;
	}
	:global([dir='rtl']) [aria-checked='true'] .knob {
		translate: -1.125rem 0;
	}
	.switch-row:disabled {
		cursor: not-allowed;
	}
	.switch-row:disabled .label {
		color: var(--readable-muted);
	}
	@media (forced-colors: active) {
		.track {
			border: 1px solid CanvasText;
			background: Canvas;
		}
		.knob,
		[aria-checked='true'] .knob {
			background: CanvasText;
		}
		[aria-checked='true'] .track {
			background: Highlight;
		}
	}
</style>
