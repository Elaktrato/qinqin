<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { IconButton } from '#lib/ui/index.ts';
	import { HIGHLIGHT_COLORS } from './highlights';
	import { HIGHLIGHT_IN, type HighlightActions } from './highlightUi';

	// The selection popup's action bar (ReaderSelect board, #362): the word
	// "Highlight" on a line above (visible only: the group's name says it to assistive tech), four colour
	// swatches (28px circles in 44px targets, the last used one ringed), a
	// hairline, then the icon actions — highlight in the last colour and open
	// the editor on its note, and read the selection aloud. The `h` key does what the marked (last used) swatch does.
	// While the highlights are loading (or failed to) the buttons still
	// answer, with the same message the `h` key gets, shown under them.
	// `live`: inside the phone sheet the page's own live regions are inert,
	// so the notice is the status region that announces the result.
	let { actions, live = false }: { actions: HighlightActions; live?: boolean } = $props();
</script>

<div
	class="hl-bar"
	class:not-ready={!actions.ready}
	role="group"
	aria-label={t('reader.highlights.bar')}
	aria-describedby={actions.notice ? 'hl-bar-notice' : undefined}
>
	<span class="caption" aria-hidden="true">{t('reader.highlights.caption')}</span>
	{#each HIGHLIGHT_COLORS as color (color)}
		<button
			type="button"
			class="swatch {color}"
			class:last={color === actions.color}
			aria-label={color === actions.color
				? t('reader.highlights.lastUsed', { label: t(HIGHLIGHT_IN[color]) })
				: t(HIGHLIGHT_IN[color])}
			title={color === actions.color
				? t('reader.highlights.lastUsedShort', { label: t(HIGHLIGHT_IN[color]) })
				: t(HIGHLIGHT_IN[color])}
			onclick={() => actions.pick(color)}
		></button>
	{/each}
	<span class="sep" aria-hidden="true"></span>
	<IconButton
		label={t('reader.highlights.withNote')}
		icon="note"
		tone="accent"
		placement="above"
		onclick={() => actions.note()}
	/>
	{#if actions.readAloud}
		<!-- Read the selection aloud (#232): on a phone the only way, the sheet covers the reader's own button. -->
		<IconButton
			label={t('reader.aloud.start')}
			icon="sound"
			tone="accent"
			placement="above"
			onclick={() => actions.readAloud?.()}
		/>
	{/if}
</div>
<p class="hl-notice" id="hl-bar-notice" role={live ? 'status' : undefined} aria-live={live ? 'polite' : undefined}>
	{actions.notice}
</p>

<style>
	.hl-bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1);
		margin: 0 0 var(--space-1);
	}

	/* On a line of its own above the circles: beside them it pushed the read-aloud button onto a second line on a
	   phone. */
	.caption {
		flex-basis: 100%;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	/* A small phone (320 px) wraps the bar onto two lines anyway: there the word goes in front of the circles, so it
	   costs no line and the popup's word actions stay on the screen. */
	@media (max-width: 22rem) {
		.caption {
			flex-basis: auto;
			margin-inline-end: var(--space-1);
			font-size: var(--font-size-xs);
		}
	}

	.swatch {
		box-sizing: border-box;
		display: inline-grid;
		place-items: center;
		width: var(--hit);
		height: var(--hit);
		padding: 0;
		border: 0;
		border-radius: 50%;
		background: transparent;
		cursor: pointer;
	}
	.swatch::before {
		content: '';
		width: 1.75rem;
		height: 1.75rem;
		border-radius: 50%;
		border: 1px solid var(--line);
		background: var(--swatch);
	}
	.swatch:focus-visible {
		outline: var(--focus-ring);
		outline-offset: calc(-1 * var(--space-1));
	}

	/* The colour a new highlight gets (and the `h` key uses): a ring in its colour around a gap. */
	.swatch.last::before {
		outline: 2px solid var(--swatch);
		outline-offset: 2px;
	}

	.swatch.yellow {
		--swatch: var(--highlight-yellow);
	}

	.swatch.green {
		--swatch: var(--highlight-green);
	}

	.swatch.blue {
		--swatch: var(--highlight-blue);
	}

	.swatch.pink {
		--swatch: var(--highlight-pink);
	}

	.sep {
		width: 1px;
		height: 1.5rem;
		margin: 0 var(--space-1);
		background: var(--hair);
	}

	.not-ready {
		color: var(--readable-muted);
	}

	.hl-notice {
		margin: 0 0 var(--space-1);
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}

	.hl-notice:empty {
		margin: 0;
	}

	@media (forced-colors: active) {
		.swatch::before {
			forced-color-adjust: none;
			border-color: CanvasText;
		}
		.swatch.last::before {
			outline-color: Highlight;
		}
	}
</style>
