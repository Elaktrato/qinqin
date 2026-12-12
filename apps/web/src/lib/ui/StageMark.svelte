<script lang="ts">
	// A stage mark (v0.11.0 design §6, §9): a glyph in the text colour with a short bar (14×3px) under it in the stage
	// colour from the shared stage module (lib/stages); New and Learning share the lighter bar; not studied is a
	// muted glyph with no bar. The accessible name says the stage in words ("学, Mature"), never colour alone.
	// Used on the character map, the radical page, the grammar list, the scripts chart, decks, search by parts and
	// handwriting results.
	//
	// API: <StageMark glyph stage lang? href? onclick? size? />
	//   stage  a Stage ('none' … 'mastered') — from lib/stages (charStage, wordStage), never computed here
	//   lang   the glyph's language (zh-Hans, ja, …) for the right font
	//   href / onclick   the mark opens something (the character page); else it is an image
	//   size   the glyph size in px (default 19)
	import { t } from '#lib/i18n/index.ts';
	import { stageLabel, type Stage } from '#lib/stages/stages.ts';

	let {
		glyph,
		stage,
		lang,
		href,
		onclick,
		size = 19
	}: {
		glyph: string;
		stage: Stage;
		lang?: string;
		href?: string;
		onclick?: (e: MouseEvent) => void;
		size?: number;
	} = $props();

	const name = $derived(t('common.stage.mark', { glyph, stage: stageLabel(stage) }));
	// New and Learning share the lighter bar (design §6): a 14 % tint under a glyph is too faint to see.
	const bar = $derived(stage === 'none' ? null : stage === 'new' ? 'learning' : stage);
</script>

{#snippet inner()}
	<span class="glyph" {lang} aria-hidden="true" style:font-size="{size}px">{glyph}</span>
	{#if bar}<span class="bar st-{bar}" aria-hidden="true"></span>{:else}<span class="bar none" aria-hidden="true"
		></span>{/if}
{/snippet}

{#if href}
	<a class="stage-mark" class:unstudied={stage === 'none'} {href} aria-label={name} data-stage={stage}>
		{@render inner()}
	</a>
{:else if onclick}
	<button
		type="button"
		class="stage-mark"
		class:unstudied={stage === 'none'}
		aria-label={name}
		data-stage={stage}
		{onclick}
	>
		{@render inner()}
	</button>
{:else}
	<span class="stage-mark" class:unstudied={stage === 'none'} role="img" aria-label={name} data-stage={stage}>
		{@render inner()}
	</span>
{/if}

<style>
	.stage-mark {
		display: inline-flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 2px;
		min-width: var(--hit);
		min-height: var(--hit);
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--text);
		font: inherit;
		text-decoration: none;
	}
	a.stage-mark,
	button.stage-mark {
		cursor: pointer;
	}
	.stage-mark:focus-visible {
		outline: var(--focus-ring);
		outline-offset: calc(-1 * var(--focus-ring-offset));
	}
	.glyph {
		font-family: var(--font-hanzi);
		line-height: 1;
	}
	.unstudied {
		color: var(--readable-muted);
	}
	.bar {
		width: 0.875rem;
		height: 3px;
		border-radius: 2px;
	}
	.none {
		visibility: hidden;
	}
	.st-learning {
		background: var(--stage-learning);
	}
	.st-young {
		background: var(--stage-young);
	}
	.st-mature {
		background: var(--stage-mature);
	}
	.st-mastered {
		background: var(--stage-mastered);
	}
	@media (forced-colors: active) {
		.bar:not(.none) {
			background: CanvasText;
		}
	}
</style>
