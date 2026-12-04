<script lang="ts">
	// The inline underline choice (design §5, §9): a small one-of choice inside a row ("New cards come: Mixed ·
	// After reviews · Before"), the label at the start and the options at the end, the chosen one in the accent
	// with a 2.5px underline and weight 700, the rest muted. Also the segmented control of the library. A
	// radiogroup with roving focus (arrow keys move and choose). Wraps under the label when it does not fit.
	//
	// API: <InlineChoice label bind:value options onchange? hideLabel? />
	//   label      the row's label and the group's accessible name
	//   options    { value, label }[]
	//   hideLabel  no visible label (the choice stands alone, e.g. under a heading)
	type Option = { value: string; label: string };
	let {
		label,
		value = $bindable(''),
		options,
		hideLabel = false,
		onchange
	}: { label: string; value?: string; options: Option[]; hideLabel?: boolean; onchange?: (value: string) => void } =
		$props();

	const uid = $props.id();
	let buttons = $state<(HTMLButtonElement | null)[]>([]);
	const focusValue = $derived(options.some((o) => o.value === value) ? value : options[0]?.value);

	function pick(next: string): void {
		if (next === value) return;
		value = next;
		onchange?.(next);
	}

	function onkeydown(e: KeyboardEvent): void {
		const rtl = (e.currentTarget as HTMLElement).matches(':dir(rtl)');
		const fwd = rtl ? 'ArrowLeft' : 'ArrowRight';
		const back = rtl ? 'ArrowRight' : 'ArrowLeft';
		const step = e.key === fwd || e.key === 'ArrowDown' ? 1 : e.key === back || e.key === 'ArrowUp' ? -1 : 0;
		if (!step || options.length === 0) return;
		e.preventDefault();
		const at = options.findIndex((o) => o.value === focusValue);
		const i = (at + step + options.length) % options.length;
		pick(options[i].value);
		buttons[i]?.focus();
	}
</script>

<div class="inline-choice" class:bare={hideLabel}>
	{#if !hideLabel}<span class="label" id="{uid}-l">{label}</span>{/if}
	<div
		class="options"
		role="radiogroup"
		aria-label={hideLabel ? label : undefined}
		aria-labelledby={hideLabel ? undefined : `${uid}-l`}
		tabindex="-1"
		{onkeydown}
	>
		{#each options as option, i (option.value)}
			<button
				type="button"
				role="radio"
				class="option"
				aria-checked={option.value === value ? 'true' : 'false'}
				tabindex={option.value === focusValue ? 0 : -1}
				bind:this={buttons[i]}
				onclick={() => pick(option.value)}>{option.label}</button
			>
		{/each}
	</div>
</div>

<style>
	.inline-choice {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0 var(--space-3);
		min-height: calc(var(--row-min) + 0.25rem);
		border-bottom: 1px solid var(--hair);
	}
	.bare {
		border-bottom: 0;
	}
	.label {
		font-size: 0.9375rem;
		font-weight: var(--weight-strong);
	}
	.options {
		display: flex;
		flex-wrap: wrap;
		gap: 0 0.875rem;
	}
	.options:focus {
		outline: none;
	}
	.option {
		min-height: var(--hit);
		padding: 0 0 2.5px;
		border: 0;
		border-radius: 0;
		background: transparent;
		color: var(--readable-muted);
		font: inherit;
		font-size: var(--font-size-s);
		font-weight: var(--weight-strong);
		cursor: pointer;
	}
	/* The underline replaces the bottom padding, so nothing moves. */
	.option[aria-checked='true'] {
		padding-bottom: 0;
		border-bottom: 2.5px solid var(--accent);
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
	}
	.option:hover:not([aria-checked='true']) {
		color: var(--text);
	}
	.option:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	@media (forced-colors: active) {
		.option[aria-checked='true'] {
			border-bottom-color: Highlight;
		}
	}
</style>
