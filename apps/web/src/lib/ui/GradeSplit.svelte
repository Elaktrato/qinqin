<script lang="ts">
	// The grade split (v0.11.0 design §9; SessionDone "How it went"): one 8px bar split by the grades a session gave,
	// each part as wide as its count in its grade colour with 2px gaps (a grade nobody got takes no room), and under
	// it the four grades in order with a dot, the name and the count. The bar is an image named in words ("Again 2,
	// Hard 3, Good 12, Easy 3"): never colour alone. The counts come from the caller (the session log).
	//
	// API: <GradeSplit items label? />
	//   items  { tone, label, count }[] in grade order — tone 'again' | 'hard' | 'good' | 'easy'
	//   label  the image's name (default: the counts in words)
	import { formatList, formatNumber } from '#lib/i18n/format.ts';
	import { t } from '#lib/i18n/index.ts';

	type Item = { tone: 'again' | 'hard' | 'good' | 'easy'; label: string; count: number };
	let { items, label }: { items: Item[]; label?: string } = $props();

	const parts = $derived(items.filter((i) => i.count > 0));
	const words = $derived(
		label ?? formatList(items.map((i) => t('common.grade.count', { grade: i.label, count: formatNumber(i.count) })))
	);
</script>

<div class="grade-split">
	<div class="bar" role="img" aria-label={words}>
		{#each parts as part (part.tone)}
			<span class="part {part.tone}" style:flex-grow={part.count}></span>
		{/each}
	</div>
	<ul class="key" aria-hidden="true">
		{#each items as item (item.tone)}
			<li class={item.tone}><span class="dot"></span>{item.label} <b>{formatNumber(item.count)}</b></li>
		{/each}
	</ul>
</div>

<style>
	.grade-split {
		display: grid;
		gap: var(--space-2);
	}
	.bar {
		display: flex;
		gap: calc(var(--space-1) / 2);
		height: 8px;
		border-radius: 999px;
		background: var(--hair);
		overflow: hidden;
	}
	.part {
		flex-basis: 0;
		min-width: 4px;
		border-radius: 999px;
		background: var(--grade);
	}
	.again {
		--grade: var(--grade-again);
	}
	.hard {
		--grade: var(--grade-hard);
	}
	.good {
		--grade: var(--grade-good);
	}
	.easy {
		--grade: var(--grade-easy);
	}
	.key {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-1) var(--space-3);
		margin: 0;
		padding: 0;
		list-style: none;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}
	.key li {
		display: inline-flex;
		align-items: center;
		gap: calc(var(--space-1) * 1.5);
	}
	.key b {
		color: var(--text);
		font-weight: var(--weight-bold);
		font-variant-numeric: tabular-nums;
	}
	.dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--grade);
	}
	@media (forced-colors: active) {
		.bar {
			outline: 1px solid CanvasText;
		}
		.part,
		.dot {
			forced-color-adjust: none;
			background: CanvasText;
		}
	}
</style>
