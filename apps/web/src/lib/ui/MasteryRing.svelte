<script lang="ts">
	// The mastery ring (v0.11.0 design §9; Entry, search results, the reader popup): a ring filled to the mastery
	// score in its stage colour over a --hair track. Large (56px) with the percent inside and the stage name under
	// it; small (30px) without text, for rows. The stage comes from the shared stage module (lib/stages charStage)
	// unless the caller passes one (a word's stage from its schedule). The accessible name says the percent and the
	// stage ("Mastery 74 percent, Mature"); with href or onclick it opens the character stats.
	//
	// API: <MasteryRing value stage? size? href? onclick? label? />
	//   value  0–100
	//   stage  overrides charStage(value)
	//   size   'l' (default) | 's'
	//   label  the accessible name (default: the percent and the stage)
	//   caption the visible name under a large ring and in the accessible name, in place of the stage's (an entry the
	//          learner marked known without studying it says "Known", not "Not studied")
	import { t } from '#lib/i18n/index.ts';
	import { charStage, stageLabel, type Stage } from '#lib/stages/stages.ts';

	let {
		value,
		stage,
		size = 'l',
		href,
		onclick,
		label,
		caption
	}: {
		value: number;
		stage?: Stage;
		size?: 'l' | 's';
		href?: string;
		onclick?: (e: MouseEvent) => void;
		label?: string;
		caption?: string;
	} = $props();

	const pct = $derived(Math.max(0, Math.min(100, Math.round(Number.isFinite(value) ? value : 0))));
	const st = $derived(stage ?? charStage(pct));
	const stageName = $derived(caption ?? stageLabel(st));
	const name = $derived(label ?? t('common.mastery.label', { percent: pct, stage: stageName }));
	// Geometry of the boards: 56px, r 23, stroke 6; 30px, r 11.5, stroke 3.5.
	const g = $derived(size === 'l' ? { box: 56, r: 23, w: 6 } : { box: 30, r: 11.5, w: 3.5 });
	const c = $derived(2 * Math.PI * g.r);
	const dash = $derived(`${((pct / 100) * c).toFixed(1)} ${c.toFixed(1)}`);
</script>

{#snippet inner()}
	<svg width={g.box} height={g.box} viewBox="0 0 {g.box} {g.box}" aria-hidden="true">
		<circle class="track" cx={g.box / 2} cy={g.box / 2} r={g.r} stroke-width={g.w} />
		{#if pct > 0}
			<circle
				class="fill st-{st}"
				cx={g.box / 2}
				cy={g.box / 2}
				r={g.r}
				stroke-width={g.w}
				stroke-dasharray={dash}
				transform="rotate(-90 {g.box / 2} {g.box / 2})"
			/>
		{/if}
		{#if size === 'l'}<text x={g.box / 2} y={g.box / 2 + 5} text-anchor="middle">{pct}%</text>{/if}
	</svg>
	{#if size === 'l'}<span class="stage" aria-hidden="true">{stageName}</span>{/if}
{/snippet}

{#if href}
	<a class="mastery-ring {size}" {href} aria-label={name}>{@render inner()}</a>
{:else if onclick}
	<button type="button" class="mastery-ring {size}" aria-label={name} {onclick}>{@render inner()}</button>
{:else}
	<span class="mastery-ring {size}" role="img" aria-label={name}>{@render inner()}</span>
{/if}

<style>
	.mastery-ring {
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
	a.mastery-ring,
	button.mastery-ring {
		cursor: pointer;
	}
	.mastery-ring:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
		border-radius: var(--radius);
	}
	circle {
		fill: none;
	}
	.track {
		stroke: var(--hair);
	}
	.fill {
		stroke-linecap: round;
	}
	.st-none {
		stroke: var(--stage-none);
	}
	.st-new {
		stroke: var(--stage-new);
	}
	.st-learning {
		stroke: var(--stage-learning);
	}
	.st-young {
		stroke: var(--stage-young);
	}
	.st-mature {
		stroke: var(--stage-mature);
	}
	.st-mastered {
		stroke: var(--stage-mastered);
	}
	text {
		fill: var(--text);
		font-family: var(--font-ui);
		font-size: 14px;
		font-weight: var(--weight-heavy);
	}
	.stage {
		font-size: 0.6875rem;
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	@media (forced-colors: active) {
		.track {
			stroke: GrayText;
		}
		.fill {
			stroke: CanvasText;
		}
		text {
			fill: CanvasText;
		}
	}
</style>
