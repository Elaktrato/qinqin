<script lang="ts">
	// A text field (v0.11.0 design §5, #355; boxed since the settings clean-up): a filled box with a full outline
	// (the --raised fill and a muted edge; a 2px edge in the focus colour when focused), 44px high with 17px text, so a field never
	// reads as a heading or a label. The label sits above in 14px, weight 600, in the text colour (or is visually
	// hidden, for a search field whose purpose the page already shows); the hint and the error are linked with
	// aria-describedby; an error also has a --bad bar (a cue that does not depend on the text colour).
	//
	// API: <Field label bind:value? type? hint? error? hideLabel? multiline? id? element? start? end? …rest />
	//   label      the field's name (t(…)); always present
	//   value      bindable string
	//   type       input type (default 'text'); ignored when multiline
	//   hint       help text under the field
	//   error      error text; sets aria-invalid
	//   hideLabel  keeps the label for assistive tech only
	//   multiline  a <textarea>
	//   start      a snippet inside the box before the text (SearchField's magnifier)
	//   end        a snippet inside the box after the text (a show-password or send IconButton)
	//   …rest      passed to the input (placeholder, autocomplete, required, …);
	//              the component's own id, invalid state and descriptions win
	import type { Snippet } from 'svelte';
	import type { HTMLInputAttributes } from 'svelte/elements';

	type Props = {
		label: string;
		value?: string;
		type?: string;
		hint?: string;
		error?: string;
		hideLabel?: boolean;
		multiline?: boolean;
		id?: string;
		element?: HTMLInputElement | HTMLTextAreaElement;
		start?: Snippet;
		end?: Snippet;
	} & Omit<HTMLInputAttributes, 'value' | 'type' | 'id'>;

	const uid = $props.id();
	let {
		label,
		value = $bindable(''),
		type = 'text',
		hint,
		error,
		hideLabel = false,
		multiline = false,
		id = `${uid}-input`,
		element = $bindable(),
		start,
		end,
		...rest
	}: Props = $props();

	$effect.pre(() => {
		if (import.meta.env.DEV && !label?.trim()) throw new Error('Field: `label` must not be empty');
	});

	const hintId = $derived(`${id}-hint`);
	const errorId = $derived(`${id}-error`);
	// The hint and error, then any description the caller passes.
	const describedby = $derived(
		[hint ? hintId : '', error ? errorId : '', rest['aria-describedby'] ?? ''].filter(Boolean).join(' ') ||
			undefined
	);
</script>

<div class="field" class:invalid={!!error}>
	<label for={id} class={hideLabel ? 'visually-hidden' : 'label'}>{label}</label>
	<div class="control" class:adorned={!!(start || end)}>
		{#if start}<span class="adorn">{@render start()}</span>{/if}
		{#if multiline}
			<textarea
				{...rest as Record<string, unknown>}
				bind:this={element}
				{id}
				bind:value
				aria-invalid={error ? 'true' : undefined}
				aria-describedby={describedby}></textarea>
		{:else}
			<input
				{...rest}
				bind:this={element}
				{id}
				{type}
				bind:value
				aria-invalid={error ? 'true' : undefined}
				aria-describedby={describedby}
			/>
		{/if}
		{#if end}<span class="adorn">{@render end()}</span>{/if}
	</div>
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
	/* The box: the control holds the input and its adornments, so a magnifier or a show-password button sits inside. */
	.control {
		display: flex;
		align-items: stretch;
		min-width: 0;
		box-sizing: border-box;
		padding-inline: var(--space-3);
		border: 1px solid color-mix(in srgb, var(--readable-muted) 60%, var(--line));
		border-radius: var(--radius);
		background: var(--raised);
		transition: border-color var(--motion-fast) var(--ease-standard);
	}
	input,
	textarea {
		flex: 1;
		box-sizing: border-box;
		width: 100%;
		min-width: 0;
		min-height: var(--hit);
		padding: var(--space-2) 0;
		border: 0;
		border-radius: 0;
		background: transparent;
		color: var(--text);
		font: inherit;
		font-size: 1.0625rem;
		line-height: var(--line-body);
	}
	.adorn {
		flex: none;
		display: inline-flex;
		align-items: center;
		color: var(--readable-muted);
	}
	.adorn:first-child {
		padding-inline-end: var(--space-2);
	}
	.adorn:last-child:not(:first-child) {
		margin-inline-end: calc(-1 * var(--space-2));
	}
	textarea {
		min-height: 5rem;
		resize: vertical;
	}
	input::placeholder,
	textarea::placeholder {
		color: var(--readable-muted);
	}
	/* Focus: the edge becomes a 2px line in the focus colour all round (the accent, or the text colour where the accent is too faint). */
	input:focus,
	textarea:focus {
		outline: none;
	}
	.control:focus-within {
		border-color: var(--focus-colour);
		outline: 2px solid var(--focus-colour);
		outline-offset: -1px;
	}
	/* An adornment's own button keeps its focus ring; the edge already shows focus. */
	.invalid .control {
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
		.control {
			transition: none;
		}
	}
	@media (forced-colors: active) {
		.control {
			border-color: CanvasText;
		}
		.control:focus-within {
			outline: 2px solid Highlight;
			outline-offset: 2px;
		}
	}
</style>
