<script lang="ts">
	// The face's tags (#101; v0.11.0 Session board; #486): the task as the accent outline tag — the face's heading,
	// focus moves to it when a new card shows — then one line of outline tags: the level, the session's status tags
	// (practice, tier, re-show, new, graded) and the deck, without duplicates (the owned level deck beside its level
	// shows once) and at most three, the last place "+n" (faceTags.ts). The line never wraps: a long tag is cut short
	// with an ellipsis. Kinds are not colour-coded.
	import { t } from '#lib/i18n/index.ts';
	import Tag from '#lib/ui/Tag.svelte';
	import { faceTags } from './faceTags';

	let {
		kindLabel,
		headingLabel,
		deck = null,
		level = null,
		tags = [],
		heading = $bindable()
	}: {
		kindLabel: string;
		headingLabel: string;
		deck?: string | null;
		level?: string | null;
		/** The session's status tags for this showing, in order. */
		tags?: readonly string[];
		heading?: HTMLElement;
	} = $props();

	const out = $derived(faceTags({ level, deck, status: tags }));
</script>

<header class="face-head">
	<h1 class="kind" tabindex="-1" aria-label={headingLabel} bind:this={heading}>
		<Tag tone="accent">{kindLabel}</Tag>
	</h1>
	{#if out.shown.length > 0}
		<ul class="face-tags">
			{#each out.shown as tag, i (i)}
				<li><Tag tone={tag.tone}>{tag.label}</Tag></li>
			{/each}
			{#if out.more > 0}
				<li class="more"><Tag label={t('common.tags.more', { count: out.more })}>+{out.more}</Tag></li>
			{/if}
		</ul>
	{/if}
</header>

<style>
	.face-head {
		display: flex;
		flex-wrap: nowrap;
		align-items: center;
		gap: calc(var(--space-1) * 1.5);
		min-width: 0;
	}
	.kind {
		display: inline-flex;
		flex: none;
		max-width: 50%;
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
	.face-tags {
		display: flex;
		flex: 0 1 auto;
		flex-wrap: nowrap;
		gap: calc(var(--space-1) * 1.5);
		min-width: 0;
		margin: 0;
		padding: 0;
		overflow: hidden;
		list-style: none;
	}
	.face-tags li {
		display: inline-flex;
		flex: 0 1 auto;
		min-width: 0;
	}
	.face-tags li.more {
		flex: none;
	}
</style>
