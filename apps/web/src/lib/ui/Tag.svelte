<script lang="ts">
	// A tag (#286; v0.11.0 design §5, #355): a small label with only an outline, no fill, rounded ends — the only
	// pills in the interface, never navigation or buttons. 13px, a 1.5px outline. Outline and text share one readable
	// colour, at least 4.5:1 for the text and 3:1 for the outline on the page in every theme (Tag.contrast.test.ts).
	// Several tags go through TagList (order: level, frequency, word kind, own; at most three, then "+n").
	//
	// API: <Tag tone? lang? label?>text</Tag>
	//   tone   'neutral' (default, the muted text colour) | 'accent' (the readable accent: the person's own tags)
	//   lang   the text's language (a deck named in the studied language)
	//   label  an accessible name when the text alone does not say it ("+2" → "2 more tags")
	// A tag narrower than its text (max-width, a one-line row) cuts it short with an ellipsis.
	import type { Snippet } from 'svelte';

	let {
		tone = 'neutral',
		lang,
		label,
		children
	}: { tone?: 'neutral' | 'accent'; lang?: string; label?: string; children: Snippet } = $props();
</script>

<span class="tag {tone}" data-tag={tone} {lang} role={label ? 'img' : undefined} aria-label={label}
	><span class="text">{@render children()}</span></span
>

<style>
	.tag {
		display: inline-flex;
		align-items: center;
		box-sizing: border-box;
		min-width: 0;
		max-width: 100%;
		padding: 0.125rem 0.625rem;
		border: var(--outline-width) solid var(--readable-muted);
		border-radius: 999px;
		background: transparent;
		color: var(--readable-muted);
		font-size: 0.8125rem;
		font-weight: var(--weight-strong);
		line-height: var(--line-body);
		white-space: nowrap;
	}
	/* The text in its own box: an ellipsis needs a block, the pill is a flex box (#486: a long tag is cut short). */
	.text {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.accent {
		border-color: var(--reading-accent);
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
	}
	@media (forced-colors: active) {
		.tag {
			border-color: CanvasText;
			color: CanvasText;
		}
	}
</style>
