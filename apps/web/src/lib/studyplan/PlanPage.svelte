<script lang="ts">
	// The study plan (#226, /plan): the workspace's exam target (a level of a level list and a date), the pace it
	// needs, whether the learner is on track, and the two offers (the daily goal, the new-card limit), each asked first.
	// The rules are progress.ts and pace.ts (docs/contracts/studyplan/); the words are planText.ts; the load is
	// load.ts. This component lays them out and writes the target, the goal and the limit when the learner says so.
	import { t } from '$lib/i18n';
	import { formatDay, formatNumber } from '$lib/i18n/format';
	import { errorText } from '$lib/api/apiErrors';
	import { getSchemes } from '$lib/api/schemes';
	import type { Scheme } from '$lib/api/types';
	import { setFrameTitle } from '$lib/frame/pageFrame.svelte';
	import { useSession } from '$lib/context/context';
	import { Button, Chip, Dialog, Field, Section, Select } from '$lib/ui';
	import { saveWorkspaceLimits } from '$lib/features/flashcards/commands/settings';
	import { planGoalEdit } from '$lib/goals/goals';
	import { deleteStudyPlan, saveGoals, saveStudyPlan } from '$lib/studycore/commands/keyed';
	import { getStudyData, onStudyChange, touches } from '$lib/studycore/data';
	import { onContextStale } from '$lib/studycore/currentContext';
	import { initialChoice, levelOptions, listOptions, type FormChoice } from './form';
	import { loadStudyPlan, type PlanView } from './load';
	import { goalOffer, limitOffer } from './offers';
	import {
		daysLeftText,
		grammarPerWeekText,
		itemsAreCharacters,
		leftText,
		projectedText,
		recentText,
		reviewsPerDayText,
		statusText,
		statusTone,
		targetTitle,
		unitsPerWeekText,
		weekText,
		wordsPerDayText
	} from './planText';
	import { planTargetEdit } from './row';

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const features = $derived(session.features.status === 'ready' ? session.features.list : []);

	let view = $state.raw<PlanView | null>(null);
	let schemes = $state.raw<Scheme[] | null>(null);
	let error = $state('');
	let status = $state('');
	let formError = $state('');
	let busy = $state(false);
	let choice = $state<FormChoice>({ scheme: '', level: '', date: '' });
	let confirm = $state<'remove' | 'goal' | 'limit' | null>(null);
	let seq = 0;
	let loadedFor = -1;

	setFrameTitle(() => t('study.plan.title'));

	const today = $derived(session.zone.day().today());
	const row = $derived(view?.kind === 'ready' ? view.target.row : view?.kind === 'unavailable' ? view.row : null);
	const lists = $derived(schemes === null || workspace === null ? [] : listOptions(schemes, workspace.language));
	const levels = $derived(schemes === null ? [] : levelOptions(schemes, choice.scheme));
	const ready = $derived(view?.kind === 'ready' ? view : null);
	const characters = $derived(ready !== null && itemsAreCharacters(ready.target));
	const goal = $derived(ready === null ? null : goalOffer(ready.pace, ready.goal, ready.flashcards));
	const limit = $derived(ready === null ? null : limitOffer(ready.pace, ready.limitNew));

	function load(): void {
		const ws = workspace;
		if (ws === null) return;
		const mine = ++seq;
		if (ws.id !== loadedFor) {
			view = null;
			schemes = null;
		}
		loadedFor = ws.id;
		error = '';
		Promise.all([loadStudyPlan(session, ws, features), getSchemes()]).then(
			([loaded, installed]) => {
				if (mine !== seq) return;
				const first = view === null;
				view = loaded;
				schemes = installed;
				const stored = loaded.kind === 'ready' ? loaded.target.row : loaded.kind === 'unavailable' ? loaded.row : null;
				if (first) choice = initialChoice(installed, ws.language, stored);
			},
			(err) => {
				if (mine === seq) error = errorText(err, t('study.plan.loadFailed'));
			}
		);
	}

	$effect(() => {
		void workspace;
		void features;
		load();
	});
	$effect(() => onContextStale(session.zone, () => load()));
	$effect(() => {
		const id = workspace?.id ?? null;
		const again = (touched: number): void => {
			if (touches(touched, id)) load();
		};
		const offLog = session.events.onChange(again);
		const offWrite = onStudyChange(session.study, again);
		return () => {
			offLog();
			offWrite();
		};
	});

	function onList(): void {
		choice.level = levelOptions(schemes ?? [], choice.scheme)[0]?.value ?? '';
	}

	async function saveTarget(): Promise<void> {
		const ws = workspace;
		if (ws === null || busy) return;
		formError = '';
		status = '';
		const level = Number.parseInt(choice.level, 10);
		const raw = view?.kind === 'ready' || view?.kind === 'unavailable' ? row?.raw ?? null : null;
		const write = planTargetEdit(raw, { scheme: choice.scheme, level: Number.isNaN(level) ? -1 : level, date: choice.date }, today);
		if (write === null) {
			status = t('study.plan.form.saved');
			return;
		}
		if ('error' in write) {
			formError = write.error === 'date-before-today' ? t('study.plan.form.dateBeforeToday') : t('study.plan.form.invalid');
			return;
		}
		if (!('put' in write)) return;
		busy = true;
		try {
			await saveStudyPlan(session.study, ws.id, write.put);
			status = t('study.plan.form.saved');
		} catch (err) {
			formError = errorText(err, t('study.plan.form.failed'));
		} finally {
			busy = false;
		}
	}

	async function removeTarget(): Promise<void> {
		const ws = workspace;
		if (ws === null || busy) return;
		busy = true;
		status = '';
		try {
			await deleteStudyPlan(session.study, ws.id);
			confirm = null;
			status = t('study.plan.remove.done');
		} catch (err) {
			confirm = null;
			formError = errorText(err, t('study.plan.form.failed'));
		} finally {
			busy = false;
		}
	}

	async function useGoal(n: number): Promise<void> {
		const ws = workspace;
		if (ws === null || busy) return;
		busy = true;
		status = '';
		try {
			const data = await getStudyData(session.study, ws.id);
			const next = planGoalEdit(data.goals ?? null, { metric: 'flashcards:new', target: n }, today);
			if (next !== null) await saveGoals(session.study, ws.id, next);
			status = t('study.plan.adjust.goalDone', { count: n, n: formatNumber(n) });
		} catch (err) {
			status = errorText(err, t('study.plan.adjust.failed'));
		} finally {
			busy = false;
			confirm = null;
		}
	}

	async function raiseLimit(n: number): Promise<void> {
		const ws = workspace;
		if (ws === null || busy) return;
		busy = true;
		status = '';
		try {
			const data = await getStudyData(session.study, ws.id);
			await saveWorkspaceLimits(session.study, ws.id, { ...(data.limits?.workspace ?? {}), new: n });
			status = t('study.plan.adjust.limitDone', { n: formatNumber(n) });
		} catch (err) {
			status = errorText(err, t('study.plan.adjust.failed'));
		} finally {
			busy = false;
			confirm = null;
		}
	}
