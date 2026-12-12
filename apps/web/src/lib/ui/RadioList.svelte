<script lang="ts">
	// A radio list (design §5, §9): one choice from a few options, each a full-width row with a 20px ring and a 10px
	// accent dot when chosen, the label (15px; 700 when chosen) and an optional sub line. A radiogroup with roving
	// focus: arrow keys move and choose, Tab enters on the chosen option (WAI-ARIA radio group).
	//
	// API: <RadioList label bind:value options onchange? />
	//   label    the group's accessible name (t(…)); usually the section heading above says it too
	//   options  { value, label, sub?, disabled? }[]
	type Option = { value: string; label: string; sub?: string; disabled?: boolean };
	let {
		label,
		value = $bindable(''),
		options,
		onchange
	}: { label: string; value?: string; options: Option[]; onchange?: (value: string) => void } = $props();

	let buttons = $state<(HTMLButtonElement | null)[]>([]);
	const enabled = $derived(options.filter((o) => !o.disabled));
	const focusValue = $derived(enabled.some((o) => o.value === value) ? value : enabled[0]?.value);

	function pick(next: string): void {
		if (next === value) return;
		value = next;
		onchange?.(next);
	}

	function onkeydown(e: KeyboardEvent): void {
		const step =
			e.key === 'ArrowDown' || e.key === 'ArrowRight' ? 1 : e.key === 'ArrowUp' || e.key === 'ArrowLeft' ? -1 : 0;
		if (!step || enabled.length === 0) return;
		e.preventDefault();
		const at = enabled.findIndex((o) => o.value === focusValue);
		const next = enabled[(at + step + enabled.length) % enabled.length];
		pick(next.value);
		buttons[options.indexOf(next)]?.focus();
	}
</script>

<div class="radio-list" role="radiogroup" aria-label={label} tabindex="-1" {onkeydown}>
	{#each options as option, i (option.value)}
		<button
			type="button"
			role="radio"
			class="option"
			aria-checked={option.value === value ? 'true' : 'false'}
			tabindex={option.value === focusValue ? 0 : -1}
			disabled={option.disabled}
			bind:this={buttons[i]}
			onclick={() => pick(option.value)}
		>
			<span class="ring" aria-hidden="true"><span class="dot"></span></span>
			<span class="text">
				<span class="label">{option.label}</span>
				{#if option.sub}<span class="sub">{option.sub}</span>{/if}
			</span>
		</button>
	{/each}
</div>

<style>
	.radio-list {
		display: grid;
	}
	.radio-list:focus {
		outline: none;
	}
	.option {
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
	.option:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.ring {
		flex: none;
		box-sizing: border-box;
		display: grid;
		place-items: center;
		width: 1.25rem;
		height: 1.25rem;
		border: 2px solid var(--line);
		border-radius: 50%;
	}
	.dot {
		width: 0.625rem;
		height: 0.625rem;
		border-radius: 50%;
	}
	[aria-checked='true'] .ring {
		border-color: var(--accent);
	}
	[aria-checked='true'] .dot {
		background: var(--accent);
	}
	.text {
		display: flex;
		flex-direction: column;
		gap: 1px;
		min-width: 0;
	}
	.label {
		font-size: 0.9375rem;
		font-weight: var(--weight-medium);
	}
	[aria-checked='true'] .label {
		font-weight: var(--weight-bold);
	}
	.sub {
		font-size: var(--font-size-xs);
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
	.option:disabled {
		cursor: not-allowed;
	}
	.option:disabled .label {
		color: var(--readable-muted);
	}
	@media (forced-colors: active) {
		.ring,
		[aria-checked='true'] .ring {
			border-color: CanvasText;
		}
		[aria-checked='true'] .dot {
			background: Highlight;
		}
	}
</style>
