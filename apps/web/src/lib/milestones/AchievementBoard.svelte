<script lang="ts">
	// The full achievement list (Progress → Milestones, contract 195): an area heading per group, one bar row per
	// family (per installed level) with its tiers reached of all, the bar filled toward the next tier and that tier
	// named under it. A row opens a sheet with how the family is earned and every tier: the day it was reached, or
	// how far away it is. Reached is said in words and by the icon, never by colour alone.
	import { formatDay, formatNumber } from '#lib/i18n/format.ts';
	import { t } from '#lib/i18n/index.ts';
	import BarRow from '#lib/ui/BarRow.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import Sheet from '#lib/ui/Sheet.svelte';
	import type { Board, BoardRow, BoardTier } from './board';
	import { amountText, areaName, familyHint, familyName, leftText } from './milestoneText';

	interface Props {
		board: Board;
		titles: ReadonlyMap<string, string>;
	}

	let { board, titles }: Props = $props();

	let open = $state<BoardRow | null>(null);

	const name = (row: BoardRow): string => row.name ?? familyName(row.family);
	const titleOf = (tier: BoardTier): string => titles.get(tier.id) ?? tier.id;

	function sub(row: BoardRow): string {
		const next = row.next;
		if (next === null) return t('milestones.board.allDone');
		const title = titleOf(next);
		if (next.threshold === null || row.value === null) return t('milestones.board.next', { title });
		const left = leftText(row.family, Math.max(0, next.threshold - row.value));
		return t('milestones.board.nextLeft', { title, left });
	}

	function status(row: BoardRow, tier: BoardTier): string {
		if (tier.day !== null) return formatDay(tier.day, { dateStyle: 'long' });
		if (tier.threshold === null || row.value === null) return t('milestones.board.locked');
		return t('milestones.board.progress', {
			value: amountText(row.family, Math.min(row.value, tier.threshold)),
			threshold: amountText(row.family, tier.threshold)
		});
	}
</script>

<section class="board" aria-labelledby="all-achievements">
	<SectionHeading id="all-achievements" text={t('milestones.board.heading')} />
	<p class="count">
		{t('milestones.board.count', {
			count: board.total,
			reached: formatNumber(board.reached),
			n: formatNumber(board.total)
		})}
	</p>
	{#each board.areas as group (group.area)}
		<div class="area">
			<SectionHeading level={3} text={areaName(group.area)} />
			{#each group.rows as row (row.key)}
				<BarRow
					label={name(row)}
					value={t('milestones.board.tiers', {
						reached: formatNumber(row.reached),
						total: formatNumber(row.tiers.length)
					})}
					share={row.share}
					sub={sub(row)}
					tone={row.next === null ? 'good' : 'muted'}
					onclick={() => (open = row)}
				>
					{#snippet lead()}
						<span class="mark" class:done={row.reached > 0}>
							<Icon name={row.reached > 0 ? 'milestone' : 'lock'} size={20} />
						</span>
					{/snippet}
				</BarRow>
			{/each}
		</div>
	{/each}
</section>

{#if open !== null}
	{@const row = open}
	<Sheet open={true} label={name(row)} title={name(row)} onclose={() => (open = null)}>
		<p class="hint">{familyHint(row.family)}</p>
		<ol class="tiers">
			{#each row.tiers as tier (tier.id)}
				<li class:reached={tier.day !== null}>
					<span class="icon" aria-hidden="true">
						<Icon name={tier.day !== null ? 'milestone' : 'lock'} size={18} />
					</span>
					<span class="title">{titleOf(tier)}</span>
					<span class="state">{status(row, tier)}</span>
				</li>
			{/each}
		</ol>
	</Sheet>
{/if}

<style>
	.board {
		display: grid;
		gap: var(--space-3);
	}
	.area {
		display: grid;
	}
	.count,
	.hint {
		margin: 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.mark {
		display: inline-flex;
		color: var(--readable-muted);
	}
	.mark.done {
		color: var(--reading-accent);
	}
	.tiers {
		margin: var(--space-3) 0 0;
		padding: 0;
		list-style: none;
	}
	.tiers li {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: var(--space-1) var(--space-3);
		padding: var(--space-2) 0;
		border-top: 1px solid var(--hair);
		color: var(--readable-muted);
	}
	.tiers li.reached {
		color: inherit;
	}
	.tiers .icon {
		display: inline-flex;
		align-self: center;
	}
	.tiers li.reached .icon {
		color: var(--reading-accent);
	}
	.title {
		flex: 1;
		font-weight: var(--weight-medium);
	}
	.state {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
</style>
