<script lang="ts">
	// The tags of a word, card or result (v0.11.0 design §5, §9; #355): ordered level, frequency, word kind, the
	// person's own (in the accent); at most three pills, the last place a "+n" count of the rest, whose accessible
	// name says it in words. A list, so a screen reader counts them.
	//
	// API: <TagList tags max? label? />
	//   tags   TagItem[] (lib/ui/tags.ts): { kind, label, lang? }
	//   max    the most pills drawn, the count included (default 3)
	//   label  the list's accessible name (default none)
	import { t } from '#lib/i18n/index.ts';
	import Tag from './Tag.svelte';
	import { TAG_MAX, orderTags, type TagItem } from './tags';

	let { tags, max = TAG_MAX, label }: { tags: TagItem[]; max?: number; label?: string } = $props();

	const out = $derived(orderTags(tags, max));
</script>

{#if out.shown.length > 0 || out.more > 0}
	<ul class="tag-list" aria-label={label}>
		{#each out.shown as tag, i (i)}
			<li><Tag tone={tag.kind === 'own' ? 'accent' : 'neutral'} lang={tag.lang}>{tag.label}</Tag></li>
		{/each}
		{#if out.more > 0}
			<li><Tag label={t('common.tags.more', { count: out.more })}>+{out.more}</Tag></li>
		{/if}
	</ul>
{/if}

<style>
	.tag-list {
		display: flex;
		flex-wrap: wrap;
		gap: 0.375rem;
		margin: 0;
		padding: 0;
		list-style: none;
		min-width: 0;
	}
	.tag-list li {
		display: inline-flex;
		min-width: 0;
		max-width: 100%;
	}
</style>
