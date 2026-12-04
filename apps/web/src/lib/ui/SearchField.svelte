<script lang="ts">
	// The search field (design §5, §9): an underline with a magnifier at the start, the label for assistive tech
	// only (the placeholder and the screen say what it searches), 16px text. A Field with type="search", so the
	// native clear button and Escape-to-clear stay.
	//
	// API: <SearchField label bind:value placeholder? id? element? onkeydown? />
	//   label        the accessible name (t(…)), e.g. "Search in this deck"
	//   placeholder  the visible prompt (usually the same words)
	import Field from './Field.svelte';
	import Icon from './Icon.svelte';

	let {
		label,
		value = $bindable(''),
		placeholder,
		id,
		element = $bindable(),
		onkeydown
	}: {
		label: string;
		value?: string;
		placeholder?: string;
		id?: string;
		element?: HTMLInputElement | HTMLTextAreaElement;
		onkeydown?: (e: KeyboardEvent) => void;
	} = $props();
</script>

<div class="search-field">
	<Field {label} {placeholder} {id} {onkeydown} type="search" hideLabel autocomplete="off" bind:value bind:element>
		{#snippet start()}<Icon name="search" size={18} />{/snippet}
	</Field>
</div>

<style>
	.search-field :global(input) {
		font-size: var(--font-size-m);
	}
</style>
