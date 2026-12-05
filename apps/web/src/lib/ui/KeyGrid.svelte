<script lang="ts">
	// A grid of keys (v0.11.0 design §5, §9; HangulBuild board): one choice from many short options — jamo, kana, a
	// letter — as small keys in a grid of 7 (or `columns`), no box; the chosen key filled with the accent and
	// --on-accent text, the rest plain. A radiogroup with roving focus: arrow keys move and choose, Tab enters on the
	// chosen key; each key at least 44px to touch. The chosen state is the fill and aria-checked (never colour alone:
	// the slots above the grid show the choice too).
	//
	// API: <KeyGrid label bind:value options columns? lang? onchange? />
	//   label    the group's accessible name (the section heading above usually shows it)
	//   options  { value, label, name? }[] — name: the key's accessible name when the label alone does not say it
	//   lang     the keys' language (the studied script)
	type Option = { value: string; label: string; name?: string };
	let {
		label,
		value = $bindable(''),
		options,
		columns = 7,
		lang,
		onchange
	}: {
		label: string;
		value?: string;
		options: Option[];
		columns?: number;
		lang?: string;
		onchange?: (value: string) => void;
	} = $props();

	let keys = $state<(HTMLButtonElement | null)[]>([]);
	const focusValue = $derived(options.some((o) => o.value === value) ? value : options[0]?.value);

	function pick(next: string): void {
		if (next === value) return;
		value = next;
		onchange?.(next);
	}

	function onkeydown(e: KeyboardEvent): void {
		const rtl = (e.currentTarget as HTMLElement).matches(':dir(rtl)');
		const steps: Record<string, number> = {
			ArrowRight: rtl ? -1 : 1,
			ArrowLeft: rtl ? 1 : -1,
			ArrowDown: columns,
			ArrowUp: -columns
		};
		const step = steps[e.key];
		if (step === undefined || options.length === 0) return;
		e.preventDefault();
		const at = options.findIndex((o) => o.value === focusValue);
		const i = (((at + step) % options.length) + options.length) % options.length;
		pick(options[i].value);
		keys[i]?.focus();
	}
</script>

<div class="key-grid" role="radiogroup" aria-label={label} tabindex="-1" style:--columns={columns} {onkeydown}>
	{#each options as option, i (option.value)}
		<button
			type="button"
			class="key"
			role="radio"
			aria-checked={option.value === value}
			aria-label={option.name}
			tabindex={option.value === focusValue ? 0 : -1}
			{lang}
			bind:this={keys[i]}
			onclick={() => pick(option.value)}>{option.label}</button
		>
	{/each}
</div>

<style>
	.key-grid {
		display: grid;
		grid-template-columns: repeat(var(--columns), minmax(0, 1fr));
		gap: var(--space-1);
		padding-top: var(--space-2);
	}
	.key-grid:focus {
		outline: none;
	}
	.key {
		min-width: 0;
		min-height: var(--hit);
		padding: 0;
		border: 0;
		border-radius: var(--radius);
		background: transparent;
		color: var(--text);
		font: inherit;
		font-size: var(--font-size-l);
		cursor: pointer;
	}
	.key:hover:not([aria-checked='true']) {
		background: var(--raised);
	}
	.key[aria-checked='true'] {
		background: var(--accent);
		color: var(--on-accent);
		font-weight: var(--weight-bold);
	}
	.key:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	@media (forced-colors: active) {
		.key[aria-checked='true'] {
			outline: 3px solid Highlight;
		}
	}
</style>
