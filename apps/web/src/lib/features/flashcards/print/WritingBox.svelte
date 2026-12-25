<script lang="ts">
	// One box of a writing sheet: the guide lines (none, 田 or 米) and, when given, the character: its strokes from the
	// stroke data (in the data's 1024 box, y up), each drawn as ink, faint (to trace) or done (the strokes before the
	// new one in a stroke-order strip), or the font's glyph where there is no stroke data.
	import type { BoxGuide } from './printSheet';

	export type StrokeTone = 'ink' | 'faint' | 'done';

	let {
		guide,
		outlines = [],
		tones = [],
		glyph,
		glyphTone = 'ink',
		lang,
		label
	}: {
		guide: BoxGuide;
		/** The stroke outlines to draw, in stroke order. */
		outlines?: readonly string[];
		/** One tone per outline (default ink). */
		tones?: readonly StrokeTone[];
		/** The font's glyph, drawn when there are no outlines. */
		glyph?: string;
		glyphTone?: StrokeTone;
		/** The `lang` of the glyph (zh-Hans, zh-Hant, ja): the font's shapes. */
		lang?: string;
		/** The accessible name; none: the box is decoration. */
		label?: string;
	} = $props();
</script>

<svg
	class="box"
	viewBox="0 0 1024 1024"
	role={label ? 'img' : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : 'true'}
>
	{#if guide !== 'none'}
		<g class="guide">
			<line x1="512" y1="0" x2="512" y2="1024" />
			<line x1="0" y1="512" x2="1024" y2="512" />
			{#if guide === 'star'}
				<line x1="0" y1="0" x2="1024" y2="1024" />
				<line x1="1024" y1="0" x2="0" y2="1024" />
			{/if}
		</g>
	{/if}
	{#if outlines.length > 0}
		<g transform="translate(0 900) scale(1 -1)">
			{#each outlines as outline, i (i)}
				<path d={outline} class={tones[i] ?? 'ink'} />
			{/each}
		</g>
	{:else if glyph}
		<text x="512" y="512" class={glyphTone} {lang} font-size="800" text-anchor="middle" dominant-baseline="central">
			{glyph}
		</text>
	{/if}
</svg>

<style>
	.box {
		display: block;
		inline-size: 100%;
		block-size: auto;
		aspect-ratio: 1;
		border: 1px solid var(--line);
		box-sizing: border-box;
	}
	.guide line {
		stroke: var(--hair);
		stroke-width: 6;
		stroke-dasharray: 28 22;
	}
	path.ink,
	text.ink {
		fill: var(--text);
	}
	path.done {
		fill: var(--readable-muted);
	}
	path.faint,
	text.faint {
		fill: var(--hair);
	}
	text {
		font-synthesis: none;
	}
	@media print {
		.box {
			border-color: CanvasText;
		}
		.guide line {
			stroke: GrayText;
		}
		path.ink,
		text.ink {
			fill: CanvasText;
		}
		path.done {
			fill: GrayText;
		}
		path.faint,
		text.faint {
			fill: GrayText;
			fill-opacity: 0.35;
		}
	}
	@media (forced-colors: active) {
		path.ink,
		text.ink {
			fill: CanvasText;
		}
		path.done,
		path.faint,
		text.faint {
			fill: GrayText;
		}
	}
</style>
