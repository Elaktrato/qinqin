<script lang="ts">
	// The theme editor's live preview (#311): real parts of the app painted with the draft — a flashcard with its
	// grade buttons, reader text with word marks, a highlight and the lookup popup, buttons and tags, and the stage
	// ramp of the heatmap. The draft's tokens are custom properties on this box only (previewStyle: `--name: #hex`
	// and nothing else), so the rest of the page keeps the painted theme. The samples are inert: nothing in them can
	// be focused or pressed.
	import { t } from '#lib/i18n/index.ts';
	import { STAGES } from '#lib/stages/stages.ts';
	import { previewStyle } from '#lib/theme/editor.ts';
	import type { Theme } from '#lib/theme/types.ts';
	import { Button, Tag } from '#lib/ui/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { SAMPLE_SENTENCE, SAMPLE_WORD } from './samples';

	const SAMPLE_LANG = studyLang('zh');

	let { theme, accent = null }: { theme: Theme; accent?: string | null } = $props();

	const style = $derived(previewStyle(theme, accent));
</script>

<figure class="preview" aria-label={t('settings.themeEditor.preview.label')}>
	{#if style !== null}
		<div class="paint" {style} data-scheme={theme.scheme} inert>
			<div class="surface">
				<section class="card">
					<span class="card-tags">
						<Tag>{t('settings.themeEditor.preview.level')}</Tag><Tag tone="accent">
							{t('settings.themeEditor.preview.new')}
						</Tag>
					</span>
					<p class="hanzi" lang={SAMPLE_LANG}>{SAMPLE_WORD}</p>
					<p class="meaning">{t('settings.themeEditor.preview.meaning')}</p>
					<div class="grades">
						<span class="grade again">{t('study.grade.again')}</span>
						<span class="grade hard">{t('study.grade.hard')}</span>
						<span class="grade good">{t('study.grade.good')}</span>
						<span class="grade easy">{t('study.grade.easy')}</span>
					</div>
				</section>

				<section class="reader">
					<p class="text" lang={SAMPLE_LANG}>
						{#each SAMPLE_SENTENCE as part, i (i)}{#if part.mark === 'highlight'}<mark>
									{part.text}
								</mark>{:else if part.mark}<span class={part.mark}>
									{part.text}
								</span>{:else}{part.text}{/if}{/each}
					</p>
					<div class="popup">
						<p class="head" lang={SAMPLE_LANG}>{SAMPLE_WORD}</p>
						<p class="reading">{t('settings.themeEditor.preview.readingLabel')}</p>
						<p class="meaning">{t('settings.themeEditor.preview.meaning')}</p>
						<p class="error">{t('settings.themeEditor.preview.error')}</p>
						<Button variant="primary">{t('settings.themeEditor.preview.add')}</Button>
					</div>
				</section>

				<section class="controls">
					<div class="buttons">
						<Button variant="primary">{t('settings.themeEditor.preview.primary')}</Button>
						<Button>{t('settings.themeEditor.preview.secondary')}</Button>
						<Button variant="filled">{t('settings.themeEditor.preview.filled')}</Button>
						<Button tone="danger">{t('settings.themeEditor.preview.danger')}</Button>
					</div>
					<div class="stages" aria-hidden="true">
						{#each STAGES as stage (stage)}<span class="cell st-{stage}"></span>{/each}
					</div>
					<p class="muted">{t('settings.themeEditor.preview.muted')}</p>
				</section>
			</div>
			<div class="chrome-bar">
				<span>{t('settings.themeEditor.preview.frame')}</span><span class="dot"></span>
			</div>
		</div>
	{/if}
</figure>

<style>
	.preview {
		margin: 0;
	}
	/* The draft's own surface: the frame (chrome) around the content surface (panel). */
	.paint {
		color: var(--text);
		background: var(--chrome);
		border-radius: var(--radius-large);
		border: 1px solid var(--hair);
		overflow: hidden;
		forced-color-adjust: none;
	}
	/* The menu bar sample: its label and dot inset like the panel's content above (the panel's margin plus its padding). */
	.chrome-bar {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: var(--space-3) calc(var(--space-2) + var(--space-4));
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.dot {
		width: 0.5rem;
		height: 0.5rem;
		border-radius: 50%;
		background: var(--accent);
	}
	.surface {
		display: grid;
		gap: var(--space-4);
		margin: var(--space-2);
		margin-bottom: 0;
		padding: var(--space-4);
		background: var(--panel);
		border-radius: var(--radius-large);
	}
	.surface p {
		margin: 0;
	}
	.card {
		display: grid;
		gap: var(--space-2);
		justify-items: center;
		padding: var(--space-3);
		background: var(--raised);
		border-radius: var(--radius);
	}
	.card-tags {
		display: flex;
		gap: var(--space-2);
		justify-self: start;
	}
	.hanzi {
		font-size: var(--font-size-xxl);
		line-height: var(--line-tight);
	}
	.meaning,
	.muted {
		color: var(--readable-muted);
	}
	.grades {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-3);
	}
	.grade {
		text-decoration: underline;
		text-decoration-thickness: 2px;
		text-underline-offset: 0.25em;
		font-weight: var(--weight-strong);
	}
	.grade.again {
		color: var(--readable-grade-again);
		text-decoration-color: var(--grade-again);
	}
	.grade.hard {
		color: var(--readable-grade-hard);
		text-decoration-color: var(--grade-hard);
	}
	.grade.good {
		color: var(--readable-grade-good);
		text-decoration-color: var(--grade-good);
	}
	.grade.easy {
		color: var(--readable-grade-easy);
		text-decoration-color: var(--grade-easy);
	}
	.reader {
		display: grid;
		gap: var(--space-3);
	}
	.text {
		font-size: var(--font-size-l);
		line-height: 2;
		overflow-wrap: anywhere;
	}
	.new {
		text-decoration: underline solid var(--accent) 2px;
		text-underline-offset: 0.3em;
	}
	.learning {
		text-decoration: underline dotted var(--warn) 2px;
		text-underline-offset: 0.3em;
	}
	.selected {
		background: var(--selected-wash);
		border-radius: 2px;
	}
	mark {
		background: var(--highlight-wash);
		color: var(--text);
	}
	/* The lookup popup: a floating layer (panel, the floating layer edge, the float shadow). */
	.popup {
		display: grid;
		gap: var(--space-1);
		justify-items: start;
		padding: var(--space-3);
		background: var(--panel);
		border-radius: var(--radius-large);
		border: 1px solid var(--float-edge);
		box-shadow: var(--shadow-float);
	}
	.head {
		font-size: var(--font-size-xl);
	}
	.reading {
		color: var(--reading-accent);
	}
	.error {
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
		color: var(--readable-bad);
	}
	.controls {
		display: grid;
		gap: var(--space-3);
	}
	.buttons {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.stages {
		display: flex;
		gap: var(--space-1);
	}
	.cell {
		width: 1.5rem;
		height: 1.5rem;
		border-radius: 4px;
	}
	.st-none {
		box-sizing: border-box;
		border: 1px solid var(--stage-none);
	}
	.st-new {
		background: var(--stage-new);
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
</style>
