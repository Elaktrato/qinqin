<script lang="ts">
	// Test double for a card that types its answer (Recall): it focuses its own field when it appears, as ReverseCard
	// does, and has the one button that finishes the card.
	import { onMount } from 'svelte';

	let { onDone }: { onDone: (result: { suggested: number; meta: Record<string, unknown> }) => void } & Record<
		string,
		unknown
	> = $props();
	let field = $state<HTMLInputElement>();
	onMount(() => field?.focus());
</script>

<input bind:this={field} aria-label="Type the word" data-testid="fake-typing" />
<button type="button" onclick={() => onDone({ suggested: 3, meta: {} })}>Show answer</button>
