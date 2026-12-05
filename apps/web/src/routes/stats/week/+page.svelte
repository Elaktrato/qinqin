<script lang="ts">
	// Stats → Week: one week's summary of the current workspace, previous
	// weeks browsable by link (?week=<Monday>). All logic lives in
	// lib/weekly (week.ts for the URL, loadWeek.ts for the load).
	import { untrack } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { usesHan } from '#lib/languages/index.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { onContextStale } from '#lib/studycore/currentContext.ts';
	import IconButton from '#lib/ui/IconButton.svelte';
	import { ALL_WORKSPACES, onStudyChange } from '#lib/studycore/data.ts';
	import { loadWeek, loadWeekCharacters, type WeekView } from '#lib/weekly/loadWeek.ts';
	import WeekSummary from '#lib/weekly/WeekSummary.svelte';
	import {
		hasPreviousWeek,
		nextWeek,
		normalizeWeekParam,
		previousWeek,
		weekHref,
		weekRedirect
	} from '#lib/weekly/week.ts';
	import { weekHeading, type CharactersState } from '#lib/weekly/weekText.ts';
	import MilestoneCard from '#lib/milestones/MilestoneCard.svelte';
	import MilestoneHistory from '#lib/milestones/MilestoneHistory.svelte';
	import { loadMilestones, markSeen, type MilestonesView } from '#lib/milestones/loadMilestones.ts';
	import { MILESTONE_TEXT } from '#lib/milestones/milestoneText.ts';
	import type { Timelines } from '#lib/weekly/replay.ts';
	import type { CharRow } from '#lib/api/types.ts';
	import type { StudyCard } from '#lib/studycore/types.ts';
	import { useSession } from '#lib/context/context.ts';
	import PlanWeekLine from '#lib/studyplan/PlanWeekLine.svelte';


	const session = useSession();

	let now = $state(Date.now());
	let view = $state.raw<WeekView | null>(null);
	let characters = $state.raw<CharactersState>(null);
	let milestones = $state.raw<MilestonesView | null>(null);
	let loading = $state(true);
	let error = $state('');
	// Guards against a slow earlier request overwriting a newer view.
	let requestSeq = 0;

	const workspace = $derived(session.workspaces.current);
	const workspaceId = $derived(workspace?.id ?? null);
	const language = $derived(workspace?.language ?? '');
	const today = $derived(session.zone.day().today(now));
	const param = $derived(page.url.searchParams.get('week'));
	const monday = $derived(normalizeWeekParam(param, today));
	const next = $derived(nextWeek(monday, today));
	// The heading names the week whose numbers are on screen: while the next
	// week loads, the old one stays (dimmed, busy) and the heading follows
	// once the new numbers are there, so the announcement matches them.
	const shownMonday = $derived(view?.summary.monday ?? monday);
	const busy = $derived(loading && view !== null);

	async function load(id: number | null, lang: string, week: string, force = false): Promise<void> {
		const seq = ++requestSeq;
		error = '';
		characters = null;
		// Another workspace's milestones never stay on screen while this one loads.
		// untrack: the load must not depend on the milestones it replaces.
		if (untrack(() => milestones !== null && milestones.workspaceId !== id)) milestones = null;
		if (id === null) {
			view = null;
			milestones = null;
			loading = false;
			return;
		}
		loading = true;
		let timelines: Timelines | undefined;
		try {
			const loaded = await loadWeek(session, id, week, { detail: true, force });
			if (seq !== requestSeq) return;
			view = loaded;
			timelines = loaded.timelines;
		} catch (err) {
			if (seq !== requestSeq) return;
			view = null;
			error = errorText(err, t('weekly.page.loadFailed'));
			return;
		} finally {
			if (seq === requestSeq) loading = false;
		}
		let universe: { chars: readonly CharRow[]; cards: StudyCard[] } | null = null;
		if (usesHan(lang)) {
			// Characters need the language's ~13k-row universe: shown after the rest.
			characters = 'pending';
			try {
				const counted = await loadWeekCharacters(session, id, lang, week, { force });
				if (seq !== requestSeq) return;
				characters = counted;
				universe = counted?.universe ?? null;
			} catch {
				// Offline (the universe or legacy written forms could not be read):
				// the row stays, says so, and Retry loads again.
				if (seq === requestSeq) characters = 'unavailable';
			}
		}
		await loadWeekMilestones(seq, id, lang, timelines, universe);
	}

	// Every family: the replay ones sweep the timelines and universe loaded above.
	async function loadWeekMilestones(
		seq: number,
		id: number,
		lang: string,
		timelines: Timelines | undefined,
		universe: { chars: readonly CharRow[]; cards: StudyCard[] } | null
	): Promise<void> {
		if (seq !== requestSeq) return;
		const week =
			timelines === undefined
				? undefined
				: universe === null
					? { timelines, chars: null }
					: { timelines, chars: universe.chars, cards: universe.cards };
		try {
			const loaded = await loadMilestones(session, id, { scope: 'week', language: lang, states: session.features, ...(week === undefined ? {} : { week }) });
			if (seq === requestSeq) milestones = loaded;
		} catch {
			// The milestones are extra: the week stays without them.
			if (seq === requestSeq) milestones = null;
		}
	}

	function dismissMilestones(): void {
		const shown = milestones;
		if (shown === null || shown.workspaceId !== workspaceId) return;
		milestones = { ...shown, plan: { kind: 'none' } };
		void markSeen(session, shown);
	}

	function go(target: string): void {
		// keepFocus: the arrow is still there after the week changed, so focus
		// stays on it instead of falling to the page.
		void goto(weekHref(target, today), { keepFocus: true, noScroll: true }).catch(() => {});
	}

	$effect(() => {
		const href = weekRedirect(param, today);
		if (href !== null) void goto(href, { replaceState: true, keepFocus: true, noScroll: true }).catch(() => {});
	});
	$effect(() => {
		void load(workspaceId, language, monday);
	});
	// A posted review or a study-data write (a card, a deck, a vacation)
	// changes the numbers: load again (the history cache is already dropped).
	$effect(() => {
		const id = workspaceId;
		const lang = language;
		const week = monday;
		const again = (touched: number): void => {
			if (id !== null && (touched === id || touched === ALL_WORKSPACES)) void load(id, lang, week);
		};
		const offLog = session.events.onChange(again);
		const offWrite = onStudyChange(session.study, again);
		return () => {
			offLog();
			offWrite();
		};
	});
	$effect(() =>
		onContextStale(session.zone, () => {
			now = Date.now();
			void load(workspaceId, language, normalizeWeekParam(param, session.zone.day().today(now)));
		})
	);
