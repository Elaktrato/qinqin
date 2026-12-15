<script lang="ts">
	// A checkbox grid (design §5, §9): several independent choices in two columns (one on a narrow phone), each a
	// 44px row with an 18px rounded box that fills with the accent and shows a tick when checked. Native
	// checkboxes under the drawing, so the group is a plain fieldset with its legend.
	//
	// API: <CheckGrid label bind:values options columns? onchange? />
	//   label    the group's name (a visually hidden legend; the section heading above usually shows it)
	//   values   the checked options' values (bindable)
	//   options  { value, label, lang?, sub?, disabled? }[] — lang: the label's language (a word in the studied
	//            language); sub: a small muted line beside it (its reading and count, #362 part 2), part of its name
	//   columns  1 | 2 (default)
	type Option = { value: string; label: string; lang?: string; sub?: string; disabled?: boolean };
	let {
		label,
		values = $bindable([]),
		options,
		columns = 2,
		onchange
	}: {
		label: string;
		values?: string[];
		options: Option[];
		columns?: 1 | 2;
		onchange?: (values: string[]) => void;
	} = $props();

	function toggle(value: string, on: boolean): void {
		values = on ? [...values.filter((v) => v !== value), value] : values.filter((v) => v !== value);
		onchange?.(values);
	}
</script>

<fieldset class="check-grid" class:two={columns === 2}>
	<legend class="legend">{label}</legend>
	{#each options as option (option.value)}
		<label class="option" class:disabled={option.disabled}>
			<input
				type="checkbox"
				checked={values.includes(option.value)}
				disabled={option.disabled}
				onchange={(e) => toggle(option.value, e.currentTarget.checked)}
			/>
			<span class="box" aria-hidden="true">
				<svg viewBox="0 0 24 24" width="12" height="12"><path d="M5 12.5l4.5 4.5L19 7.5" /></svg>
			</span>
			<span class="label" lang={option.lang}>{option.label}</span>
			{#if option.sub}<span class="sub">{option.sub}</span>{/if}
		</label>
	{/each}
</fieldset>

<style>
	.check-grid {
		display: grid;
		column-gap: var(--space-4);
		margin: 0;
		padding: 0;
		border: 0;
		min-width: 0;
	}
	@media (min-width: 22.5rem) {
		.two {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	.legend {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
	.option {
		position: relative;
		display: flex;
		align-items: center;
		gap: 0.625rem;
		min-height: var(--hit);
		border-bottom: 1px solid var(--hair);
		cursor: pointer;
	}
	input {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		margin: 0;
		opacity: 0;
		cursor: inherit;
	}
	.box {
		flex: none;
		box-sizing: border-box;
		display: grid;
		place-items: center;
		width: 1.125rem;
		height: 1.125rem;
		border: 2px solid var(--line);
		border-radius: 5px;
		color: var(--on-accent);
	}
	.box svg {
		fill: none;
		stroke: currentColor;
		stroke-width: 3.5;
		stroke-linecap: round;
		stroke-linejoin: round;
		visibility: hidden;
	}
	input:checked + .box {
		border-color: var(--accent);
		background: var(--accent);
	}
	input:checked + .box svg {
		visibility: visible;
	}
	input:focus-visible + .box {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.label {
		font-size: var(--font-size-s);
		font-weight: var(--weight-strong);
	}
	.sub {
		min-width: 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.disabled {
		cursor: not-allowed;
	}
	.disabled .label {
		color: var(--readable-muted);
	}
	@media (forced-colors: active) {
		.box {
			border-color: CanvasText;
		}
		input:checked + .box {
			background: Highlight;
			border-color: Highlight;
			color: Canvas;
		}
	}
</style>
