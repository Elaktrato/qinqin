<script lang="ts">
	// Progress → Your week (#105; #363 WeekReview board): one week of the current workspace, previous weeks browsable
	// by link (?week=<Monday>): the days studied and the time, how the time compares, the days as bars, every row
	// compared with the week before, and the milestones reached in it (to Milestones). All logic lives in lib/weekly
	// (week.ts for the URL, loadWeek.ts for the load, weekText.ts and weekView.ts for the words).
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
	import {
		hasPreviousWeek,
		nextWeek,
		normalizeWeekParam,
		previousWeek,
		weekHref,
		weekRedirect
	} from '#lib/weekly/week.ts';
	import {
		dayName,
		dayShort,
		offlineText,
		summaryLines,
		weekHeading,
		weekRangeShort,
		type CharactersState
	} from '#lib/weekly/weekText.ts';
	import { timeChange, totalTime } from '#lib/weekly/weekView.ts';
	import { formatDuration } from '#lib/stats/readingTime.ts';
	import { formatNumber, formatWeekday } from '#lib/i18n/format.ts';
	import MilestoneCard from '#lib/milestones/MilestoneCard.svelte';
	import { loadMilestones, markSeen, type MilestonesView } from '#lib/milestones/loadMilestones.ts';
	import { milestonesInWeek } from '#lib/milestones/plan.ts';
	import { MILESTONE_TEXT } from '#lib/milestones/milestoneText.ts';
	import Button from '#lib/ui/Button.svelte';
	import DayBars from '#lib/ui/DayBars.svelte';
	import Row from '#lib/ui/Row.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import Skeleton from '#lib/ui/Skeleton.svelte';
	import StateNote from '#lib/ui/StateNote.svelte';
	import type { Timelines } from '#lib/weekly/replay.ts';
	import type { CharRow } from '#lib/api/types.ts';
	import type { StudyCard } from '#lib/studycore/types.ts';
	import { useSession } from '#lib/context/context.ts';
	import PlanWeekLine from '#lib/studyplan/PlanWeekLine.svelte';
	import WeekCoach from '#lib/weekly/WeekCoach.svelte';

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
			const loaded = await loadMilestones(session, id, {
				scope: 'week',
				language: lang,
				states: session.features,
				...(week === undefined ? {} : { week })
			});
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
		// reset: false: the arrow is still there after the week changed, so focus
		// stays on it instead of falling to the page.
		void goto(weekHref(target, today), { reset: false }).catch(() => {});
	}

	// The milestone history moved to its own page (#363): an old link to it goes there.
	$effect(() => {
		if (page.url.hash === '#milestones') void goto('/stats/milestones', { replace: true }).catch(() => {});
	});
	$effect(() => {
		const href = weekRedirect(param, today);
		if (href !== null) void goto(href, { replace: true, reset: false }).catch(() => {});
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

	const lines = $derived(view === null ? [] : summaryLines(view.summary, view.sources, characters, false));
	const time = $derived(view === null ? null : totalTime(view.summary).value);
	const change = $derived(view === null ? null : timeChange(view.summary));
	const offline = $derived(
		view === null ? null : offlineText(view.activityError !== null, characters === 'unavailable')
	);
	const reached = $derived(
		view === null || milestones === null
			? null
			: milestonesInWeek(milestones.history, view.summary.monday).flatMap((item) => {
					const title = milestones!.titles.get(item.id);
					return title === undefined ? [] : [{ ...item, title }];
				})
	);
	const shownRange = $derived(view === null ? '' : weekRangeShort(view.summary.monday));
</script>

<section class="week" aria-labelledby="week-heading">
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

	<!-- Always rendered: the status region must exist before the card's text arrives. -->
	<MilestoneCard view={view === null ? null : milestones} ondismiss={dismissMilestones} headingLevel={3} />

	{#if workspaceId === null}
		<StateNote kind="no-workspace" layout="inline" level={3} text={t('weekly.page.noWorkspace')} />
	{:else if loading && view === null}
		<Skeleton shape="rows" count={4} label={t('weekly.page.loading')} />
	{:else if error}
		<StateNote
			kind="error"
			layout="inline"
			level={3}
			text={error}
			action={{ label: t('common.action.retry'), onclick: () => void load(workspaceId, language, monday, true) }}
		/>
	{:else if view !== null}
		{@const s = view.summary}
		<div class="week-body" class:stale={busy} aria-busy={busy}>
			<p class="headline">
				{time === null
					? t('weekly.page.headlineDays', {
							count: s.daysActive.of,
							active: formatNumber(s.daysActive.active)
						})
					: t('weekly.page.headline', {
							count: s.daysActive.of,
							active: formatNumber(s.daysActive.active),
							time: formatDuration(time)
						})}
			</p>
			{#if change !== null}<p class="change" class:up={change.direction === 'up'}>{change.text}</p>{/if}
			{#if s.allVacation}<p class="quiet">{t('weekly.badge.allVacation')}</p>{/if}
			{#if offline !== null}
				<p class="quiet" role="status">
					{offline}
					<Button variant="plain" onclick={() => void load(workspaceId, language, monday, true)}>
						{t('weekly.retry')}
					</Button>
				</p>
			{/if}

			{#if s.days.length > 0}
				<DayBars
					label={t('weekly.page.byDay')}
					days={s.days.map((d) => ({
						key: d.date,
						label: dayShort(d.date),
						tip: dayName(d),
						value: d.points ?? 0,
						today: d.date === s.today,
						future: d.state === 'upcoming'
					}))}
				/>
			{/if}

			<section aria-labelledby="week-compared">
				<SectionHeading
					id="week-compared"
					level={3}
					text={s.inProgress ? t('weekly.page.compared') : t('weekly.page.comparedBefore')}
				/>
				{#each lines as line (line.id)}
					<Row
						label={line.term}
						value={line.comparison === null
							? line.value
							: t('weekly.page.value', { value: line.value, comparison: line.comparison })}
						tone={line.trend === 'up' ? 'good' : 'muted'}
					/>
				{/each}
				<!-- The study plan's week (#226): the current week only; nothing without a target. -->
				{#if next === null}<PlanWeekLine monday={s.monday} />{/if}
			</section>

			{#if reached !== null}
				<section aria-labelledby="week-reached">
					<SectionHeading
						id="week-reached"
						level={3}
						text={s.inProgress
							? t('weekly.page.reached')
							: t('weekly.page.reachedPast', { range: shownRange })}
					/>
					{#each reached as item (item.id)}
						<Row
							label={item.title}
							sub={formatWeekday(item.day, 'long')}
							value={item.isNew ? MILESTONE_TEXT.isNew : undefined}
							tone="accent"
							href="/stats/milestones"
						/>
					{:else}
						<p class="quiet">{MILESTONE_TEXT.none}</p>
					{/each}
				</section>
			{/if}
			<!-- The coach (#7 of the ideas): next week's plan, on the current week only. -->
			{#if next === null && s.monday === monday}<WeekCoach monday={s.monday} active={s.daysActive.active} />{/if}
		</div>
	{/if}
</section>

<style>
	.week {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
		max-width: 48rem;
	}
	.weeks {
		display: flex;
		align-items: center;
		gap: var(--space-1);
	}
	h2 {
		flex: 1;
		min-width: 0;
		margin: 0;
		text-align: center;
		font-size: var(--font-size-s);
		font-weight: var(--weight-medium);
		color: var(--readable-muted);
	}
	.week-body {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
	}
	.headline {
		margin: 0;
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
	}
	.change,
	.quiet {
		margin: 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.change {
		margin-top: calc(-1 * var(--space-2));
		font-weight: var(--weight-bold);
	}
	.change.up {
		color: var(--readable-grade-good);
	}
	.quiet {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}
	section > :global(h3) {
		margin-top: var(--space-4);
	}
	/* The previous week's numbers while the next one loads. */
	.stale {
		color: var(--readable-muted);
	}
</style>
