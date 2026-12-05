<script lang="ts">
	// A deck in a list (v0.11.0 design §9; Decks, LevelDecks): the deck's name (15px, 700) with what is due at the end
	// (the accent while something is due, muted "Nothing due" otherwise), the deck's StageBar under it and a muted sub
	// line ("600 words · 1,580 cards"). A link to the deck, a 1px --hair line under it, no box. The stage counts come
	// from the caller's stage numbers (the shared stage module), never computed here.
	//
	// API: <DeckRow name href value counts total? sub? due? lang? />
	//   value   what is due, in words ("31 due", "Nothing due")
	//   due     something is due: the value in the accent
	//   counts  the StageBar's counts (Partial<Record<Stage, number>>)
	//   lang    the name's language (a deck named in the studied language)
	import type { Stage } from '#lib/stages/stages.ts';
	import StageBar from './StageBar.svelte';

	let {
		name,
		href,
		value,
		counts,
		total,
		sub,
		due = false,
		lang
	}: {
		name: string;
		href: string;
		value: string;
		counts: Partial<Record<Stage, number>>;
		total?: number;
		sub?: string;
		due?: boolean;
		lang?: string;
	} = $props();
</script>

<a class="deck-row" {href}>
	<span class="head">
		<span class="name" {lang}>{name}</span>
		<span class="value" class:due>{value}</span>
	</span>
	<StageBar {counts} {total} height={4} label={name} />
	{#if sub}<span class="sub">{sub}</span>{/if}
</a>

<style>
	.deck-row {
		box-sizing: border-box;
		display: grid;
		gap: var(--space-1);
		min-height: var(--row-min);
		padding: var(--space-3) 0;
		border-bottom: 1px solid var(--hair);
		color: var(--text);
		text-decoration: none;
	}
	.deck-row:hover .name {
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.deck-row:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: var(--space-3);
	}
	.name {
		min-width: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-bold);
		overflow-wrap: anywhere;
	}
	.value {
		flex: none;
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	.value.due {
		color: var(--reading-accent);
	}
	.sub {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
</style>
