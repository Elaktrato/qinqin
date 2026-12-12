<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import {
		WORD_STATES,
		wordStateCounts,
		wordStateShares,
		wordStateSummary,
		type WordStatesResult
	} from '#lib/stats/wordStates.ts';
	import { contextForData, onContextStale } from '#lib/studycore/currentContext.ts';
	import { loadStudyHistory, onStudyChange, touches } from '#lib/studycore/data.ts';
	import { activeWeights } from '#lib/studycore/readModel.ts';
	import { flashcardsHref } from '#lib/features/flashcards/route.ts';
	import WidgetCard from './WidgetCard.svelte';
	import { WidgetLoad } from './widgetLoad.svelte';
	import type { WidgetStatus } from './types';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	// Word states (the flashcards feature): how many words are new, learning,
	// young or mature. Stats shows a per-deck table under the overall
	// bar; the home variant (compact) shows the overall numbers only.

	let { compact = false }: { compact?: boolean } = $props();

	let noWorkspace = $state(false);
	// The last counts of this workspace show at once on a revisit (#290).
	const shown = new WidgetLoad<WordStatesResult>(session, 'word-states', session.workspaces.current?.id ?? null);
	const result = $derived(shown.value);

	const workspaceId = $derived(session.workspaces.current?.id ?? null);
	const headingId = $derived(compact ? 'word-states-home-heading' : 'word-states-heading');

	const overall = $derived(result?.overall ?? null);
	const shares = $derived(overall === null ? [] : wordStateShares(overall));
	const status = $derived<WidgetStatus>(
		noWorkspace
			? 'no-workspace'
			: shown.loading
				? 'loading'
				: shown.error
					? 'error'
					: (overall?.total ?? 0) === 0
						? 'empty'
						: 'ready'
	);

	async function load(workspace: number | null, force = false): Promise<void> {
		noWorkspace = workspace === null;
		if (workspace === null) {
			shown.clear();
			return;
		}
		await shown.run(
			workspace,
			async () => {
				const data = await loadStudyHistory(session.study, workspace, { force });
				return wordStateCounts(
					data.cards,
					data.reviews,
					data.decks,
					new Date(),
					activeWeights(data),
					contextForData(session.zone, data, workspace).clock
				);
			},
			(err) => errorText(err, t('widgets.words.loadFailed'))
		);
	}

	$effect(() => {
		void load(workspaceId);
	});
	$effect(() => onContextStale(session.zone, () => void load(workspaceId)));
	// A write, a refresh behind the held rows (#290) or a posted review changes the counts.
	$effect(() => {
		const id = workspaceId;
		const again = (touched: number): void => {
			if (touches(touched, id)) void load(id);
		};
		const offLog = session.events.onChange(again);
		const offWrite = onStudyChange(session.study, again);
		return () => {
			offLog();
			offWrite();
		};
	});

	// The per-deck table scrolls sideways on narrow screens: a visible hint
	// says so while columns are hidden to the right. Screen readers get the
	// whole table, so the hint is hidden from them.
	let tableWrap = $state<HTMLDivElement | null>(null);
	let moreRight = $state(false);

	function measure(): void {
		const el = tableWrap;
		moreRight = el !== null && el.scrollLeft + el.clientWidth < el.scrollWidth - 1;
	}

	$effect(() => {
		const el = tableWrap;
		if (el === null) return;
		measure();
		if (typeof ResizeObserver === 'undefined') return;
		const observer = new ResizeObserver(measure);
		observer.observe(el);
		// The table's own width changes with the deck names and numbers.
		if (el.firstElementChild) observer.observe(el.firstElementChild);
		return () => observer.disconnect();
	});
</script>

<WidgetCard
	title={t('widgets.words.title')}
	{headingId}
	{status}
	noWorkspaceText={t('widgets.words.noWorkspace')}
	loadingText={t('widgets.words.loading')}
	error={shown.error}
	stale={shown.stale}
	onretry={() => void load(workspaceId, true)}
	emptyText={t('widgets.words.empty')}
