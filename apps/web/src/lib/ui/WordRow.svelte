<script lang="ts">
	// A dictionary row (v0.11.0 design §5, §9, §12; Dictionary, Lookups, Character boards; #361): the word large,
	// beside it the reading in the accent, the first meaning (one line, muted) and the tags (TagList: level first, at
	// most three, "+n"), and the small mastery ring at the end. The whole row is one link (or button) named by what it
	// shows, the word first, then the reading, meaning, tags and ring (#369: the visible text is the name, WCAG 2.5.3, so
	// a voice user can say the meaning too).
	//
	// API: <WordRow word href? onclick? reading? readingLang? gloss? glossLang? glossLabel? tags? ring? lang? selected? id? tabindex? onkeydown? />
	//   word         the written form; lang its language (zh-Hans, ja, …)
	//   wordContent  draws the word instead of the plain text (a Russian word with its stress marks); `word` stays its text
	//   glossLang    the language of the meaning (its dictionary's gloss language); absent: the page's
	//   glossLabel   a tag before the meaning, in the interface language (a rude meaning's mark, "vulgar"; #789)
	//   reading      the reading as shown (hidden romanisation is the caller's: pass nothing to hide it)
	//   ring         { value, stage } from lib/entry/entryMastery (stage module); absent: no ring
	//   selected     the row whose entry is open beside the list (aria-current)
	//   onclick      also runs on a link row (the caller may cancel the navigation)
	import type { Snippet } from 'svelte';
	import type { Stage } from '#lib/stages/stages.ts';
	import MasteryRing from './MasteryRing.svelte';
	import Tag from './Tag.svelte';
	import TagList from './TagList.svelte';
	import type { TagItem } from './tags';

	let {
		word,
		wordContent,
		href,
		onclick,
		reading,
		readingLang,
		gloss,
		glossLang,
		glossLabel,
		tags = [],
		ring,
		lang,
		selected = false,
		id,
		tabindex,
		onkeydown,
		...rest
	}: {
		word: string;
		wordContent?: Snippet;
		href?: string;
		onclick?: (e: MouseEvent) => void;
		reading?: string;
		readingLang?: string;
		gloss?: string;
		glossLang?: string;
		glossLabel?: string;
		tags?: TagItem[];
		ring?: { value: number; stage: Stage };
		lang?: string;
		selected?: boolean;
		id?: string;
		tabindex?: number;
		onkeydown?: (e: KeyboardEvent) => void;
		[attr: string]: unknown;
	} = $props();

	const uid = $props.id();
</script>

{#snippet inner()}
	<span class="word" {lang}>
		{#if wordContent}{@render wordContent()}{:else}{word}{/if}
	</span>
	<span class="body">
		{#if reading}<span class="reading" id="{uid}-r" lang={readingLang}>{reading}</span>{/if}
		{#if gloss}<span class="gloss" id="{uid}-g">
				{#if glossLabel}<span class="label"><Tag>{glossLabel}</Tag></span>{' '}{/if}<span lang={glossLang}>
					{gloss}
				</span>
			</span>{/if}
		{#if tags.length > 0}<span class="tags" id="{uid}-t"><TagList {tags} /></span>{/if}
	</span>
	{#if ring}<span class="ring" id="{uid}-m"><MasteryRing value={ring.value} stage={ring.stage} size="s" /></span>{/if}
{/snippet}

{#if href}
	<a
		{...rest}
		class="word-row"
		class:selected
		{href}
		{id}
		{tabindex}
		aria-current={selected ? 'true' : undefined}
		{onclick}
		{onkeydown}
		onauxclick={(e) => {
			if (e.button === 1) onclick?.(e);
		}}
	>
		{@render inner()}
	</a>
{:else}
	<button {...rest} type="button" class="word-row" class:selected {id} {tabindex} {onclick} {onkeydown}>
		{@render inner()}
	</button>
{/if}

<style>
	.word-row {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		width: 100%;
		min-height: var(--row-min);
		padding: var(--space-3) 0;
		border: 0;
		border-bottom: 1px solid var(--hair);
		background: transparent;
		color: var(--text);
		font: inherit;
		text-align: start;
		text-decoration: none;
		cursor: pointer;
	}
	.word-row:focus-visible {
		outline: var(--focus-ring);
		outline-offset: calc(-1 * var(--focus-ring-offset));
	}
	.selected {
		background: var(--selected-wash);
		padding-inline: var(--space-3);
	}
	.word {
		flex: 0 1 auto;
		min-width: min(4rem, 30%);
		font-family: var(--font-hanzi);
		font-size: calc(var(--font-size-xl) * 1.08 * min(var(--study-scale, 1), 1.5));
		font-weight: var(--weight-medium);
		line-height: 1.15;
	}
	/* A Russian word in the Cyrillic face of the study text (lib/fonts/hanzi.css, #713), not the hanzi stack. */
	.word:lang(ru) {
		font-family: var(--font-cyrl, var(--font-ui));
	}
	/* The body takes the room the word leaves (a basis of 0): a long meaning, or a meaning with its label, never squeezes
	   the word into breaking (кончать, #789); the meaning line is cut with an ellipsis instead. */
	.body {
		flex: 1 1 0;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: calc(var(--space-1) - 1px);
	}
	/* At 200 % text the line gives way, not the screen (#369): the reading wraps, the tags are clipped (TagList's
	   "+n" already says there are more). */
	.reading {
		overflow-wrap: anywhere;
		color: var(--reading-accent);
		font-size: var(--font-size-m);
		font-weight: var(--weight-bold);
	}
	.gloss {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.label {
		margin-inline-end: var(--space-1);
	}
	.tags {
		margin-top: calc(var(--space-1) - 1px);
		overflow: hidden;
	}
	.ring {
		flex: 0 0 auto;
		pointer-events: none;
	}
</style>