</script>

<section class="week" aria-labelledby="week-heading">
	<div class="week-head">
		<nav class="weeks" aria-label={t('weekly.page.weeks')}>
			<IconButton
				label={t('weekly.page.previous')}
				icon="back"
				disabled={!hasPreviousWeek(monday, today)}
				onclick={() => go(previousWeek(monday))}
			/>
			<h2 id="week-heading" aria-live="polite">{weekHeading(shownMonday, today)}</h2>
			<IconButton
				label={t('weekly.page.next')}
				icon="forward"
				placement="below-end"
				disabled={next === null}
				onclick={() => next !== null && go(next)}
			/>
		</nav>
	</div>

	<!-- Always rendered: the status region must exist before the card's text arrives. -->
	<MilestoneCard view={view === null ? null : milestones} ondismiss={dismissMilestones} headingLevel={3} />

	{#if workspaceId === null}
		<p class="hint">{t('weekly.page.noWorkspace')}</p>
	{:else if loading && view === null}
		<p class="hint" aria-live="polite">{t('weekly.page.loading')}</p>
	{:else if error}
		<p class="hint" role="status">
			{error}
			<button type="button" class="retry" onclick={() => void load(workspaceId, language, monday, true)}
				>{t('common.action.retry')}</button
			>
		</p>
	{:else if view !== null}
		<div class="week-body" class:stale={busy} aria-busy={busy}>
			<WeekSummary
				{view}
				{characters}
				milestones={milestones === null ? undefined : { items: milestones.history, titles: milestones.titles }}
				onretry={() => void load(workspaceId, language, monday, true)}
			/>
			<!-- The study plan's week (#226): the current week only; nothing without a target. -->
			{#if next === null}<PlanWeekLine monday={view.summary.monday} />{/if}
		</div>
	{/if}
</section>

{#if milestones !== null}
	<section id="milestones" class="milestones" aria-labelledby="milestones-heading">
		<h2 id="milestones-heading">{MILESTONE_TEXT.section}</h2>
		<MilestoneHistory items={milestones.history} titles={milestones.titles} />
	</section>
{/if}

<style>
	.week {
		max-width: 64rem;
	}

	.milestones {
		max-width: 40rem;
		margin-top: 2rem;
	}

	.week-head {
		display: flex;
		align-items: center;
	}

	h2 {
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-strong);
	}

	.weeks {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}

	/* The previous week's numbers while the next one loads. */
	.stale {
		color: var(--readable-muted);
	}

	.hint {
		margin: 1rem 0 0;
		color: var(--readable-muted);
	}

	.retry {
		font: inherit;
		font-size: 0.8rem;
		margin-left: 0.35rem;
		padding: 0.15rem 0.55rem;
		border: 1px solid color-mix(in srgb, currentColor 60%, transparent);
		border-radius: 999px;
		background: transparent;
		color: inherit;
		cursor: pointer;
	}
</style>
