<script lang="ts">
	// Your year's words: words known at the end of each week since the first active one (knownInYear.ts), and the
	// hardest words, the ones most often graded Again, each a link to its entry.
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import TrendLine from '#lib/ui/TrendLine.svelte';
	import type { KnownInYear } from './knownInYear';
	import type { YearReview } from './yearReview';
	import { dayName } from './yearText';

	let { review, known, language }: { review: YearReview; known: KnownInYear; language: string } = $props();

	const points = $derived(known.points);
	const lastCount = $derived(points.at(-1)?.count ?? 0);
	// Only a gain is named, as on the tile: a flat or falling year shows in the line itself.
	const gain = $derived(Math.max(0, lastCount - known.start));
	const most = $derived(review.hardest[0]?.again ?? 0);
</script>

{#if points.length > 1 && lastCount > 0}
	<section aria-labelledby="year-known-heading">
		<SectionHeading id="year-known-heading" text={t('stats.year.known.heading')}>
			{#snippet actions()}{#if gain > 0}<span class="meta">
						{t('stats.year.stat.knownGain', {
							count: gain,
							n: formatNumber(gain),
							year: String(review.year)
						})}
					</span>{/if}{/snippet}
		</SectionHeading>
		<TrendLine
			label={t('stats.year.known.label', {
				first: formatNumber(points[0].count),
				last: formatNumber(lastCount)
			})}
			points={points.map((p) => ({
				value: p.count,
				tip: t('stats.year.known.tip', { date: dayName(p.to), count: p.count, n: formatNumber(p.count) })
			}))}
		/>
	</section>
{/if}

{#if review.hardest.length > 0}
	<section aria-labelledby="year-hardest-heading">
		<SectionHeading id="year-hardest-heading" text={t('stats.year.hardest.heading')}>
			{#snippet actions()}<span class="meta">{t('stats.year.hardest.meta')}</span>{/snippet}
		</SectionHeading>
		<ol class="hardest">
			{#each review.hardest as word (word.entryId)}
				<li>
					<a href="/entry/{word.entryId}">
						{#if word.written !== null}
							<span class="word" lang={studyLang(language)}>{word.written}</span>
						{:else}
							<span class="word">{t('stats.year.hardest.unnamed', { id: word.entryId })}</span>
						{/if}
						<span class="bar" aria-hidden="true">
							<span style:width="{(word.again / Math.max(1, most)) * 100}%"></span>
						</span>
						<span class="value">
							{t('stats.year.hardest.value', {
								again: formatNumber(word.again),
								count: word.reviews,
								n: formatNumber(word.reviews)
							})}
						</span>
					</a>
				</li>
			{/each}
		</ol>
	</section>
{/if}

<style>
	section {
		display: grid;
		gap: var(--space-2);
	}
	.meta {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.hardest {
		display: grid;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.hardest a {
		display: grid;
		grid-template-columns: minmax(4rem, auto) minmax(0, 1fr) auto;
		align-items: center;
		gap: var(--space-3);
		min-height: 44px;
		border-bottom: 1px solid var(--hair);
		color: inherit;
		text-decoration: none;
	}
	.hardest a:hover .word {
		color: var(--reading-accent);
	}
	.hardest a:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.word {
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
	}
	.bar {
		height: 6px;
		border-radius: calc(var(--radius) * 0.3);
		background: var(--hair);
		overflow: hidden;
	}
	.bar span {
		display: block;
		height: 100%;
		background: var(--grade-again);
	}
	.value {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
		white-space: nowrap;
	}
	@media (forced-colors: active) {
		.bar span {
			background: CanvasText;
		}
	}
</style>
