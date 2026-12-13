<script lang="ts">
	// The subtitle bar's line (#470): its words as buttons (a tap or a click opens the Reader's lookup through
	// LookupController.openAt, a mouse also gets the hover lookup through the container's listener), with the
	// readings the Reader would draw over them. The DOM follows the Reader's model (dom.ts): the line is
	// <p data-p>, each part a run <span data-r>, a part with readings cut into pieces with data-o (its UTF-16 start
	// in the run), a reading's <rt> inside its <ruby> piece. Text is only ever text: no markup from a subtitle file
	// reaches the page (the import already dropped tags and ASS overrides; Svelte escapes the rest).
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import type { LinePart } from './lineParts';

	let {
		lang,
		paragraph,
		parts,
		muted = false,
		onword
	}: {
		/** The text's language (zh, ja): which readings the romanisation setting hides. */
		lang: string;
		/** The line's paragraph in its chapter: the lookup's paragraph index. */
		paragraph: number;
		parts: LinePart[];
		/** The line has ended and the next has not begun. */
		muted?: boolean;
		onword: (offset: number) => void;
	} = $props();

	// Hidden romanisation (#284), as in the Reader: a reading of a hidden type (pinyin, romaji) is not drawn.
	const roman = useRomanisation();

	/** The UTF-16 start of each segment in its part (the data-o of its piece). */
	function offsets(part: LinePart): number[] {
		let o = 0;
		return part.segments.map((s) => {
			const at = o;
			o += s.text.length;
			return at;
		});
	}
</script>

{#snippet pieces(
	part: LinePart
)}{#each part.segments as seg, i (i)}{#if seg.rt !== undefined && roman.showsText(seg.rt, lang)}<ruby
				data-o={offsets(part)[i]}
			>
				{seg.text}<rt>{seg.rt}</rt>
			</ruby>{:else}<span data-o={offsets(part)[i]}>{seg.text}</span>{/if}{/each}{/snippet}

<p class="line" class:muted data-p={paragraph}>
	{#each parts as part, r (part.start)}{#if part.word}<button
				type="button"
				class="word"
				onclick={() => onword(part.start)}
			>
				<span data-r={r}>{@render pieces(part)}</span>
			</button>{:else}<span data-r={r}>{@render pieces(part)}</span>{/if}{/each}
</p>

<style>
	.line {
		margin: 0;
		font-family: var(--font-hanzi);
		font-size: var(--font-size-xl);
		line-height: 2;
		text-align: center;
		overflow-wrap: anywhere;
		color: var(--text);
	}

	.muted {
		color: var(--readable-muted);
	}

	rt {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
		user-select: none;
	}

	/* A word is plain text with a quiet underline, so the line still reads as a subtitle; a tap opens it. */
	.word {
		display: inline;
		margin: 0;
		padding: 0;
		border: 0;
		border-bottom: 1px solid var(--line);
		background: none;
		color: inherit;
		font: inherit;
		line-height: inherit;
		cursor: pointer;
	}

	.word:hover {
		border-bottom-color: var(--accent);
	}

	.word:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
</style>
