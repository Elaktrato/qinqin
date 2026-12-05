<script lang="ts">
	// The answer (#101; v0.11.0 card boards): below a --hair line; a region named "Answer" for screen readers (the
	// heading is visually hidden: the line shows it). Shared classes: .fa-readings (a centred row: reading + play),
	// .fa-reading (the reading accent, 20px 600), .fa-word (CJK 52px), .fa-glosses (20px 600), .fa-play (the play
	// button in the accent), .fa-source (small, muted), .fa-example (the example sentence, 17px, muted).
	//
	// `extras` (#359 Ruling) is the place under the answer kept for what speaking and sound add to a card: the pitch
	// lines of a Japanese word (#281: `pitch`, drawn first, nothing unless the aid is on and a pitch pack has the word)
	// and the "say it" control of speaking practice (#136, #134: the `extras` snippet).
	import type { Snippet } from 'svelte';
	import EntryPitch from '#lib/aids/EntryPitch.svelte';
	import { t } from '#lib/i18n/index.ts';

	let {
		children,
		extras,
		pitch
	}: {
		children: Snippet;
		extras?: Snippet;
		/** The word whose pitch-accent lines to draw (#281); `reading` keeps the reading a card is pinned to. */
		pitch?: { entryId: number; language: string; reading?: string | null };
	} = $props();
	const uid = $props.id();
</script>

<section class="face-answer" aria-labelledby="{uid}-h">
	<h2 id="{uid}-h" class="visually-hidden">{t('flashcards.card.answer')}</h2>
	{@render children()}
	{#if extras || pitch}
		<div class="fa-extras">
			{#if pitch}<EntryPitch entryId={pitch.entryId} language={pitch.language} reading={pitch.reading ?? null} />{/if}
			{#if extras}{@render extras()}{/if}
		</div>
	{/if}
</section>

<style>
	.face-answer {
		display: grid;
		gap: var(--space-2);
		padding-top: var(--space-3);
		border-top: 1px solid var(--hair);
		text-align: center;
		overflow-wrap: anywhere;
	}
	.face-answer :global(:where(p)) {
		margin: 0;
	}
	.face-answer :global(.fa-readings) {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: center;
		gap: var(--space-1) var(--space-3);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.face-answer :global(.fa-reading) {
		color: var(--reading-accent);
		font-size: var(--font-size-l);
		font-weight: var(--weight-strong);
	}
	.face-answer :global(.fa-word) {
		font-family: var(--font-hanzi);
		font-size: calc(3.25rem * min(var(--study-scale, 1), 1.5));
		font-weight: var(--weight-medium);
		line-height: var(--line-tight);
	}
	.face-answer :global(.fa-glosses) {
		display: grid;
		gap: var(--space-1);
		margin: 0;
		padding: 0;
		list-style: none;
		font-size: var(--font-size-l);
		font-weight: var(--weight-strong);
	}
	.face-answer :global(.fa-example) {
		color: var(--readable-muted);
		font-family: var(--font-hanzi);
		font-size: calc(var(--font-size-m) * 1.0625);
		line-height: calc(1.6 * var(--line-scale, 1));
	}
	.face-answer :global(.fa-play .play) {
		width: 3rem;
		height: 3rem;
		color: var(--reading-accent);
	}
	.fa-extras {
		display: grid;
		justify-items: center;
		gap: var(--space-2);
	}
	.fa-extras:empty {
		display: none;
	}
	.face-answer :global(.fa-source) {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
</style>
