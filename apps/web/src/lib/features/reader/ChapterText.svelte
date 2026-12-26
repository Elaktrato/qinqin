<script lang="ts">
	import { isImeKey } from '#lib/ui/ime.ts';
	import { onDestroy } from 'svelte';
	import { planParagraph, type PlanSeg } from './chapterPlan';
	import { DEFAULT_DISPLAY, fontStack, readerFaces, type ReaderDisplay } from './displaySettings';
	import type { Highlight } from './highlights';
	import { highlightMark } from './highlightUi';
	import type { Run } from './paragraphText';
	import { createReveal, type Reveal } from './reveal';
	import { shownPieces, shownRuns, type Piece } from './smartReadings';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import type { LookupController } from './useLookup.svelte';
	import type { WordRange } from './wordRanges';
	import { uprightRanges } from './vertical';
	import { useApp } from '#lib/context/context.ts';
	const app = useApp();

	// Renders the chapter as real, selectable text. The markup is the
	// contract dom.ts maps against: <p data-p> per paragraph, one element
	// with data-r per run whose first text node is the displayed run text,
	// the book's furigana (when shown) in an <rt> after it. A paragraph with
	// highlights or generated readings cuts its runs into pieces instead
	// (<span>/<mark>/<ruby> with data-o, the piece's UTF-16 start in its
	// run), all inside the run's element and before its <rt>; a generated
	// <ruby> piece holds its own <rt> after the base text. Runs are written
	// without whitespace between them so no stray spaces enter CJK text.
	// Word states (#68) only add a class (w-new / w-learning, w-end on a
	// word's last piece) to existing <span data-o> / <ruby> pieces, so the
	// offsets stay the same; their styles are global (app.css). A Russian
	// stress mark (#719) is a <span data-o class="stress-mark"> piece of one
	// vowel whose mark is generated (app.css): never in the copied text. Vertical text
	// (#150) only adds a class: writing-mode on the container, and 縦中横 digits
	// as their own <span data-o class="tcy"> piece (or a cut <mark>).
	let {
		paragraphs,
		display = DEFAULT_DISPLAY,
		pieces = new Map<number, Piece[]>(),
		words = new Map<number, WordRange[]>(),
		lang,
		lookup,
		reveal = createReveal(),
		showAll = false,
		marked = new Set<number>(),
		highlights = new Map<number, Highlight[]>(),
		onhighlight,
		vertical = false,
		hidden = false,
		container = $bindable(null)
	}: {
		paragraphs: Run[][];
		/** Reading display settings: book ruby, ruby size, font. */
		display?: ReaderDisplay;
		/** Readings per paragraph (smartReadings.annotateParagraph). */
		pieces?: ReadonlyMap<number, Piece[]>;
		/** New and learning words per paragraph (wordRanges); empty when highlighting is off. */
		words?: ReadonlyMap<number, WordRange[]>;
		lang: string;
		lookup: LookupController;
		/** Hides revealed readings; BookView owns it for the `R` key. */
		reveal?: Reveal;
		/** Show all readings (also the concealed ones). */
		showAll?: boolean;
		/** Paragraphs with a bookmark: they get a margin marker. */
		marked?: ReadonlySet<number>;
		/** The highlights to draw, per paragraph (visibleHighlights' `drawn`). */
		highlights?: ReadonlyMap<number, Highlight[]>;
		/** A highlight was clicked (or Enter pressed on a focused one). */
		onhighlight?: (id: number, mark: HTMLElement) => void;
		/** Japanese vertical text (vertical.ts): vertical-rl, up to two digits upright. */
		vertical?: boolean;
		/** Listen first: the text stays in place, blurred and inert, so it cannot be read or looked up. */
		hidden?: boolean;
		container?: HTMLElement | null;
	} = $props();

	type Span = { start: number; end: number };
	function planOf(
		runs: Run[],
		drawn: Highlight[],
		list: readonly Piece[],
		ranges: readonly WordRange[],
		upright: readonly Span[]
	) {
		return planParagraph(runs, drawn, list, display.bookRuby, ranges, upright);
	}

	/** The 縦中横 runs of a paragraph's displayed text; none in horizontal text. */
	function uprightOf(runs: Run[]): Span[] {
		return vertical ? uprightRanges(runs.map((r) => r.text).join('')) : [];
	}

	/** Paragraph code-point start of run r. */
	function bookStart(runs: Run[], r: number): number {
		let at = 0;
		for (let i = 0; i < r; i++) at += Array.from(runs[i].text).length;
		return at;
	}

	// Hidden romanisation (#284): generated readings and the book's own ruby of a hidden type (pinyin or bopomofo
	// over hanzi, romaji) are not drawn; furigana keeps its own switches (display.readings, display.bookRuby).
	const roman = useRomanisation();
	const keepRuby = (rt: string): boolean => roman.showsText(rt, lang);

	const stack = $derived(fontStack(display.font, lang, app.fonts.installed));
	// A concrete reader font needs its pack face registered (#97); default is the app's.
	$effect(() => {
		app.fonts.need('reader', readerFaces(display.font, lang));
		return () => app.fonts.need('reader', []);
	});

	// A click on a highlight edits it; a click that ended a selection (a
	// drag, a double click) is the selection lookup's, and a tap's click is
	// the tap lookup's (its sheet carries the highlight actions), not ours. A
	// tap that finds no word on a highlight edits it (BookView, onTapNoWord).
	$effect(() => {
		const el = container;
		const open = onhighlight;
		if (!el || !open) return;
		const onClick = (e: MouseEvent): void => {
			const mark = highlightMark(e.target);
			if (!mark || e.button !== 0 || e.detail > 1 || lookup.fromTouch(e)) return;
			const selection = window.getSelection();
			if (selection && !selection.isCollapsed) return;
			open(mark.id, mark.el);
		};
		const onKey = (e: KeyboardEvent): void => {
			const mark = highlightMark(e.target);
			if (!mark || e.key !== 'Enter' || isImeKey(e) || e.defaultPrevented) return;
			e.preventDefault();
			open(mark.id, mark.el);
		};
		el.addEventListener('click', onClick);
		el.addEventListener('keydown', onKey);
		return () => {
			el.removeEventListener('click', onClick);
			el.removeEventListener('keydown', onKey);
		};
	});

	// A tap on a concealed word reveals it for a moment; the listeners only
	// observe, so the lookup keeps getting every event.
	$effect(() => {
		const el = container;
		if (!el) return;
		return reveal.attach(el);
	});

	onDestroy(() => reveal.reset());

	// A new chapter or script starts with every reading as the rule says.
	$effect(() => {
		void paragraphs;
		reveal.reset();
	});

	// Pointer events are delegated to the container (no per-paragraph
	// listeners). They only enhance plain text, so the container gets no
	// interactive role: keyboard users select text and get the same popup.
	$effect(() => {
		const el = container;
		if (!el) return;
		return lookup.listen(el);
	});
