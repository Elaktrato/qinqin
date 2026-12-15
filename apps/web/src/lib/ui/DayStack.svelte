<script lang="ts">
	// Stacked day bars (v0.11.0 design §6, §9; the Progress board's forecast): one column a day, bottom up Mature,
	// Young and Learning filled in their stage colours and New as an accent outline, 2px between the parts; the
	// busiest day carries its number, a vacation day says "off" and fades, today's label is in the accent, and one day
	// may carry a dashed marker with its label (the exam). An image whose name the caller gives in words; the caller's
	// key names every colour and the caller's table says every number (never colour alone).
	//
	// API: <DayStack days label offLabel names keyLabel marker? />
	//   days      { key, label, tip, today, vacation, mature, young, learning, fresh }[] — label is the axis text ('' none)
	//   offLabel  what a vacation day says ("off")
	//   names     { mature, young, learning, fresh } — the key's words, in that order (each with its swatch)
	//   keyLabel  the key list's accessible name
	//   marker    { key, label } — the day with the dashed marker
	import { formatNumber } from '#lib/i18n/format.ts';

	type Day = {
		key: string;
		label: string;
		tip: string;
		today: boolean;
		vacation: boolean;
		mature: number;
		young: number;
		learning: number;
		fresh: number;
	};
	type Names = { mature: string; young: string; learning: string; fresh: string };
	let {
		days,
		label,
		offLabel,
		names,
		keyLabel,
		marker
	}: {
		days: Day[];
		label: string;
		offLabel: string;
		names: Names;
		keyLabel: string;
		marker?: { key: string; label: string };
	} = $props();
	const KEY = ['mature', 'young', 'learning', 'fresh'] as const;

	const total = (d: Day): number => (d.vacation ? 0 : d.mature + d.young + d.learning + d.fresh);
	const max = $derived(Math.max(1, ...days.map(total)));
	const peak = $derived.by(() => {
		let at = -1;
		days.forEach((d, i) => {
			if (total(d) > 0 && (at < 0 || total(d) > total(days[at]))) at = i;
		});
		return at;
	});
	const pct = (n: number): string => `${(n / max) * 88}%`;
	const dense = $derived(days.length > 14);
</script>

<ul class="key" aria-label={keyLabel}>
	{#each KEY as part (part)}
		<li><span class="swatch {part}" aria-hidden="true"></span>{names[part]}</li>
	{/each}
</ul>
<div class="stack" class:dense role="img" aria-label={label}>
	<div class="columns" aria-hidden="true">
		{#each days as day, i (day.key)}
			<div class="column" class:vacation={day.vacation} title={day.tip}>
				{#if marker?.key === day.key}
					<span class="marker"></span>
					<span class="marker-label">{marker.label}</span>
				{/if}
				{#if day.vacation}
					<span class="off">{offLabel}</span>
				{:else}
					{#if i === peak && !dense}<span class="peak">{formatNumber(total(day))}</span>{/if}
					{#if day.fresh > 0}<span class="part fresh" style:height={pct(day.fresh)}></span>{/if}
					{#if day.learning > 0}<span class="part learning" style:height={pct(day.learning)}></span>{/if}
					{#if day.young > 0}<span class="part young" style:height={pct(day.young)}></span>{/if}
					{#if day.mature > 0}<span class="part mature" style:height={pct(day.mature)}></span>{/if}
				{/if}
			</div>
		{/each}
	</div>
	<div class="axis" aria-hidden="true">
		{#each days as day (day.key)}
			<span class:today={day.today}>{day.label}</span>
		{/each}
	</div>
</div>

<style>
	.key {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-3);
		margin: 0 0 var(--space-4);
		padding: 0;
		list-style: none;
		font-size: var(--font-size-xs);
		font-weight: var(--weight-strong);
	}
	.key li {
		display: flex;
		align-items: center;
		gap: var(--space-1);
	}
	.swatch {
		box-sizing: border-box;
		width: 12px;
		height: 12px;
		border-radius: calc(var(--radius) * 0.3);
	}
	.columns,
	.axis {
		display: flex;
		gap: var(--space-1);
	}
	.dense .columns,
	.dense .axis {
		gap: calc(var(--space-1) / 2);
	}
	.columns {
		align-items: stretch;
		height: 150px;
		border-bottom: 1px solid var(--line);
	}
	.column {
		position: relative;
		flex: 1 1 0;
		min-width: 0;
		display: flex;
		flex-direction: column;
		justify-content: flex-end;
		gap: calc(var(--space-1) / 2);
	}
	.part {
		display: block;
		min-height: 2px;
	}
	.mature {
		background: var(--stage-mature);
	}
	.young {
		background: var(--stage-young);
	}
	.learning {
		background: var(--stage-learning);
	}
	.fresh {
		background: transparent;
		box-sizing: border-box;
		border: var(--outline-width) solid var(--accent);
	}
	.peak,
	.off {
		text-align: center;
		font-size: var(--font-size-xs);
		line-height: 1.2;
	}
	.peak {
		font-weight: var(--weight-heavy);
	}
	.off {
		color: var(--readable-muted);
	}
	.marker {
		position: absolute;
		left: 50%;
		top: 0;
		bottom: 0;
		border-left: var(--outline-width) dashed var(--warn);
	}
	.marker-label {
		position: absolute;
		left: 50%;
		top: 0;
		transform: translate(-50%, -100%);
		padding: 0 var(--space-1);
		border-radius: calc(var(--radius) * 0.8);
		background: var(--panel);
		color: var(--text);
		font-size: var(--font-size-xs);
		font-weight: var(--weight-heavy);
		white-space: nowrap;
	}
	.axis {
		margin-top: var(--space-1);
	}
	.axis span {
		flex: 1 1 0;
		min-width: 0;
		text-align: center;
		font-size: var(--font-size-xs);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
		overflow: visible;
		white-space: nowrap;
	}
	.axis .today {
		font-weight: var(--weight-heavy);
		color: var(--accent);
	}
	@media (forced-colors: active) {
		.part,
		.swatch {
			background: CanvasText;
		}
		.fresh {
			background: transparent;
			border-color: CanvasText;
		}
	}
</style>
