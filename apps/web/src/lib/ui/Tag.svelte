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

<span class="tag {tone}" data-tag={tone} {lang} role={label ? 'img' : undefined} aria-label={label}>
	{@render children()}
</span>

<style>
	/* A block of text, not a flex box: the ellipsis of a tag cut short needs one. */
	/* A label, not a button (design review 2026-12-29): a soft fill and no outline; outlines are for buttons. */
	.tag {
		display: inline-block;
		box-sizing: border-box;
		min-width: 0;
		max-width: 100%;
		padding: 0.125rem 0.625rem;
		border: var(--outline-width) solid transparent;
		border-radius: 999px;
		background: color-mix(in srgb, var(--readable-muted) 7%, transparent);
		color: var(--readable-muted);
		font-size: 0.8125rem;
		font-weight: var(--weight-strong);
		line-height: var(--line-body);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	/* The accent is the fill; the words stay in the text colour, so they read on it in every theme. */
	.accent {
		background: color-mix(in srgb, var(--reading-accent) 14%, transparent);
		color: var(--text);
		font-weight: var(--weight-bold);
	}
	@media (forced-colors: active) {
		.tag {
			border-color: CanvasText;
			color: CanvasText;
		}
	}
</style>
