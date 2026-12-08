<script lang="ts">
	// The card's prompt (#101; v0.11.0 card boards): centred. Cards mark their parts with the shared classes so every
	// kind looks alike: .fp-word (CJK 84px, the board's headword), .fp-sentence (CJK 24px), .fp-meaning (20px, 600),
	// .fp-reading (the reading above a shown word: 22px, the reading accent), .fp-sub (15px, muted).
	// Study text follows the study text size (#234; a headword, already large, grows at most 1.5×).
	import type { Snippet } from 'svelte';

	let { children }: { children: Snippet } = $props();
</script>

<div class="face-prompt">{@render children()}</div>

<style>
	.face-prompt {
		display: grid;
		gap: calc(var(--space-1) * 3.5);
		justify-items: center;
		text-align: center;
		padding: var(--space-2) 0;
		overflow-wrap: anywhere;
	}
	.face-prompt :global(:where(p, ul, ol)) {
		margin: 0;
	}
	.face-prompt :global(.fp-word) {
		font-family: var(--font-hanzi);
		font-size: calc(5.25rem * min(var(--study-scale, 1), 1.5));
		font-weight: var(--weight-medium);
		line-height: var(--line-tight);
	}
	.face-prompt :global(.fp-sentence) {
		font-family: var(--font-hanzi);
		font-size: calc(var(--font-size-xl) * var(--study-scale, 1));
		line-height: calc(1.6 * var(--line-scale, 1));
	}
	.face-prompt :global(.fp-meaning) {
		font-size: var(--font-size-l);
		font-weight: var(--weight-strong);
		line-height: var(--line-tight);
	}
	.face-prompt :global(.fp-reading) {
		color: var(--reading-accent);
		font-size: calc(var(--font-size-l) * 1.1);
		font-weight: var(--weight-strong);
	}
	.face-prompt :global(.fp-sub) {
		color: var(--readable-muted);
		font-size: calc(var(--font-size-m) * 0.9375);
	}
	@media (max-width: 30rem) {
		.face-prompt :global(.fp-word) {
			font-size: calc(4.5rem * min(var(--study-scale, 1), 1.5));
		}
		.face-prompt :global(.fp-sentence) {
			font-size: calc(var(--font-size-l) * var(--study-scale, 1));
		}
	}
</style>
