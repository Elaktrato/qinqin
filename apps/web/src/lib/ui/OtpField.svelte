<script lang="ts">
	// A one-time-code field (v0.11.0 design §5; TwoStepSignIn, SignInCode, TwoStepSetup boards; #368): six cells with
	// a 2px underline and the digits in 24px, 800 — a typed digit's line in the text colour, the next cell's in the
	// accent while the field has focus, the rest in --line. Under the drawing is ONE real input over the whole row
	// (its text and caret transparent), so pasting "123 456", the phone's one-time-code autofill, an IME and a screen
	// reader all work on a plain text field; the cells are aria-hidden. The label is for assistive tech (the screen's
	// sentence above already says what to type).
	//
	// API: <OtpField label bind:value length? clean? error? id? element? …rest />
	//   length  the number of cells (default 6)
	//   clean   (input, composing) => the value to keep (default: digits only, cut to length); the caller's own rule
	//           (lib/account/otpInput reconcileOtp) keeps an IME's composition intact
	//   error   the error text under the row; sets aria-invalid
	//   …rest   passed to the input (name, autocomplete, inputmode, required, …)
	import type { HTMLInputAttributes } from 'svelte/elements';

	type Props = {
		label: string;
		value?: string;
		length?: number;
		clean?: (input: HTMLInputElement, composing: boolean) => string;
		error?: string;
		id?: string;
		element?: HTMLInputElement;
	} & Omit<HTMLInputAttributes, 'value' | 'type' | 'id' | 'maxlength'>;

	const uid = $props.id();
	let {
		label,
		value = $bindable(''),
		length = 6,
		clean,
		error,
		id = `${uid}-otp`,
		element = $bindable(),
		...rest
	}: Props = $props();

	let focused = $state(false);
	const cells = $derived(Array.from({ length }, (_, i) => value[i] ?? ''));
	const current = $derived(Math.min(value.length, length - 1));

	function take(input: HTMLInputElement, composing: boolean): void {
		const next = clean
			? clean(input, composing)
			: input.value.normalize('NFKC').replace(/\D/g, '').slice(0, length);
		if (!composing && input.value !== next) input.value = next;
		value = next;
	}
</script>

<div class="otp" class:invalid={!!error}>
	<label for={id} class="visually-hidden">{label}</label>
	<div class="row" style:--cells={length}>
		{#each cells as cell, i (i)}
			<span
				class="cell"
				class:filled={cell !== ''}
				class:current={focused && i === current && value.length < length}
				aria-hidden="true"
			>
				{cell}
			</span>
		{/each}
		<input
			inputmode="numeric"
			autocomplete="one-time-code"
			{...rest}
			bind:this={element}
			{id}
			type="text"
			{value}
			maxlength={length}
			spellcheck="false"
			aria-invalid={error ? 'true' : undefined}
			aria-describedby={error ? `${id}-error` : undefined}
			oninput={(e) => take(e.currentTarget, (e as unknown as InputEvent).isComposing === true)}
			oncompositionend={(e) => take(e.currentTarget, false)}
			onfocus={() => (focused = true)}
			onblur={() => (focused = false)}
		/>
	</div>
	{#if error}<p class="error" id="{id}-error" role="alert">{error}</p>{/if}
</div>

<style>
	.otp {
		display: grid;
		gap: var(--space-2);
	}
	.row {
		position: relative;
		display: grid;
		grid-template-columns: repeat(var(--cells), minmax(0, 1fr));
		gap: var(--space-2);
	}
	.cell {
		display: flex;
		align-items: center;
		justify-content: center;
		min-height: 3.5rem;
		box-shadow: inset 0 -2px 0 var(--cell-line, var(--line));
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
		font-variant-numeric: tabular-nums;
		color: var(--text);
		transition: box-shadow var(--motion-fast) var(--ease-standard);
	}
	.cell.filled {
		--cell-line: var(--text);
	}
	.cell.current {
		--cell-line: var(--accent);
	}
	.invalid .cell {
		--cell-line: var(--bad);
	}
	/* The real input covers the row: taps and long-presses (paste) land on it; only the cells are seen. */
	input {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		margin: 0;
		padding: 0;
		border: 0;
		background: transparent;
		color: transparent;
		caret-color: transparent;
		font: inherit;
	}
	input::selection {
		background: transparent;
	}
	input:focus {
		outline: none;
	}
	.row:has(input:focus-visible) {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.error {
		margin: 0;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
		font-size: var(--font-size-label);
		font-weight: var(--weight-medium);
		color: var(--readable-bad);
	}
	@media (forced-colors: active) {
		.cell {
			border-bottom: 2px solid CanvasText;
		}
		.cell.current {
			border-bottom-color: Highlight;
		}
	}
</style>
