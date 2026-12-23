<script lang="ts">
	// A Russian word or text with its stress marks (or a Lithuanian one with its accents, #206: .accent-grave and
	// .accent-tilde draw those instead of the acute) (#719; plan rulings 8.4, 8.5): `text` as written, with a mark drawn
	// over each vowel `stressed` (the same text with U+0301) marks. The mark is generated (app.css .stress-mark), so
	// copying, selecting or reading the text aloud gives it as written. When `stressed` does not spell `text` (another
	// word, е for ё, no mark), the text is plain. `marks` (code-point indices of `text`, a sentence's marks from
	// lib/languages/sentenceStress) stand in for `stressed`.
	import { stressParts, stressPartsAt, type MarkAt } from '#lib/languages/stress.ts';

	let { text, stressed, marks }: { text: string; stressed?: string | null; marks?: readonly MarkAt[] } = $props();
	const parts = $derived(marks ? stressPartsAt(text, marks) : stressParts(text, stressed));
</script>

{#each parts as part, i (i)}{#if part.mark}<span
			class="stress-mark"
			class:accent-grave={part.accent === 'grave'}
			class:accent-tilde={part.accent === 'tilde'}
		>
			{part.text}
		</span>{:else}{part.text}{/if}{/each}
