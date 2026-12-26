<script lang="ts">
	// A question's stem or a line of a text in the study font: underlined parts, the blanks of a sentence-order
	// question (the starred one stands out), a text's numbered blanks drawn as the paper does, the pinyin over each
	// word of a low HSK paper, and a gap: its brackets printed as on a Japanese or Chinese paper, a blank line in a
	// Latin-script one (stem.ts).
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { printsGaps, stemPieces } from './stem';

	let { text, lang, size = 'l' }: { text: string; lang: string; size?: 'l' | 'm' | 'inline' } = $props();
	const pieces = $derived(stemPieces(text));
	const printedGaps = $derived(printsGaps(lang));
</script>

{#snippet gap(text: string)}{#if printedGaps}{text}{:else}<span class="blank">
			<span class="visually-hidden" lang={getLanguage()}>{t('practice.exam.run.blank')}</span>
		</span>{/if}{/snippet}

{#snippet body()}
	{#each pieces as p, i (i)}
		{#if p.kind === 'underline'}<u>
				<span class="visually-hidden" lang={getLanguage()}>
					{t('practice.exam.run.underlined')}
				</span>{#each stemPieces(p.text) as q, k (k)}{#if q.kind === 'ruby'}<ruby>
							{q.text}<rt>{q.reading}</rt>
						</ruby>{:else if q.kind === 'gap'}{@render gap(
							q.text
						)}{:else if q.kind === 'text'}{q.text}{/if}{/each}<span
					class="visually-hidden"
					lang={getLanguage()}
				>
					{t('practice.exam.run.underlinedEnd')}
				</span>
			</u>{:else if p.kind === 'blank'}<span class="blank" class:star={p.star}>
				<span class="visually-hidden" lang={getLanguage()}>
					{p.star ? t('practice.exam.run.starBlank') : t('practice.exam.run.blank')}
				</span>{#if p.star}<span aria-hidden="true">★</span>{/if}
			</span>{:else if p.kind === 'gap'}{@render gap(p.text)}{:else if p.kind === 'number'}<span class="number">
				<span class="visually-hidden" lang={getLanguage()}>
					{t('practice.exam.run.blankN', { n: p.n })}
				</span><span aria-hidden="true">{p.n}</span>
			</span>{:else if p.kind === 'ruby'}<ruby>{p.text}<rt>{p.reading}</rt></ruby>{:else}{p.text}{/if}
	{/each}
{/snippet}

{#if size === 'inline'}
	<span class="stem" {lang}>{@render body()}</span>
{:else}
	<p class="stem {size}" {lang}>{@render body()}</p>
{/if}

<style>
	.stem {
		margin: 0;
		font-family: var(--font-hanzi);
		line-height: 1.9;
		color: var(--text);
		text-align: start;
		/* A dialogue stem (A：… / B：…) keeps its lines. */
		white-space: pre-line;
	}
	.l {
		font-size: var(--font-size-l);
	}
	.m {
		font-size: var(--font-size-m);
	}
	rt {
		font-family: var(--font-ui);
		font-size: var(--font-size-xs);
		color: var(--text-secondary);
	}
	u {
		text-decoration-thickness: 2px;
		text-underline-offset: 0.3em;
		text-decoration-color: var(--accent);
	}
	.blank {
		display: inline-block;
		min-width: 3em;
		margin: 0 var(--space-1);
		border-bottom: 1px solid var(--text);
		text-align: center;
		line-height: 1.2;
	}
	.blank.star {
		color: var(--accent);
		border-bottom-color: var(--accent);
	}
	.number {
		display: inline-block;
		min-width: 1.6em;
		margin: 0 var(--space-1);
		padding: 0 var(--space-1);
		border: 1px solid var(--accent);
		border-radius: var(--radius);
		color: var(--accent);
		font-family: var(--font-ui);
		font-size: var(--font-size-xs);
		font-weight: var(--weight-bold);
		text-align: center;
		line-height: 1.5;
	}
</style>
