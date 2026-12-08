<script lang="ts">
	// A comment (v0.11.0 design §5, §9; DeckShared board's comments, #364): the person's face, their name in bold with a
	// muted meta line (the stars they gave, when), the text as plain text with its line breaks, quiet actions under it
	// (Reply, Edit, Report) and the replies indented under a hairline. Open style: no box. Plain text only: the text is
	// interpolated, never HTML.
	//
	// API: <CommentRow name meta? text note? lead? actions? replies? reply? />
	//   meta     a muted line after the name ("★★★★☆ · 2 days ago"), or a snippet `metaExtra` for a part such as StarRating
	//   note     a short line in bold above the text ("Hidden until an admin looks at it")
	//   lead     a snippet before the name (a Face); a reply draws a smaller one
	//   actions  a snippet under the text (plain Buttons)
	//   replies  a snippet of nested CommentRows (`reply`)
	import type { Snippet } from 'svelte';

	let {
		name,
		meta,
		text,
		note,
		reply = false,
		lead,
		metaExtra,
		actions,
		replies
	}: {
		name: string;
		meta?: string;
		text: string;
		note?: string;
		reply?: boolean;
		lead?: Snippet;
		metaExtra?: Snippet;
		actions?: Snippet;
		replies?: Snippet;
	} = $props();
</script>

<div class="comment" class:reply>
	{#if lead}<span class="lead">{@render lead()}</span>{/if}
	<div class="body">
		<p class="who">
			<span class="name">{name}</span>
			{#if metaExtra}{@render metaExtra()}{/if}
			{#if meta}<span class="meta">{meta}</span>{/if}
		</p>
		{#if note}<p class="note">{note}</p>{/if}
		<p class="text">{text}</p>
		{#if actions}<div class="actions">{@render actions()}</div>{/if}
		{#if replies}<div class="replies">{@render replies()}</div>{/if}
	</div>
</div>

<style>
	.comment {
		display: flex;
		gap: var(--space-3);
		padding: var(--space-3) 0;
		border-bottom: 1px solid var(--hair);
		min-width: 0;
	}
	.comment.reply {
		padding: var(--space-2) 0 0;
		border-bottom: 0;
	}
	.lead {
		flex: none;
		display: flex;
	}
	.body {
		flex: 1;
		display: grid;
		gap: var(--space-1);
		min-width: 0;
	}
	.who,
	.note,
	.text {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.who {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}
	.name {
		font-weight: var(--weight-strong);
	}
	.meta {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.note {
		font-size: var(--font-size-s);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}
	.text {
		white-space: pre-line;
		line-height: var(--line-body);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}
	.replies {
		padding-inline-start: var(--space-3);
		border-inline-start: 1px solid var(--hair);
	}
</style>
