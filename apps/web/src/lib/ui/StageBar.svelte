<script lang="ts">
	// The stacked stage bar (v0.11.0 design §9; deck rows, the character map's level groups): one thin bar split into
	// the study stages in order, each part as wide as its count, 2px gaps; stages with no items take no room. An
	// image whose accessible name lists the counts in words ("12 New, 30 Learning, …"): never colour alone. The
	// counts come from the stage module's callers (deck numbers, mastery), never computed here.
	//
	// API: <StageBar counts total? height? label? />
	//   counts  Partial<Record<Stage, number>> — 'none' counts the not-studied rest
	//   total   the whole (default: the sum); a larger total leaves an empty track at the end
	//   height  3 (default) | 4 | 6 px
	//   label   the accessible name's start ("HSK 1"); the counts follow
	import { t } from '#lib/i18n/index.ts';
	import { formatList } from '#lib/i18n/format.ts';
	import { STAGES, stageLabel, type Stage } from '#lib/stages/stages.ts';

	let {
		counts,
		total,
		height = 3,
		label
	}: { counts: Partial<Record<Stage, number>>; total?: number; height?: 3 | 4 | 6; label?: string } = $props();

	const studied = $derived(STAGES.filter((s) => s !== 'none' && (counts[s] ?? 0) > 0));
	const sum = $derived(STAGES.reduce((n, s) => n + Math.max(0, counts[s] ?? 0), 0));
	const whole = $derived(Math.max(total ?? sum, sum, 1));
	const parts = $derived(studied.map((s) => ({ stage: s, pct: ((counts[s] ?? 0) / whole) * 100 })));
	const words = $derived(
		formatList(
			[...studied, ...((counts.none ?? 0) > 0 ? (['none'] as Stage[]) : [])].map((s) =>
				t('common.stage.count', { stage: stageLabel(s), count: counts[s] ?? 0 })
			)
		)
	);
	const name = $derived(
		sum === 0 ? t('common.stage.barEmpty') : label ? t('common.stage.barLabel', { label, counts: words }) : words
	);
</script>

<span class="stage-bar h{height}" role="img" aria-label={name}>
	{#each parts as part (part.stage)}<span class="part st-{part.stage}" style:width="{part.pct}%"></span>{/each}
</span>

<style>
	.stage-bar {
		display: flex;
		gap: 2px;
		width: 100%;
		background: var(--hair);
		border-radius: 2px;
		overflow: hidden;
	}
	.h3 {
		height: 3px;
	}
	.h4 {
		height: 4px;
	}
	.h6 {
		height: 6px;
	}
	.part {
		flex: none;
		min-width: 2px;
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
	@media (forced-colors: active) {
		.stage-bar {
			border: 1px solid CanvasText;
		}
		.part {
			background: CanvasText;
		}
	}
</style>
