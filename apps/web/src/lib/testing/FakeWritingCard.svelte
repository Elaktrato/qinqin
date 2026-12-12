<script lang="ts">
	// Test double for the writing card: like WritingCard, it takes the characters to write once, when it appears
	// (its pad loads the first character's strokes then), and has the one button that finishes the card.
	import { untrack } from 'svelte';

	let {
		chars,
		onDone
	}: { chars: string[]; onDone: (result: { suggested: number; meta: Record<string, unknown> }) => void } & Record<
		string,
		unknown
	> = $props();
	const padChars = untrack(() => chars.join(''));
</script>

<p data-testid="pad-chars">{padChars}</p>
<button type="button" onclick={() => onDone({ suggested: 3, meta: {} })}>Show answer</button>
