<script lang="ts">
	// The parts tree (v0.11.0 design §9; Character board, #361): a character on the accent fill, the parts it is
	// built from under it, and each part's own parts under that, joined by --line connectors. A nested list, so a
	// screen reader hears the structure; each part is a link (to its entry, or to find by parts with it picked) named
	// by the glyph and its meaning, which also shows as a small line under the glyph. The data is the caller's
	// (lib/aids/anatomy: the installed components packs); nothing is decomposed here.
	//
	// API: <PartsTree root label parts lang? />
	//   root   the character
	//   label  the tree's accessible name ("Parts of 故")
	//   parts  { glyph, meaning?, href?, parts? }[] — two levels are drawn
	import type { TreePart } from './partsTree';

	let { root, label, parts, lang }: { root: string; label: string; parts: TreePart[]; lang?: string } = $props();
</script>

{#snippet node(part: TreePart, level: number)}
	{#if part.href}
		<a
			class="node l{level}"
			href={part.href}
			aria-label={part.meaning ? `${part.glyph}, ${part.meaning}` : part.glyph}
		>
			<span class="glyph" {lang} aria-hidden="true">{part.glyph}</span>
			{#if part.meaning}<span class="meaning" aria-hidden="true">{part.meaning}</span>{/if}
		</a>
	{:else}
		<span
			class="node l{level}"
			role="img"
			aria-label={part.meaning ? `${part.glyph}, ${part.meaning}` : part.glyph}
		>
			<span class="glyph" {lang} aria-hidden="true">{part.glyph}</span>
			{#if part.meaning}<span class="meaning" aria-hidden="true">{part.meaning}</span>{/if}
		</span>
	{/if}
{/snippet}

<div class="parts-tree" role="group" aria-label={label}>
	<div class="tree">
		<span class="halo" aria-hidden="true"><span class="root" {lang}>{root}</span></span>
		{#if parts.length > 0}
			<ul class="level">
				{#each parts as part, i (`${part.glyph}-${i}`)}
					<li>
						{@render node(part, 1)}
						{#if part.parts && part.parts.length > 0}
							<ul class="level sub">
								{#each part.parts as sub, j (`${sub.glyph}-${j}`)}
									<li>{@render node(sub, 2)}</li>
								{/each}
							</ul>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</div>
</div>

<style>
	/* A wide tree (群: seven parts in a row) scrolls inside its own box rather than widening the column and the
	   page: wrapping the row would break the connector rails. contain: inline-size keeps the tree's width out of the
	   column's sizing; .tree is at least the box wide (so a narrow tree stays centred) and as wide as its content
	   (so a wide one scrolls from its first part, none cut off on the left). The padding keeps the focus ring in. */
	.parts-tree {
		overflow-x: auto;
		contain: inline-size;
	}
	.tree {
		display: flex;
		flex-direction: column;
		align-items: center;
		box-sizing: border-box;
		width: max-content;
		min-width: 100%;
		padding: var(--space-1);
	}
	.halo {
		display: grid;
		padding: var(--space-1);
		border-radius: 50%;
		background: var(--raised);
	}
	.root {
		display: grid;
		place-items: center;
		width: 3.375rem;
		height: 3.375rem;
		border-radius: 50%;
		background: var(--accent);
		color: var(--on-accent);
		font-family: var(--font-hanzi);
		font-size: var(--font-size-xl);
	}
	.level {
		position: relative;
		display: flex;
		justify-content: center;
		gap: var(--space-5);
		margin: 0;
		padding: var(--space-4) 0 0;
		list-style: none;
	}
	.level > li {
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
	}
	/* The connector: a short stem down from the parent, a rail across the children, a stem down to each child. */
	.level::before {
		content: '';
		position: absolute;
		top: 0;
		left: 50%;
		height: calc(var(--space-4) / 2);
		border-left: var(--outline-width) solid var(--line);
	}
	.level > li::before {
		content: '';
		position: absolute;
		top: calc(var(--space-4) / -2);
		height: calc(var(--space-4) / 2);
		left: 50%;
		border-left: var(--outline-width) solid var(--line);
	}
	.level > li::after {
		content: '';
		position: absolute;
		top: calc(var(--space-4) / -2);
		left: calc(var(--space-5) / -2);
		right: calc(var(--space-5) / -2);
		border-top: var(--outline-width) solid var(--line);
	}
	.level > li:first-child::after {
		left: 50%;
	}
	.level > li:last-child::after {
		right: 50%;
	}
	.level > li:only-child::after {
		display: none;
	}
	.sub {
		gap: var(--space-3);
	}
	.sub > li::after {
		left: calc(var(--space-3) / -2);
		right: calc(var(--space-3) / -2);
	}
	.node {
		display: inline-flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-1);
		min-width: var(--hit);
		color: var(--text);
		text-decoration: none;
	}
	a.node:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
		border-radius: var(--radius);
	}
	.glyph {
		display: grid;
		place-items: center;
		width: 2.75rem;
		height: 2.75rem;
		border-radius: 50%;
		background: var(--raised);
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
	}
	.l2 .glyph {
		width: 2.25rem;
		height: 2.25rem;
		font-size: var(--font-size-m);
	}
	.meaning {
		max-width: 6rem;
		font-size: var(--font-size-xs);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
		text-align: center;
		overflow-wrap: anywhere;
	}
	@media (forced-colors: active) {
		.root {
			border: 2px solid CanvasText;
		}
	}
</style>
