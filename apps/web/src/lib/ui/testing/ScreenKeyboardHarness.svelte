<script lang="ts">
	// ScreenKeyboard under a Field it types into: the value the field's binding holds is shown in an <output>.
	import Field from '../Field.svelte';
	import ScreenKeyboard from '../ScreenKeyboard.svelte';

	let {
		rows,
		disabled = false,
		alternate,
		enter,
		compose,
		onchar,
		initial = ''
	}: {
		rows: string[][];
		disabled?: boolean;
		alternate?: { label: string; pressed: boolean; onchange: (pressed: boolean) => void };
		enter?: { label: string; run: () => void };
		compose?: { add: (last: string | null, key: string) => string | null; back: (last: string) => string };
		onchar?: () => void;
		initial?: string;
	} = $props();
	// svelte-ignore state_referenced_locally
	let value = $state(initial);
	let field = $state<HTMLInputElement | HTMLTextAreaElement>();
</script>

<Field label="Answer" bind:value bind:element={field} {disabled} />
<ScreenKeyboard
	label="Russian keyboard"
	{rows}
	target={field}
	lang="ru"
	{disabled}
	{alternate}
	{enter}
	{compose}
	{onchar}
/>
<output data-testid="value">{value}</output>
