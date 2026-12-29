<script lang="ts">
	// A select, boxed like Field (a filled box with a full edge, so it never
	// reads as a heading or a label). The native control and its arrow are
	// kept; only the box, label and helper text follow the base components. The Field API, so a page swaps one
	// for the other.
	//
	// API: <Select label bind:value? options hint? error? hideLabel? id? …rest />
	//   label      the field's name (t(…)); always present
	//   value      bindable string
	//   options    { value, label }[] (rendered first)
	//   groups     { id?, label, options }[] (rendered after `options`, as optgroups)
	//   hint       help text under the field
	//   error      error text; sets aria-invalid
	//   hideLabel  keeps the label for assistive tech only
	//   …rest      passed to the <select> (disabled, required, …);
	//              the component's own id, invalid state and descriptions win
	import type { HTMLSelectAttributes } from 'svelte/elements';

	interface Option {
		value: string;
		label: string;
		disabled?: boolean;
	}

	type Props = {
		label: string;
		value?: string;
		options?: readonly Option[];
		groups?: readonly { id?: string; label: string; options: readonly Option[] }[];
		hint?: string;
		error?: string;
		hideLabel?: boolean;
		id?: string;
		element?: HTMLSelectElement;
	} & Omit<HTMLSelectAttributes, 'value' | 'id'>;

	const uid = $props.id();
	let {
		label,
		value = $bindable(''),
		options = [],
		groups = [],
		hint,
		error,
		hideLabel = false,
		id = `${uid}-select`,
		element = $bindable(),
		...rest
	}: Props = $props();

	$effect.pre(() => {
		if (import.meta.env.DEV && !label?.trim()) throw new Error('Select: `label` must not be empty');
	});

	const hintId = $derived(`${id}-hint`);
	const errorId = $derived(`${id}-error`);
	const describedby = $derived(
		[hint ? hintId : '', error ? errorId : '', rest['aria-describedby'] ?? ''].filter(Boolean).join(' ') ||
			undefined
	);
</script>

<div class="field" class:invalid={!!error}>
	<label for={id} class={hideLabel ? 'visually-hidden' : 'label'}>{label}</label>
	<select
		{...rest}
		bind:this={element}
		{id}
		bind:value
		aria-invalid={error ? 'true' : undefined}
		aria-describedby={describedby}
	>
		{#each options as option (option.value)}
			<option value={option.value} disabled={option.disabled}>{option.label}</option>
		{/each}
		{#each groups as group (group.id ?? group.label)}
			<optgroup label={group.label}>
				{#each group.options as option (option.value)}
					<option value={option.value} disabled={option.disabled}>{option.label}</option>
				{/each}
			</optgroup>
		{/each}
	</select>
	{#if hint}<p class="hint" id={hintId}>{hint}</p>{/if}
	{#if error}<p class="error" id={errorId} role="alert">{error}</p>{/if}
</div>

<style>
	.field {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
	}
	.label {
		font-size: var(--font-size-s);
		font-weight: var(--weight-strong);
		color: var(--text);
	}
	/* A box like Field's: the --raised fill and a muted edge all round, a 2px edge in the focus colour when focused. */
	select {
		box-sizing: border-box;
		width: 100%;
		min-height: var(--hit);
		padding: var(--space-2) var(--space-3);
		border: 1px solid color-mix(in srgb, var(--readable-muted) 60%, var(--line));
		border-radius: var(--radius);
		background: var(--raised);
		color: var(--text);
		font: inherit;
		font-size: 1.0625rem;
		line-height: var(--line-body);
		transition: border-color var(--motion-fast) var(--ease-standard);
	}
	/* The native arrow stays (no custom popup): the control is a select. */
	select:focus {
		border-color: var(--focus-colour);
		outline: 2px solid var(--focus-colour);
		outline-offset: -1px;
	}
	.invalid select {
		border-color: var(--bad);
	}
	.hint,
	.error {
		margin: 0;
		font-size: var(--font-size-label);
	}
	.hint {
		color: var(--readable-muted);
	}
	.error {
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
	}
	@media (prefers-reduced-motion: reduce) {
		select {
			transition: none;
		}
	}
	@media (forced-colors: active) {
		select {
			color: CanvasText;
			border-color: CanvasText;
		}
		select:focus {
			outline: 2px solid Highlight;
			outline-offset: 2px;
			box-shadow: none;
		}
	}
</style>