>
	{#if overall !== null}
		<p class="lead">
			<strong>{overall.total}</strong>
			{t('widgets.words.inDecks', { count: overall.total })}
			<strong>{overall.new}</strong>
			{t('widgets.words.waiting', { count: overall.new })}
		</p>

		<div class="bar" role="img" aria-label={wordStateSummary(overall)}>
			{#each shares as part (part.state)}
				<span class="seg ws-{part.state}" style:flex-grow={part.share}></span>
			{/each}
		</div>

		<ul class="legend">
			{#each WORD_STATES as item (item.state)}
				<li>
					<span class="swatch ws-{item.state}" aria-hidden="true"></span>
					{item.label} <strong>{overall[item.state]}</strong>
				</li>
			{/each}
		</ul>

		{#if !compact && result !== null && result.decks.length > 0}
			<!-- Scrolls sideways when the columns do not fit; focusable so keyboards can scroll it. -->
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<div
				class="table-wrap"
				class:more-right={moreRight}
				tabindex="0"
				role="region"
				aria-label={t('widgets.words.perDeck')}
				bind:this={tableWrap}
				onscroll={measure}
			>
				<table>
					<caption class="sr">{t('widgets.words.perDeck')}</caption>
					<thead>
						<tr>
							<th scope="col">{t('widgets.words.deck')}</th>
							{#each WORD_STATES as item (item.state)}
								<th scope="col" class="num">{item.label}</th>
							{/each}
							<th scope="col" class="num">{t('widgets.words.total')}</th>
						</tr>
					</thead>
					<tbody>
						{#each result.decks as row (row.id)}
							<tr>
								<th scope="row">
									<a href={flashcardsHref({ view: 'deck', deckId: row.id })}>{row.name}</a>
								</th>
								{#each WORD_STATES as item (item.state)}
									<td class="num">{row.counts[item.state]}</td>
								{/each}
								<td class="num">{row.counts.total}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
			{#if moreRight}
				<p class="scroll-hint" aria-hidden="true">{t('widgets.words.scrollHint')}</p>
			{/if}
		{/if}

		<p class="note">
			{t('widgets.words.note')}
		</p>
	{/if}
</WidgetCard>

<style>
	.lead {
		margin: 0;
		font-size: 0.9rem;
	}

	.bar {
		display: flex;
		height: 0.75rem;
		margin-top: 0.6rem;
		overflow: hidden;
		border-radius: 999px;
		border: 1px solid color-mix(in srgb, currentColor 18%, transparent);
		background: color-mix(in srgb, currentColor 6%, transparent);
	}

	.seg {
		flex-basis: 0;
		min-width: 3px;
	}

	/* Text carries every number; the stage colours (lib/stages) only repeat
	   it (design §6, the stage scale). */
	.ws-new {
		background: var(--stage-new);
	}

	.ws-learning {
		background: var(--stage-learning);
	}

	.ws-young {
		background: var(--stage-young);
	}

	.ws-mature {
		background: var(--stage-mature);
	}

	.ws-mastered {
		background: var(--stage-mastered);
	}

	.legend {
		display: flex;
		flex-wrap: wrap;
		gap: 0.3rem 1rem;
		margin: 0.6rem 0 0;
		padding: 0;
		list-style: none;
		font-size: 0.85rem;
	}

	.legend li {
		display: inline-flex;
		align-items: center;
		gap: 0.35rem;
	}

	.swatch {
		display: inline-block;
		width: 0.7rem;
		height: 0.7rem;
		border-radius: 0.15rem;
	}

	.table-wrap {
		margin-top: 0.9rem;
		overflow-x: auto;
	}

	/* A soft edge on the right while columns are hidden there. */
	.table-wrap.more-right {
		mask-image: linear-gradient(
			to right,
			currentColor calc(100% - 1.5rem),
			transparent
		); /* only the alpha counts */
	}

	.scroll-hint {
		margin: 0.3rem 0 0;
		font-size: 0.78rem;
		text-align: right;
		color: var(--readable-muted);
	}

	table {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.85rem;
	}

	th,
	td {
		padding: 0.3rem 0.35rem;
		border-bottom: 1px solid color-mix(in srgb, currentColor 12%, transparent);
		text-align: left;
	}

	thead th {
		font-size: 0.78rem;
		font-weight: 600;
		color: var(--readable-muted);
	}

	tbody th {
		/* Room for a deck name on phones; a long one wraps at word breaks. */
		min-width: 6.5rem;
		font-weight: 500;
		overflow-wrap: break-word;
	}

	.num {
		text-align: right;
		font-variant-numeric: tabular-nums;
	}

	.note {
		margin: 0.75rem 0 0;
		font-size: 0.8rem;
		color: var(--readable-muted);
	}

	.sr {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
		white-space: nowrap;
	}
</style>
