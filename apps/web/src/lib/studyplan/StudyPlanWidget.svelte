<script lang="ts">
	// The study plan widget (#226): the workspace's exam target, its status and the words a day it needs, with a link
	// to /plan. On Home (`compact`) it shows nothing until a target is set (the widget is in the default layout, and a
	// card asking for an exam on every visit would be noise); on Stats it says there is none and links to set one. The
	// load and the rules are load.ts, pace.ts and planText.ts.
	import { t } from '#lib/i18n/index.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { useSession } from '#lib/context/context.ts';
	import { Button, Tag } from '#lib/ui/index.ts';
	import { onStudyChange, touches } from '#lib/studycore/data.ts';
	import { onCourseChange } from '#lib/features/courses/courseData.ts';
	import { onContextStale } from '#lib/studycore/currentContext.ts';
	import WidgetCard from '#lib/widgets/WidgetCard.svelte';
	import { WidgetLoad } from '#lib/widgets/widgetLoad.svelte.ts';
	import type { WidgetStatus } from '#lib/widgets/types.ts';
	import { loadStudyPlan, type PlanView } from './load';
	import {
		PLAN_HREF,
		itemsAreCharacters,
		projectedText,
		statusText,
		statusTone,
		targetTitle,
		weekText,
		wordsPerDayText
	} from './planText';

	let { compact = false }: { compact?: boolean } = $props();

	const session = useSession();
	const shown = new WidgetLoad<PlanView>(session, 'study-plan', session.workspaces.current?.id ?? null);
	const workspace = $derived(session.workspaces.current);
	const features = $derived(session.features.status === 'ready' ? session.features.list : []);
	const view = $derived(shown.value);
	const status = $derived<WidgetStatus>(
		workspace === null ? 'no-workspace' : shown.loading ? 'loading' : shown.error ? 'error' : 'ready'
	);
	// Home shows the card only for a target (or a load to retry once a target was shown).
	const hidden = $derived(compact && (workspace === null || view === null || view.kind === 'none'));

	async function load(ws: { id: number; language: string } | null): Promise<void> {
		if (ws === null) {
			shown.clear();
			return;
		}
		await shown.run(
			ws.id,
			() => loadStudyPlan(session, ws, features),
			(err) => errorText(err, t('widgets.plan.loadFailed'))
		);
	}

	$effect(() => {
		const ws = workspace;
		void features;
		void load(ws === null ? null : { id: ws.id, language: ws.language });
	});
	$effect(() => onContextStale(session.zone, () => void load(workspace)));
	$effect(() => {
		const ws = workspace;
		if (ws === null) return;
		const again = (touched: number): void => {
			if (touches(touched, ws.id)) void load({ id: ws.id, language: ws.language });
		};
		const offLog = session.events.onChange(again);
		const offWrite = onStudyChange(session.study, again);
		// A refresh behind brought a new course fill (or the course is gone).
		const offCourse = onCourseChange(session, () => again(ws.id));
		return () => {
			offLog();
			offWrite();
			offCourse();
		};
	});
</script>

{#if !hidden}
	<WidgetCard
		title={t('widgets.plan.title')}
		headingId="study-plan-heading"
		{status}
		noWorkspaceText={t('widgets.plan.noWorkspace')}
		loadingText={t('widgets.plan.loading')}
		error={shown.error}
		stale={shown.stale}
		onretry={() => void load(workspace)}
	>
		{#if view !== null}
			<div class="body" data-testid="study-plan-widget">
				{#if view.kind === 'none'}
					<p class="hint">{t('widgets.plan.none')}</p>
					<Button href={PLAN_HREF}>{t('widgets.plan.set')}</Button>
				{:else if view.kind === 'newer'}
					<p class="hint">{t('study.plan.newer')}</p>
				{:else if view.kind === 'unavailable'}
					<p class="hint">{t('widgets.plan.unavailable')}</p>
					<Button href={PLAN_HREF}>{t('widgets.plan.change')}</Button>
				{:else}
					{@const pace = view.pace}
					{@const characters = itemsAreCharacters(view.target)}
					{@const projected = projectedText(pace)}
					{@const week = weekText(pace.week, characters)}
					<p class="target">{targetTitle(view.target.levelName, view.target.row.date)}</p>
					<p><Tag tone={statusTone(pace.status)}>{statusText(pace.status)}</Tag></p>
					{#if pace.words.perDay !== null && pace.status !== 'reached'}<p class="lead">
							{wordsPerDayText(pace.words.perDay, characters)}
						</p>{/if}
					{#if week !== null && pace.status !== 'reached'}<p>{week}</p>{/if}
					{#if projected !== null && !compact}<p class="hint">{projected}</p>{/if}
					<Button variant="plain" href={PLAN_HREF}>{t('widgets.plan.open')}</Button>
				{/if}
			</div>
		{/if}
	</WidgetCard>
{/if}

<style>
	.body {
		display: grid;
		gap: 0.5rem;
		justify-items: start;
	}

	.body p {
		margin: 0;
	}

	.target {
		font-weight: var(--weight-strong);
		overflow-wrap: anywhere;
	}

	.lead {
		font-size: 1.05rem;
	}

	.hint {
		font-size: 0.9rem;
		color: var(--readable-muted);
	}
</style>
