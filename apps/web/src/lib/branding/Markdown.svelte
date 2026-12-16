<script lang="ts">
	// A legal page's text (#339): the Markdown read into a tree (markdown.ts) and drawn element by element, never
	// as HTML, so what an administrator writes can neither run nor restyle the page.
	import { parseMarkdown } from './markdown';
	import MarkdownInline from './MarkdownInline.svelte';

	let { source }: { source: string } = $props();

	const blocks = $derived(parseMarkdown(source));
</script>

<div class="markdown">
	{#each blocks as block, i (i)}
		{#if block.type === 'heading'}
			<svelte:element this={`h${block.level}`}><MarkdownInline nodes={block.children} /></svelte:element>
		{:else if block.type === 'paragraph'}
			<p><MarkdownInline nodes={block.children} /></p>
		{:else if block.type === 'quote'}
			<blockquote><MarkdownInline nodes={block.children} /></blockquote>
		{:else if block.type === 'list' && block.ordered}
			<ol start={block.start}>
				{#each block.items as item, j (j)}<li><MarkdownInline nodes={item} /></li>{/each}
			</ol>
		{:else if block.type === 'list'}
			<ul>
				{#each block.items as item, j (j)}<li><MarkdownInline nodes={item} /></li>{/each}
			</ul>
		{:else if block.type === 'rule'}
			<hr />
		{/if}
	{/each}
</div>

<style>
	.markdown {
		line-height: 1.6;
		overflow-wrap: anywhere;
	}
	.markdown :global(h2),
	.markdown :global(h3),
	.markdown :global(h4),
	.markdown :global(h5),
	.markdown :global(h6) {
		margin: var(--space-5) 0 var(--space-2);
		line-height: 1.3;
	}
	.markdown :global(p),
	.markdown :global(ul),
	.markdown :global(ol),
	.markdown :global(blockquote) {
		margin: 0 0 var(--space-3);
	}
	.markdown :global(blockquote) {
		padding-inline-start: var(--space-3);
		border-inline-start: 1px solid var(--line);
		color: var(--readable-muted);
	}
	.markdown :global(code) {
		font-family: ui-monospace, monospace;
	}
	.markdown :global(hr) {
		border: none;
		border-top: 1px solid var(--line);
		margin: var(--space-4) 0;
	}
</style>