</script>

{#snippet piece(s: PlanSeg)}{#if s.highlight}<mark
			data-o={s.startInRun}
			data-h={s.highlight.id}
			class="hl {s.highlight.color}"
			class:noted={s.noteMark}
			class:tcy={s.upright}
		>
			{s.text}
		</mark>{:else if s.rt !== undefined}<ruby
			data-o={s.startInRun}
			class="gen"
			class:w-new={s.word === 'new'}
			class:w-learning={s.word === 'learning'}
			class:w-end={s.wordEnd}
		>
			{s.text}<rt class:concealed={s.concealed}>{s.rt}</rt>
		</ruby>{:else}<span
			data-o={s.startInRun}
			class:w-new={s.word === 'new'}
			class:w-learning={s.word === 'learning'}
			class:w-end={s.wordEnd}
			class:tcy={s.upright}
			class:stress-mark={s.stress}
			class:accent-grave={s.stress && s.accent === 'grave'}
			class:accent-tilde={s.stress && s.accent === 'tilde'}
			class:concealed={s.stress && s.concealed}
		>
			{s.text}
		</span>{/if}{/snippet}

<div
	class="chapter-text"
	class:show-all={showAll}
	class:vertical
	class:hidden-text={hidden}
	inert={hidden}
	{lang}
	bind:this={container}
	style:--reader-rt-size="{display.rubyScale}em"
	style:--reader-font={stack === 'inherit' ? undefined : stack}
>
	{#each paragraphs as allRuns, p (p)}
		{@const drawn = highlights.get(p) ?? []}
		{@const runs = shownRuns(allRuns, keepRuby)}
		{@const list = shownPieces(pieces.get(p) ?? [], keepRuby)}
		{@const ranges = words.get(p) ?? []}
		{@const upright = uprightOf(runs)}
		<!-- One <p> per paragraph whatever its content: the position observers watch these elements. -->
		<p data-p={p} class:bookmarked={marked.has(p)}>
			{#if drawn.length > 0 || ranges.length > 0 || upright.length > 0 || list.some((x) => x.source !== 'book')}{#each planOf(runs, drawn, list, ranges, upright) as g (g.run)}{#if g.ruby}<ruby
							data-r={g.run}
						>
							{#each g.segs as s (s.startInRun)}{@render piece(s)}{/each}<rt
								class:concealed={g.bookConcealed}
							>
								{g.ruby}
							</rt>
						</ruby>{:else}<span data-r={g.run}>
							{#each g.segs as s (s.startInRun)}{@render piece(s)}{/each}
						</span>{/if}{/each}{:else}{#each runs as run, r (r)}{#if run.ruby && display.bookRuby}<ruby
							data-r={r}
						>
							{run.text}<rt
								class:concealed={list.find((x) => x.source === 'book' && x.start === bookStart(runs, r))
									?.concealed}
							>
								{run.ruby}
							</rt>
						</ruby>{:else}<span data-r={r}>{run.text}</span>{/if}{/each}{/if}
		</p>
	{/each}
</div>

<style>
	/* Listen first: the text stays in place (the sentence being read still shows where it is) but cannot be read;
	   the blur grows with the reading text size. */
	.chapter-text.hidden-text {
		filter: blur(0.45em);
		user-select: none;
	}

	/* The reading column (design §9): 40em of the reader text, centred;
	   line height 2.2 leaves room for ruby. The reading settings (#234) scale
	   both: the study text size and the line spacing (also in vertical text,
	   where the line height spaces the columns). */
	.chapter-text {
		font-size: calc(1.25rem * var(--study-scale, 1));
		line-height: calc(2.2 * var(--line-scale, 1));
		max-width: 40em;
		margin-inline: auto;
		font-family: var(--reader-font, inherit);
	}

	.chapter-text p {
		position: relative;
		margin-block: 0 1em;
		margin-inline: 0;
	}

	/* Vertical text (#150): columns top to bottom, lines right to left; the
	   page (BookView) gives the column its height and scrolls it sideways.
	   Latin runs sideways (text-orientation: mixed, the default); ruby keeps
	   ruby-position: over, the right-hand side in vertical text. */
	.chapter-text.vertical {
		writing-mode: vertical-rl;
		max-width: none;
		margin-inline: 0;
	}

	/* 縦中横: one or two digits set upright across the line. */
	.tcy {
		text-combine-upright: all;
	}

	/* A bookmarked paragraph's margin marker. Decoration only: a
	   pseudo-element without text adds no DOM node (the run mapping in
	   dom.ts stays intact) and nothing for assistive technology; the
	   bookmarks panel is the accessible path. */
	.chapter-text p.bookmarked::before {
		content: '';
		position: absolute;
		/* Logical, so it sits before the first line's start in vertical text too. */
		inset-inline-start: -0.7rem;
		inset-block-start: 0.5em;
		inline-size: 0.25rem;
		block-size: 1em;
		border-radius: 0.125rem;
		background: var(--accent);
		pointer-events: none;
	}

	/* Furigana is a reading aid, not part of the text: copying or
	   selecting a passage leaves it out. */
	rt {
		font-size: var(--reader-rt-size, 0.55em);
		/* Readings are an aid: the readable muted colour (design §9 mock). */
		color: var(--readable-muted);
		user-select: none;
	}

	/* A reading of a known word: still laid out (revealing never moves the
	   text) and still in the accessibility tree, only drawn transparent.
	   Hover or a reveal (tap, Show all readings) draws it. */
	rt.concealed {
		color: transparent;
	}

	ruby:hover > rt.concealed,
	:global(ruby.revealed > rt.concealed),
	:global(.chapter-text.show-all rt.concealed) {
		color: var(--readable-muted);
	}

	@media (forced-colors: active) {
		rt,
		rt.concealed {
			color: CanvasText;
		}
	}

	/* Highlights: a soft wash of the theme under the text colour (yellow is
	   the design's --highlight-wash; green, blue and pink are 24% of their
	   own --highlight-* colour, named by hue in every theme — never a role
	   colour such as the accent, so the name says what is shown).
	   Decoration only for assistive technology: the Highlights panel is the
	   accessible path. */
	mark.hl {
		color: inherit;
		border-radius: 0.15em;
		cursor: pointer;
	}

	mark.yellow {
		background: var(--highlight-wash);
	}

	mark.green {
		background: color-mix(in srgb, var(--highlight-green) 24%, transparent);
	}

	mark.blue {
		background: color-mix(in srgb, var(--highlight-blue) 24%, transparent);
	}

	mark.pink {
		background: color-mix(in srgb, var(--highlight-pink) 24%, transparent);
	}

	/* A highlight with a note: a small dot after its last character. A
	   pseudo-element adds no DOM node, so the run mapping stays intact. */
	mark.noted::after {
		content: '';
		display: inline-block;
		width: 0.38em;
		height: 0.38em;
		margin-inline-start: 0.08em;
		vertical-align: super;
		border-radius: 50%;
		background: currentColor;
		color: var(--readable-muted);
		pointer-events: none;
	}

	mark.hl:focus-visible {
		outline: 2px solid var(--focus-colour);
		outline-offset: 1px;
	}

	/* The looked-up word: the selected wash (design §6). */
	:global(::highlight(reader-lookup)) {
		background-color: var(--selected-wash);
	}

	/* The word a saved sentence's link opened the reader at (#280): underlined, so it stays apart from a lookup. */
	:global(::highlight(reader-source)) {
		background-color: var(--selected-wash);
		text-decoration: underline 2px var(--reading-accent);
		text-underline-offset: 0.2em;
	}

	/* The sentence being read aloud (#232): a wash of the reading accent, underlined, so it stays apart from the
	   looked-up word and the learner's highlights. Not in the accessibility tree (a CSS highlight). */
	:global(::highlight(reader-aloud)) {
		background-color: color-mix(in srgb, var(--reading-accent) 16%, transparent);
		text-decoration: underline 2px var(--reading-accent);
		text-underline-offset: 0.25em;
	}

	/* Forced colours: the looked-up word is the system selection, user
	   highlights the system mark colours (their names stay in the panel). */
	@media (forced-colors: active) {
		:global(::highlight(reader-aloud)) {
			background-color: Highlight;
			color: HighlightText;
		}
		:global(::highlight(reader-lookup)) {
			background-color: Highlight;
			color: HighlightText;
		}
		:global(::highlight(reader-source)) {
			background-color: Highlight;
			color: HighlightText;
		}
		mark.hl {
			background: Mark;
			color: MarkText;
		}
	}
</style>
