<script lang="ts">
	// The face's tags (#101; v0.11.0 Session board): the task as the accent outline tag — the face's heading, focus
	// moves to it when a new card shows — then the level and the deck (lib/ui TagList: level first, at most three,
	// "+n") and the session's status tags (tier, re-show, new: `Tag`s from the session's `chips`). Kinds are not
	// colour-coded.
	import type { Snippet } from 'svelte';
	import Tag from '#lib/ui/Tag.svelte';
	import TagList from '#lib/ui/TagList.svelte';
	import type { TagItem } from '#lib/ui/tags.ts';

	let {
		kindLabel,
		headingLabel,
		deck = null,
		level = null,
		chips,
		heading = $bindable()
	}: {
		kindLabel: string;
		headingLabel: string;
		deck?: string | null;
		level?: string | null;
		chips?: Snippet;
		heading?: HTMLElement;
	} = $props();

	const tags = $derived<TagItem[]>([
		...(level ? [{ kind: 'level' as const, label: level }] : []),
		...(deck ? [{ kind: 'own' as const, label: deck }] : [])
	]);
</script>

<header class="face-head">
	<h1 class="kind" tabindex="-1" aria-label={headingLabel} bind:this={heading}><Tag tone="accent">{kindLabel}</Tag></h1>
	<TagList {tags} />
	{#if chips}{@render chips()}{/if}
</header>

<style>
	.face-head {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: calc(var(--space-1) * 1.5);
	}
	.kind {
		display: inline-flex;
		margin: 0;
		font-size: inherit;
		line-height: var(--line-body);
	}
	.kind:focus {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
		border-radius: 999px;
	}
	.kind:focus:not(:focus-visible) {
		outline: none;
	}
</style>
