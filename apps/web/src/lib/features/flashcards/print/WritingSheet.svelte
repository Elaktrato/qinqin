<script lang="ts">
	// The writing sheet: one block per character, kept on one page: the model and the word it comes from, the stroke
	// count and the stroke order built up one stroke per box (the new stroke in ink, the earlier ones grey), then the
	// practice rows (the first boxes faint to trace over, the rest empty). A character without stroke data gets the
	// font's glyph as its model and its faint boxes, and no stroke order (as one whose data is still on its way, which
	// does not say it has none yet).
	import { t } from '#lib/i18n/index.ts';
	import type { CharStrokes } from '#lib/writing/strokes.ts';
	import { practiceBoxes, strokeSteps, type BoxGuide, type WritingChar } from './printSheet';
	import WritingBox, { type StrokeTone } from './WritingBox.svelte';

	let {
		chars,
		strokes,
		guide,
		rows,
		trace,
		lang
	}: {
		chars: readonly WritingChar[];
		/** Each character's stroke data: null when it has none, absent while it loads. */
		strokes: ReadonlyMap<string, CharStrokes | null>;
		guide: BoxGuide;
		rows: number;
		trace: number;
		/** The `lang` of the characters (zh-Hans, zh-Hant, ja). */
		lang: string | undefined;
	} = $props();

	const boxes = $derived(practiceBoxes(rows, trace));

	function stepTones(step: number): StrokeTone[] {
		return Array.from({ length: step + 1 }, (_, i) => (i === step ? 'ink' : 'done'));
	}

	function faint(count: number): StrokeTone[] {
		return Array.from({ length: count }, () => 'faint');
	}
</script>

<div class="writing">
	{#each chars as item (item.char)}
		{@const data = strokes.get(item.char) ?? null}
		{@const pending = !strokes.has(item.char)}
		<section class="char" aria-label={item.char}>
			<div class="head">
				<div class="model">
					{#if data !== null}
						<WritingBox {guide} outlines={data.outlines} label={item.char} />
					{:else}
						<WritingBox {guide} glyph={item.char} {lang} label={item.char} />
					{/if}
				</div>
				<div class="about">
					<p class="meta">
						<span class="word" {lang}>{item.word}</span>
						{#if data !== null}
							<span class="count">{t('flashcards.print.strokes', { count: data.outlines.length })}</span>
						{:else if !pending}
							<span class="count">{t('flashcards.print.noStrokes')}</span>
						{/if}
					</p>
					{#if data !== null}
						<div class="steps">
							{#each strokeSteps(data.outlines.length) as step (step)}
								<div class="step">
									<WritingBox
										guide="none"
										outlines={data.outlines.slice(0, step + 1)}
										tones={stepTones(step)}
									/>
								</div>
							{/each}
						</div>
					{/if}
				</div>
			</div>
			{#each boxes as row, r (r)}
				<div class="row">
					{#each row as traced, i (i)}
						<div class="cell">
							{#if traced && data !== null}
								<WritingBox {guide} outlines={data.outlines} tones={faint(data.outlines.length)} />
							{:else if traced}
								<WritingBox {guide} glyph={item.char} glyphTone="faint" {lang} />
							{:else}
								<WritingBox {guide} />
							{/if}
						</div>
					{/each}
				</div>
			{/each}
		</section>
	{/each}
</div>

<style>
	.writing {
		display: grid;
		gap: var(--space-4);
	}
	.char {
		display: grid;
		gap: var(--space-2);
		break-inside: avoid;
		page-break-inside: avoid;
	}
	.head {
		display: grid;
		grid-template-columns: calc(100% / 6) 1fr;
		gap: var(--space-3);
		align-items: start;
	}
	.about {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
	}
	.meta {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-3);
		align-items: baseline;
		margin: 0;
	}
	.word {
		font-size: var(--font-size-m);
	}
	.count {
		color: var(--readable-muted);
		font-size: var(--font-size-xs);
	}
	.steps {
		display: grid;
		grid-template-columns: repeat(12, 1fr);
		gap: var(--space-1);
	}
	.row {
		display: grid;
		grid-template-columns: repeat(12, 1fr);
	}
	.cell {
		margin: 0 -1px -1px 0;
		min-width: 0;
	}
	@media print {
		.count {
			color: inherit;
		}
	}
</style>
