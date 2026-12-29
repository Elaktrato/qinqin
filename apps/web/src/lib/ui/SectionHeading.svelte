<script lang="ts">
	// The section heading (v0.11.0 design §5, §9; restyled in the settings clean-up): sentence case in the text colour,
	// 17px weight 800 at level 2, 16px weight 700 at level 3 and 16px weight 600 at level 4, with a 1px --hair rule under it (--line, the fields' edge, is a strong blue in dark themes and read as "selected"). It
	// stays clearly larger and heavier than a field's label (14px, 600) and the field itself is a filled box, so a
	// heading, a label and an input never look alike.
	//
	// API: <SectionHeading text level? id? focusable? actions? />
	//   text       the heading (t(…)), sentence case
	//   level      the heading level 2 (default) | 3 | 4 — follow the page outline
	//   id         the heading's id (a region's aria-labelledby, a page's focus target)
	//   focusable  takes script focus (tabindex="-1") for a view change
	//   actions    a snippet at the end of the line (a quiet text link such as "Change", or an IconButton)
	import type { Snippet } from 'svelte';

	let {
		text,
		level = 2,
		id,
		focusable = false,
		actions
	}: { text: string; level?: 2 | 3 | 4; id?: string; focusable?: boolean; actions?: Snippet } = $props();
</script>

<div class="section-heading">
	<svelte:element this={`h${level}`} {id} class="text" tabindex={focusable ? -1 : undefined}>{text}</svelte:element>
	{#if actions}<div class="actions">{@render actions()}</div>{/if}
</div>

<style>
	.section-heading {
		display: flex;
		align-items: center;
		/* The actions go under the heading when both do not fit (200 % text, #369). */
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-2);
		min-height: 1.5rem;
		/* 1rem from the rule to the content below, everywhere (#505). In block flow it collapses with the content's
		   own top margin; a grid or flex parent whose gap already spaces its children takes the gap off this margin
		   (`.parent > :global(.section-heading)`), so the step stays 1rem. */
		margin-top: var(--space-5);
		margin-bottom: var(--space-4);
		padding-bottom: var(--space-2);
		border-bottom: 1px solid var(--hair);
	}
	.text {
		min-width: 0;
		margin: 0;
		font-size: var(--font-size-section);
		font-weight: var(--weight-heavy);
		line-height: var(--line-tight);
		letter-spacing: var(--tracking-tight);
		color: var(--text);
	}
	h3.text {
		font-size: var(--font-size-m);
		font-weight: var(--weight-bold);
	}
	h4.text {
		font-size: var(--font-size-m);
		font-weight: var(--weight-strong);
	}
	.text:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		min-width: 0;
		align-items: center;
		gap: var(--space-1);
		margin-block: calc(-1 * var(--space-3));
	}
	@media (forced-colors: active) {
		.section-heading {
			border-bottom-color: CanvasText;
		}
	}
</style>
