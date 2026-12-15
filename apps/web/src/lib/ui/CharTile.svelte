<script lang="ts">
	// A character tile (v0.11.0 design §6, §9; the DictionaryMany strip, #361): the glyph on a soft square with a
	// faint writing grid, the stage bar under it in the stage colour (New and Learning share the lighter bar; not
	// studied: a muted glyph, no bar) and the reading under the tile. One link named by the glyph, its reading and the
	// stage in words — never colour alone.
	//
	// API: <CharTile glyph stage href reading? readingLang? lang? />
	//   stage  from lib/stages (charStage), never computed here
	import { t } from '#lib/i18n/index.ts';
	import { stageLabel, type Stage } from '#lib/stages/stages.ts';

	let {
		glyph,
		stage,
		href,
		reading,
		readingLang,
		lang
	}: { glyph: string; stage: Stage; href: string; reading?: string; readingLang?: string; lang?: string } = $props();

	const name = $derived(
		t('common.stage.mark', { glyph: reading ? `${glyph}, ${reading}` : glyph, stage: stageLabel(stage) })
	);
	const bar = $derived(stage === 'none' ? null : stage === 'new' ? 'learning' : stage);
</script>

<a class="char-tile" class:unstudied={stage === 'none'} {href} aria-label={name} data-stage={stage}>
	<span class="square" aria-hidden="true">
		<svg class="grid" viewBox="0 0 58 58" aria-hidden="true"><path d="M29 6V52M6 29H52" /></svg>
		<span class="glyph" {lang}>{glyph}</span>
		<span class="bar {bar ? `st-${bar}` : 'none'}"></span>
	</span>
	{#if reading}<span class="reading" lang={readingLang} aria-hidden="true">{reading}</span>{/if}
</a>

<style>
	.char-tile {
		display: inline-flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-1);
		flex: 0 0 auto;
		color: var(--text);
		text-decoration: none;
	}
	.char-tile:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
		border-radius: var(--radius);
	}
	.square {
		position: relative;
		display: grid;
		place-items: center;
		width: 3.625rem;
		height: 3.625rem;
		border-radius: var(--radius-large);
		background: var(--raised);
	}
	.grid {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
	}
	.grid path {
		fill: none;
		stroke: var(--line);
		stroke-width: 1;
		stroke-dasharray: 2 4;
	}
	.glyph {
		position: relative;
		font-family: var(--font-hanzi);
		font-size: var(--font-size-xxl);
		line-height: 1;
	}
	.unstudied .glyph {
		color: var(--readable-muted);
	}
	.bar {
		position: absolute;
		bottom: var(--space-1);
		width: 1.125rem;
		height: 3px;
		border-radius: calc(var(--radius) / 5);
	}
	.bar.none {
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
	.reading {
		font-size: var(--font-size-xs);
		font-weight: var(--weight-bold);
		color: var(--reading-accent);
	}
	@media (forced-colors: active) {
		.bar:not(.none) {
			background: CanvasText;
		}
	}
</style>
