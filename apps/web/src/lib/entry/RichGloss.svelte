<script lang="ts">
	// A rich gloss of a Yomitan dictionary (#299, docs/contracts/yomitan/README.md): rendered element by element
	// from the whitelist (richGloss.ts re-checks every node), never as HTML. A search: link opens the app's search;
	// an https link opens outside; a picture comes from the server (signed-in users).
	import type { RichNode } from './richGloss';
	import { mediaUrl, searchUrl } from './richGloss';
	import RichGloss from './RichGloss.svelte';
	import { t } from '$lib/i18n';

	let { nodes, dictionaryId }: { nodes: RichNode[]; dictionaryId: number } = $props();

	function classes(style: readonly string[] | undefined): string {
		return (style ?? []).map((s) => `rich-${s}`).join(' ');
	}
</script>

{#each nodes as node, i (i)}
	{#if typeof node === 'string'}{node}{:else if node.tag === 'br'}<br />{:else if node.tag === 'img' && node.path}<img
			class="rich-img"
			src={mediaUrl(dictionaryId, node.path)}
			alt={node.alt ?? ''}
			title={node.title}
			loading="lazy"
			style:width={node.width ? `${node.width}em` : undefined}
			style:height={node.height ? `${node.height}em` : undefined}
		/>{:else if node.tag === 'a' && node.href?.startsWith('search:')}<a
			href={searchUrl(node.href)}
			lang={node.lang}
			title={node.title}
			class={classes(node.style)}><RichGloss nodes={node.content ?? []} {dictionaryId} /></a
		>{:else if node.tag === 'a' && node.href}<a
			href={node.href}
			target="_blank"
			rel="noopener noreferrer"
			lang={node.lang}
			title={node.title}
			class={classes(node.style)}><RichGloss nodes={node.content ?? []} {dictionaryId} /></a
		>{:else if node.tag === 'table'}<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrollable region is keyboard reachable, WCAG 2.1.1) --><span
			class="rich-table"
			tabindex="0"
			role="region"
			aria-label={t('entry.rich.table')}
			><table lang={node.lang} title={node.title} class={classes(node.style)}
				><RichGloss nodes={node.content ?? []} {dictionaryId} /></table
			></span
		>{:else if node.tag === 'td' || node.tag === 'th'}<svelte:element
			this={node.tag}
			colspan={node.colSpan}
			rowspan={node.rowSpan}
			lang={node.lang}
			title={node.title}
			class={classes(node.style)}><RichGloss nodes={node.content ?? []} {dictionaryId} /></svelte:element
		>{:else if node.tag !== 'img' && node.tag !== 'a'}<svelte:element
			this={node.tag}
			lang={node.lang}
			title={node.title}
			class={classes(node.style)}><RichGloss nodes={node.content ?? []} {dictionaryId} /></svelte:element
		>{:else}<RichGloss nodes={node.content ?? []} {dictionaryId} />{/if}
{/each}

<style>
	:global(.rich-bold) {
		font-weight: var(--weight-semibold, 600);
	}
	:global(.rich-italic) {
		font-style: italic;
	}
	:global(.rich-underline) {
		text-decoration: underline;
	}
	:global(.rich-line-through) {
		text-decoration: line-through;
	}
	.rich-img {
		max-width: 100%;
		height: auto;
		vertical-align: middle;
	}
	/* A wide table scrolls inside the gloss, never the page (360 px, #296). */
	.rich-table {
		display: block;
		max-width: 100%;
		overflow-x: auto;
	}
	.rich-table table {
		border-collapse: collapse;
	}
	.rich-table :global(td),
	.rich-table :global(th) {
		padding: 0.1em 0.4em;
		border: 1px solid var(--border-subtle, currentColor);
		text-align: start;
		vertical-align: top;
	}
</style>
