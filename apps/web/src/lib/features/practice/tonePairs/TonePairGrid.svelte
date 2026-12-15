<script lang="ts">
	// The tone-pair grid on the Practice list (#180; v0.11.0 Practice board, #360): the 20 pairs, a row per first
	// tone and a column per second tone, each cell its accuracy over its last answers, deeper in the accent the
	// surer it is; the band is in each cell's name (new, weak, fair, strong) and a weak cell's number is red and bold,
	// so weak pairs stand out without colour alone; a pair without words is dashed. "Practise my weakest pairs" is the
	// drill's own weakest round. Tone numbers only, no reading.
	import { t } from '#lib/i18n/index.ts';
	import { formatPercent } from '#lib/i18n/format.ts';
	import { Button, SectionHeading } from '#lib/ui/index.ts';
	import { pairAccuracy, pairTones, TONE_PAIRS, ACCURACY_WINDOW, type PairBand } from '#lib/exercises/tonePairs.ts';
	import { TONE_GLYPHS } from '#lib/exercises/tones.ts';
	import { practiceHref } from '../route';
	import type { DrillOverviewProps } from '../types';

	let { drill, items, answers }: DrillOverviewProps = $props();

	const offered = $derived(new Set(items.map((i) => i.key)));
	const cells = $derived(
		TONE_PAIRS.map((key) => {
			const grades = answers.filter((a) => a.item === key).map((a) => a.grade);
			const tones = pairTones(key)!;
			return { key, tones, has: offered.has(key), ...pairAccuracy(grades) };
		})
	);
	const rows = $derived([0, 1, 2, 3].map((r) => cells.slice(r * 5, r * 5 + 5)));
	const answered = $derived(cells.some((c) => c.answers > 0 && c.has));

	const BAND: Record<PairBand, () => string> = {
		new: () => t('practice.tonePairs.band.new'),
		weak: () => t('practice.tonePairs.band.weak'),
		fair: () => t('practice.tonePairs.band.fair'),
		strong: () => t('practice.tonePairs.band.strong')
	};

	function percent(accuracy: number | null): string {
		return accuracy === null ? '' : formatPercent(accuracy, { maximumFractionDigits: 0 });
	}

	function cellLabel(cell: (typeof cells)[number]): string {
		if (!cell.has) return t('practice.tonePairs.cell.noWords', { pair: cell.key });
		if (cell.accuracy === null) return t('practice.tonePairs.cell.new', { pair: cell.key });
		return t('practice.tonePairs.cell.label', {
			pair: cell.key,
			percent: percent(cell.accuracy),
			count: cell.answers,
			band: BAND[cell.band]()
		});
	}
</script>

<section class="grid" aria-labelledby="tone-pair-grid">
	<SectionHeading id="tone-pair-grid" text={t('practice.tonePairs.grid.title')} />
	<div class="cols" aria-hidden="true">
		<span></span>
		{#each rows[0] as cell (cell.key)}<span>{cell.tones[1]}{TONE_GLYPHS[cell.tones[1]]}</span>{/each}
	</div>
	<ul class="rows">
		{#each rows as row, r (r)}
			<li class="row-line">
				<span class="first" aria-hidden="true">{r + 1}{TONE_GLYPHS[row[0].tones[0]]}</span>
				<ul class="row" aria-label={t('practice.tonePairs.grid.row', { tone: r + 1 })}>
					{#each row as cell (cell.key)}
						<li
							class="cell band-{cell.band}"
							class:none={!cell.has}
							aria-label={cellLabel(cell)}
							data-pair={cell.key}
						>
							<span class="value" aria-hidden="true">
								{cell.has ? (cell.accuracy === null ? '·' : percent(cell.accuracy)) : '–'}
							</span>
						</li>
					{/each}
				</ul>
			</li>
		{/each}
	</ul>
	<p class="legend">{t('practice.tonePairs.grid.legend', { n: ACCURACY_WINDOW })}</p>
	{#if answered}
		<Button variant="plain" href={practiceHref({ view: 'drillWeakest', drill: drill.id })}>
			{t('practice.tonePairs.weakest')}
		</Button>
	{/if}
</section>

<style>
	.grid {
		margin-top: var(--space-4);
	}
	.cols,
	.row-line {
		display: grid;
		grid-template-columns: 1.75rem minmax(0, 1fr);
		align-items: center;
		gap: var(--space-1);
	}
	.cols {
		grid-template-columns: 1.75rem repeat(5, minmax(0, 1fr));
		color: var(--readable-muted);
		font-size: var(--font-size-xs);
		text-align: center;
	}
	.rows,
	.row {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.rows {
		display: grid;
		gap: var(--space-1);
		margin-top: var(--space-1);
	}
	.row {
		display: grid;
		grid-template-columns: repeat(5, minmax(0, 1fr));
		gap: var(--space-1);
	}
	.first {
		color: var(--readable-muted);
		font-size: var(--font-size-xs);
		font-weight: var(--weight-bold);
		text-align: center;
	}
	.cell {
		display: flex;
		align-items: center;
		justify-content: center;
		min-width: 0;
		min-height: 1.75rem;
		border-radius: var(--radius);
		background: var(--hair);
		font-size: var(--font-size-xs);
		font-weight: var(--weight-strong);
		font-variant-numeric: tabular-nums;
	}
	.cell.band-weak {
		background: color-mix(in srgb, var(--accent) 12%, var(--panel));
		color: var(--readable-bad);
		font-weight: var(--weight-heavy);
	}
	.cell.band-fair {
		background: color-mix(in srgb, var(--accent) 32%, var(--panel));
	}
	.cell.band-strong {
		background: var(--accent);
		color: var(--on-accent);
	}
	.cell.none {
		background: transparent;
		border: 1px dashed var(--line);
		color: var(--readable-muted);
	}
	.legend {
		margin: var(--space-2) 0;
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	@media (forced-colors: active) {
		.cell.band-weak {
			outline: 2px solid Highlight;
		}
	}
</style>
