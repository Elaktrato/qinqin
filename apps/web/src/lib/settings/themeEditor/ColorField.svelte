<script lang="ts">
	// One colour of the theme editor (#311): the native colour picker (the system's picker on a phone and in the
	// Android WebView) and a hex field beside it. Only a lower-case #rrggbb ever leaves this field (normalizeHex
	// reads #rgb, upper case and a missing #); anything else stays in the field with an error and changes nothing.
	import { untrack } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { normalizeHex } from '#lib/theme/editor.ts';
	import { Field } from '#lib/ui/index.ts';

	let { label, value, onchange }: { label: string; value: string; onchange: (hex: string) => void } = $props();

	const uid = $props.id();
	// svelte-ignore state_referenced_locally
	let text = $state(value);
	let error = $state('');

	// A change from outside (another starting theme, an import) replaces what is typed.
	$effect(() => {
		const v = value;
		untrack(() => {
			if (normalizeHex(text) !== v) {
				text = v;
				error = '';
			}
		});
	});

	// While typing a valid colour applies at once; an invalid one is pointed out when the field is left.
	function typed(): void {
		const hex = normalizeHex(text);
		if (hex === null) return;
		error = '';
		if (hex !== value) onchange(hex);
	}

	function committed(): void {
		error = normalizeHex(text) === null ? t('settings.themeEditor.badHex', { example: '#1e1e2e' }) : '';
	}

	function picked(e: Event): void {
		const hex = normalizeHex((e.currentTarget as HTMLInputElement).value);
		if (hex === null) return;
		text = hex;
		error = '';
		if (hex !== value) onchange(hex);
	}
</script>

<div class="color-field">
	<input
		type="color"
		id="{uid}-picker"
		class="picker"
		{value}
		aria-label={t('settings.themeEditor.pick', { name: label })}
		oninput={picked}
	/>
	<Field
		{label}
		bind:value={text}
		{error}
		spellcheck={false}
		autocomplete="off"
		maxlength={7}
		oninput={typed}
		onchange={committed}
	/>
</div>

<style>
	.color-field {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr);
		align-items: end;
		gap: var(--space-2);
	}
	.picker {
		inline-size: var(--hit);
		block-size: var(--hit);
		padding: 0;
		border: 1px solid var(--hair);
		border-radius: var(--radius);
		background: var(--panel);
		cursor: pointer;
	}
	.picker:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
</style>
