<script lang="ts">
	// Progress → Milestones (#363, Milestones board): how many are reached, NEXT UP (the log families closest to their
	// next threshold, contract "Next up"), ALL ACHIEVEMENTS (every milestone of the enabled families, reached or not,
	// with progress; contract 194) and REACHED (every milestone, newest first, the unseen ones "New"). The rules
	// are lib/milestones; the load is loadMilestonesPage.ts (the week's replay, so every family is there).
	import { loadErrorText } from '#lib/api/apiErrors.ts';
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDay, formatNumber } from '#lib/i18n/format.ts';
	import type { MilestonesView } from '#lib/milestones/loadMilestones.ts';
	import { loadMilestonesPage } from '#lib/milestones/loadMilestonesPage.ts';
	import AchievementBoard from '#lib/milestones/AchievementBoard.svelte';
	import { MILESTONE_TEXT, leftText, milestoneTitle } from '#lib/milestones/milestoneText.ts';
	import type { NextUp } from '#lib/milestones/nextUp.ts';
	import { onContextStale } from '#lib/studycore/currentContext.ts';
	import { ALL_WORKSPACES, onStudyChange } from '#lib/studycore/data.ts';
	import BarRow from '#lib/ui/BarRow.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import { resource } from '#lib/ui/resource.svelte.ts';
	import Row from '#lib/ui/Row.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import StateNote from '#lib/ui/StateNote.svelte';

	const session = useSession();
	const workspace = $derived(session.workspaces.current);

	const milestones = resource<MilestonesView>(
		() => {
			const ws = workspace!;
			return loadMilestonesPage(session, { id: ws.id, language: ws.language });
		},
		{
			key: () => [workspace?.id, workspace?.language, session.features.status],
			gate: () => (workspace === null ? 'no-workspace' : null),
			empty: () => false
		}
	);

	$effect(() => onContextStale(session.zone, () => void milestones.reload()));
	$effect(() => {
		const id = workspace?.id ?? null;
		const again = (touched: number): void => {
			if (id !== null && (touched === id || touched === ALL_WORKSPACES)) void milestones.reload();
		};
		const offLog = session.events.onChange(again);
		const offWrite = onStudyChange(session.study, again);
		return () => {
			offLog();
			offWrite();
		};
	});

	const left = (n: NextUp): string => leftText(n.family, n.left);
</script>

<LoadState
	resource={milestones}
	count={5}
	errorText={loadErrorText}
	noWorkspace={{ text: t('milestones.page.noWorkspace') }}
>
	{#snippet children(view: MilestonesView)}
		{@const next = view.next ?? []}
		<div class="milestones">
			{#if view.history.length === 0 && next.length === 0}
				<StateNote
					kind="empty"
					layout="inline"
					title={t('milestones.page.emptyTitle')}
					text={t('milestones.page.emptyText')}
				/>
			{:else}
				<p class="count">
					{t('milestones.page.count', { count: view.history.length, n: formatNumber(view.history.length) })}
				</p>

				{#if next.length > 0}
					<section aria-labelledby="next-up">
						<SectionHeading id="next-up" text={t('milestones.page.next')} />
						{#each next as item (item.id)}
							<BarRow
								label={milestoneTitle(item.id, new Map()) ?? item.id}
								value={left(item)}
								share={item.share}
							/>
						{/each}
					</section>
				{/if}
			{/if}

			{#if view.board !== undefined}
				<AchievementBoard board={view.board} titles={view.titles} />
			{/if}

			{#if view.history.length > 0}
				<section aria-labelledby="reached">
					<SectionHeading id="reached" text={t('milestones.page.reached')} />
					{#each view.history as item (item.id)}
						<Row
							label={view.titles.get(item.id) ?? item.id}
							sub={formatDay(item.day, { dateStyle: 'long' })}
							value={item.isNew ? MILESTONE_TEXT.isNew : undefined}
							tone="accent"
						>
							{#snippet lead()}<span class="mark"><Icon name="milestone" size={24} /></span>{/snippet}
						</Row>
					{/each}
				</section>
			{/if}
		</div>
	{/snippet}
</LoadState>

<style>
	.milestones {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-5);
		max-width: 40rem;
	}
	.count {
		margin: 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.mark {
		display: inline-flex;
		color: var(--reading-accent);
	}
</style>
