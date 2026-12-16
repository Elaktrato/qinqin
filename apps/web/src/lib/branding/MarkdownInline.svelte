<script lang="ts">
	// The inline nodes of a legal page (lib/branding/markdown.ts): each one an element of its own, text as text.
	import type { Inline } from './markdown';
	import MarkdownInline from './MarkdownInline.svelte';

	let { nodes }: { nodes: Inline[] } = $props();

	const external = (href: string): boolean => /^https?:/i.test(href);
</script>

{#each nodes as node, i (i)}
	{#if node.type === 'text'}{node.text}{:else if node.type === 'br'}<br />{:else if node.type === 'code'}<code>
			{node.text}
		</code>{:else if node.type === 'strong'}<strong>
			<MarkdownInline nodes={node.children} />
		</strong>{:else if node.type === 'em'}<em>
			<MarkdownInline nodes={node.children} />
		</em>{:else if node.type === 'link'}<a
			href={node.href}
			target={external(node.href) ? '_blank' : undefined}
			rel={external(node.href) ? 'noopener noreferrer' : undefined}
		>
			<MarkdownInline nodes={node.children} />
		</a>{/if}
{/each}
