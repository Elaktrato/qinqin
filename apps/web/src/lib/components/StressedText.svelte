<script lang="ts">
	// A Russian word or text with its stress marks (#719; plan rulings 8.4, 8.5): `text` as written, with a mark drawn
	// over each vowel `stressed` (the same text with U+0301) marks. The mark is generated (app.css .stress-mark), so
	// copying, selecting or reading the text aloud gives it as written. When `stressed` does not spell `text` (another
	// word, е for ё, no mark), the text is plain.
	import { stressParts } from '#lib/languages/stress.ts';

	let { text, stressed }: { text: string; stressed?: string | null } = $props();
	const parts = $derived(stressParts(text, stressed));
</script>

{#each parts as part, i (i)}{#if part.mark}<span class="stress-mark">{part.text}</span>{:else}{part.text}{/if}{/each}