</script>

<div class="plan">
	<h1>{t('study.plan.title')}</h1>
	<p class="intro">{t('study.plan.intro')}</p>

	{#if workspace === null}
		<p class="hint">{t('study.plan.noWorkspace')}</p>
	{:else if error !== ''}
		<p class="hint" role="alert">
			{error}
			<Button variant="plain" onclick={load}>{t('common.action.retry')}</Button>
		</p>
	{:else if view === null}
		<p class="hint" aria-live="polite">{t('study.plan.loading')}</p>
	{:else if view.kind === 'newer'}
		<p class="hint">{t('study.plan.newer')}</p>
	{:else}
		{#if ready !== null}
			{@const pace = ready.pace}
			{@const projected = projectedText(pace)}
			<section class="summary" aria-labelledby="plan-target" data-testid="plan-summary">
				<h2 id="plan-target">{targetTitle(ready.target.levelName, ready.target.row.date)}</h2>
				<p class="muted">{t('study.plan.target.list', { list: ready.target.scheme.name, date: formatDay(ready.target.row.setOn) })}</p>
				<p class="status" aria-label={t('study.plan.status.label', { status: statusText(pace.status) })}>
					<Chip tone={statusTone(pace.status)}>{statusText(pace.status)}</Chip>
				</p>
				{#if pace.status === 'unknown'}<p>{t('study.plan.unknownHint')}</p>{/if}
				{#if pace.status === 'reached'}<p>{t('study.plan.reachedHint')}</p>{/if}
				{#if pace.status === 'passed'}<p>{t('study.plan.passedHint')}</p>{/if}
				{#if projected !== null}<p>{projected}</p>{/if}
			</section>

			{#if pace.words.perDay !== null && pace.status !== 'reached'}
				<Section title={t('study.plan.amounts')}>
					<ul class="amounts">
						<li class="lead">{wordsPerDayText(pace.words.perDay, characters)}</li>
						{#if pace.grammar !== null && pace.grammar.perWeek !== null && pace.grammar.left > 0}<li>{grammarPerWeekText(pace.grammar.perWeek)}</li>{/if}
						{#if pace.units !== null && pace.units.perWeek !== null && pace.units.left > 0}<li>{unitsPerWeekText(pace.units.perWeek)}</li>{/if}
						<li>{reviewsPerDayText(pace.reviewsPerDay)}</li>
					</ul>
					{#if pace.heavy}<p class="warn" role="note">{t('study.plan.heavy')}</p>{/if}
					<p class="muted">{daysLeftText(pace.daysLeft)}</p>
				</Section>
			{/if}

			<Section title={t('study.plan.progress')}>
				<ul class="facts">
					<li>{leftText(ready.progress.words.remaining, ready.progress.words.total, characters)}</li>
					{#if ready.progress.grammar !== null}<li>{t('study.plan.left.grammar', { count: ready.progress.grammar.total, left: formatNumber(ready.progress.grammar.remaining), total: formatNumber(ready.progress.grammar.total) })}</li>{/if}
					{#if ready.progress.units !== null}<li>{t('study.plan.left.units', { count: ready.progress.units.total, left: formatNumber(ready.progress.units.remaining), total: formatNumber(ready.progress.units.total) })}</li>{/if}
					<li>{recentText(pace.recentPace, characters)}</li>
					{#if weekText(pace.week, characters) !== null}<li>{weekText(pace.week, characters)}</li>{/if}
				</ul>
				{#if ready.course === null}<p class="muted">{t('study.plan.wordsOnly')}</p>{/if}
			</Section>

			{#if goal !== null || limit !== null}
				<Section title={t('study.plan.adjust.title')}>
					<p class="muted">{t('study.plan.adjust.hint')}</p>
					<div class="offers">
						{#if goal !== null}<Button disabled={busy} onclick={() => (confirm = 'goal')}>{t('study.plan.adjust.goal', { count: goal.target, n: formatNumber(goal.target) })}</Button>{/if}
						{#if limit !== null}<Button disabled={busy} onclick={() => (confirm = 'limit')}>{t('study.plan.adjust.limit', { n: formatNumber(limit) })}</Button>{/if}
					</div>
				</Section>
			{/if}
		{:else if view.kind === 'unavailable'}
			<p class="hint" role="status">{t('study.plan.unavailable')}</p>
		{/if}

		<Section title={row === null ? t('study.plan.form.title') : t('study.plan.form.change')}>
			{#if schemes !== null && lists.length === 0}
				<p class="hint">{t('study.plan.noLists')}</p>
			{:else if schemes !== null}
				<form
					class="form"
					onsubmit={(e) => {
						e.preventDefault();
						void saveTarget();
					}}
				>
					<Select label={t('study.plan.form.list')} options={lists} bind:value={choice.scheme} onchange={onList} />
					<Select label={t('study.plan.form.level')} options={levels} bind:value={choice.level} />
					<Field label={t('study.plan.form.date')} type="date" min={today} hint={t('study.plan.form.dateHint')} bind:value={choice.date} error={formError} />
					<div class="buttons">
						<Button type="submit" variant="primary" busy={busy}>{t('study.plan.form.save')}</Button>
						{#if row !== null}<Button variant="plain" disabled={busy} onclick={() => (confirm = 'remove')}>{t('study.plan.remove.action')}</Button>{/if}
					</div>
				</form>
			{/if}
		</Section>
		<p class="status-line" role="status">{status}</p>
	{/if}
</div>

{#if confirm === 'remove'}
	<Dialog open={true} title={t('study.plan.remove.title')} description={t('study.plan.remove.text')} dismissible={!busy} onclose={() => (confirm = null)}>
		{#snippet actions()}
			<Button variant="plain" disabled={busy} onclick={() => (confirm = null)}>{t('common.action.cancel')}</Button>
			<Button variant="primary" busy={busy} onclick={() => void removeTarget()}>{t('study.plan.remove.confirm')}</Button>
		{/snippet}
	</Dialog>
{:else if confirm === 'goal' && goal !== null && ready !== null}
	<Dialog
		open={true}
		title={t('study.plan.adjust.goalTitle')}
		description={ready.goal === null ? t('study.plan.adjust.goalNone', { count: goal.target, n: formatNumber(goal.target) }) : t('study.plan.adjust.goalFrom', { count: goal.target, n: formatNumber(goal.target) })}
		dismissible={!busy}
		onclose={() => (confirm = null)}
	>
		{#snippet actions()}
			<Button variant="plain" disabled={busy} onclick={() => (confirm = null)}>{t('common.action.cancel')}</Button>
			<Button variant="primary" busy={busy} onclick={() => void useGoal(goal.target)}>{t('study.plan.adjust.goalConfirm')}</Button>
		{/snippet}
	</Dialog>
{:else if confirm === 'limit' && limit !== null && ready !== null}
	<Dialog
		open={true}
		title={t('study.plan.adjust.limitTitle')}
		description={t('study.plan.adjust.limitText', { old: formatNumber(ready.limitNew ?? 0), n: formatNumber(limit) })}
		dismissible={!busy}
		onclose={() => (confirm = null)}
	>
		{#snippet actions()}
			<Button variant="plain" disabled={busy} onclick={() => (confirm = null)}>{t('common.action.cancel')}</Button>
			<Button variant="primary" busy={busy} onclick={() => void raiseLimit(limit)}>{t('study.plan.adjust.limitConfirm')}</Button>
		{/snippet}
	</Dialog>
{/if}

<style>
	h1 {
		margin: 0;
		font-size: var(--font-size-xl);
	}

	.plan {
		max-width: 40rem;
		display: grid;
		gap: var(--space-5);
	}

	.intro,
	.hint,
	.muted {
		margin: 0;
		color: var(--readable-muted);
	}

	.summary {
		display: grid;
		gap: var(--space-2);
	}

	.summary h2 {
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-strong);
		overflow-wrap: anywhere;
	}

	.summary p {
		margin: 0;
	}

	.amounts,
	.facts {
		margin: 0 0 var(--space-3);
		padding-left: 1.2rem;
		display: grid;
		gap: var(--space-1);
	}

	.lead {
		font-weight: var(--weight-strong);
	}

	.warn {
		margin: 0 0 var(--space-3);
		font-weight: var(--weight-strong);
	}

	.offers,
	.buttons {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-3);
		margin-top: var(--space-3);
	}

	.form {
		display: grid;
		gap: var(--space-4);
	}

	.status-line {
		margin: 0;
		min-height: 1.2em;
	}
</style>
