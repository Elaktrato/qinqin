<script lang="ts">
	// The study plan (#226, /plan; #363 StudyPlan board): the workspace's exam target (a level of a level list and a
	// date) under the place's back head: the target, the days left and the share started, whether the learner is on
	// track, WHAT IT TAKES (the pace and the two offers: the daily goal and the new-card limit, each asked first), THIS
	// WEEK as dots, and Change / Remove target at the bottom. The target form is a sheet. The rules are progress.ts and
	// pace.ts (docs/contracts/studyplan/); the words planText.ts; the load load.ts. This component lays them out and
	// writes the target, the goal and the limit when the learner says so.
	import { t } from '#lib/i18n/index.ts';
	import { formatDay, formatNumber, formatPercent, formatWeekday } from '#lib/i18n/format.ts';
	import { errorText, loadErrorText } from '#lib/api/apiErrors.ts';
	import { getSchemes } from '#lib/api/schemes.ts';
	import type { Scheme } from '#lib/api/types.ts';
	import { useSession } from '#lib/context/context.ts';
	import { saveWorkspaceLimits } from '#lib/features/flashcards/commands/settings.ts';
	import { planGoalEdit } from '#lib/goals/goals.ts';
	import { deleteStudyPlan, saveGoals, saveStudyPlan } from '#lib/studycore/commands/keyed.ts';
	import { getStudyData, loadStudyHistory, onStudyChange, touches } from '#lib/studycore/data.ts';
	import { onContextStale } from '#lib/studycore/currentContext.ts';
	import { vacationRuns } from '#lib/studycore/vacation.ts';
	import ActionPair from '#lib/ui/ActionPair.svelte';
	import Button from '#lib/ui/Button.svelte';
	import ConfirmSheet from '#lib/ui/ConfirmSheet.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import MonthDots from '#lib/ui/MonthDots.svelte';
	import PageHead from '#lib/ui/PageHead.svelte';
	import ProgressLine from '#lib/ui/ProgressLine.svelte';
	import { resource } from '#lib/ui/resource.svelte.ts';
	import Row from '#lib/ui/Row.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import Select from '#lib/ui/Select.svelte';
	import Sheet from '#lib/ui/Sheet.svelte';
	import StateNote from '#lib/ui/StateNote.svelte';
	import type { Run } from '#lib/studycore/vacation.ts';
	import { initialChoice, levelOptions, listOptions, type FormChoice } from './form';
	import { loadStudyPlan, type PlanView } from './load';
	import { goalOffer, limitOffer } from './offers';
	import { shareStarted, weekCells } from './planView';
	import { itemsAreCharacters, projectedText, statusText, targetTitle, weekText } from './planText';
	import { planTargetEdit } from './row';

	interface Loaded {
		workspaceId: number;
		view: PlanView;
		schemes: Scheme[];
		vacation: Run[];
	}

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const features = $derived(session.features.status === 'ready' ? session.features.list : []);

	let choice = $state<FormChoice>({ scheme: '', level: '', date: '' });
	let choiceFor = -1;
	let formOpen = $state(false);
	let confirm = $state<'remove' | 'goal' | 'limit' | null>(null);
	let formError = $state('');
	let status = $state('');
	let busy = $state(false);

	const plan = resource<Loaded>(
		async () => {
			const ws = workspace!;
			const [view, schemes, history] = await Promise.all([
				loadStudyPlan(session, ws, features),
				getSchemes(session.caches.schemeList),
				loadStudyHistory(session.study, ws.id)
			]);
			const today = session.zone.day().today();
			if (choiceFor !== ws.id) {
				choiceFor = ws.id;
				const stored = view.kind === 'ready' ? view.target.row : view.kind === 'unavailable' ? view.row : null;
				choice = initialChoice(schemes, ws.language, stored);
			}
			return { workspaceId: ws.id, view, schemes, vacation: vacationRuns(history.vacations ?? [], ws.id, today) };
		},
		{
			key: () => [workspace?.id, workspace?.language, features],
			gate: () => (workspace === null ? 'no-workspace' : null),
			empty: () => false
		}
	);

	$effect(() => onContextStale(session.zone, () => void plan.reload()));
	$effect(() => {
		const id = workspace?.id ?? null;
		const again = (touched: number): void => {
			if (touches(touched, id)) void plan.reload();
		};
		const offLog = session.events.onChange(again);
		const offWrite = onStudyChange(session.study, again);
		return () => {
			offLog();
			offWrite();
		};
	});

	const today = $derived(session.zone.day().today());
	const loaded = $derived(plan.value ?? null);
	const ready = $derived(loaded?.view.kind === 'ready' ? loaded.view : null);
	const row = $derived(
		loaded === null
			? null
			: loaded.view.kind === 'ready'
				? loaded.view.target.row
				: loaded.view.kind === 'unavailable'
					? loaded.view.row
					: null
	);
	const lists = $derived(
		loaded === null || workspace === null ? [] : listOptions(loaded.schemes, workspace.language)
	);
	const levels = $derived(loaded === null ? [] : levelOptions(loaded.schemes, choice.scheme));
	const goal = $derived(ready === null ? null : goalOffer(ready.pace, ready.goal, ready.flashcards));
	const limit = $derived(ready === null ? null : limitOffer(ready.pace, ready.limitNew));

	function openForm(): void {
		formError = '';
		status = '';
		formOpen = true;
	}

	function onList(): void {
		choice.level = levelOptions(loaded?.schemes ?? [], choice.scheme)[0]?.value ?? '';
	}

	async function saveTarget(): Promise<void> {
		const ws = workspace;
		if (ws === null || busy) return;
		formError = '';
		status = '';
		const level = Number.parseInt(choice.level, 10);
		const write = planTargetEdit(
			row?.raw ?? null,
			{ scheme: choice.scheme, level: Number.isNaN(level) ? -1 : level, date: choice.date },
			today
		);
		if (write === null) {
			formOpen = false;
			status = t('study.plan.form.saved');
			return;
		}
		if ('error' in write) {
			formError =
				write.error === 'date-before-today'
					? t('study.plan.form.dateBeforeToday')
					: t('study.plan.form.invalid');
			return;
		}
		if (!('put' in write)) return;
		busy = true;
		try {
			await saveStudyPlan(session.study, ws.id, write.put);
			formOpen = false;
			status = t('study.plan.form.saved');
			await plan.reload();
		} catch (err) {
			formError = errorText(err, t('study.plan.form.failed'));
		} finally {
			busy = false;
		}
	}

	async function act(work: (id: number) => Promise<string>, failed: string): Promise<void> {
		const ws = workspace;
		if (ws === null || busy) return;
		busy = true;
		status = '';
		try {
			status = await work(ws.id);
			void plan.reload();
		} catch (err) {
			status = errorText(err, failed);
		} finally {
			busy = false;
			confirm = null;
		}
	}

	const removeTarget = (): Promise<void> =>
		act(async (id) => {
			await deleteStudyPlan(session.study, id);
			return t('study.plan.remove.done');
		}, t('study.plan.form.failed'));

	const useGoal = (n: number): Promise<void> =>
		act(async (id) => {
			const data = await getStudyData(session.study, id);
			const next = planGoalEdit(data.goals ?? null, { metric: 'flashcards:new', target: n }, today);
			if (next !== null) await saveGoals(session.study, id, next);
			return t('study.plan.adjust.goalDone', { count: n, n: formatNumber(n) });
		}, t('study.plan.adjust.failed'));

	const raiseLimit = (n: number): Promise<void> =>
		act(async (id) => {
			const data = await getStudyData(session.study, id);
			await saveWorkspaceLimits(session.study, id, { ...(data.limits?.workspace ?? {}), new: n });
			return t('study.plan.adjust.limitDone', { n: formatNumber(n) });
		}, t('study.plan.adjust.failed'));

	const offerTitle = $derived(
		confirm === 'goal' ? t('study.plan.adjust.goalTitle') : t('study.plan.adjust.limitTitle')
	);

	const narrow = (day: string): string => formatWeekday(day, 'narrow');
	function dayTip(day: string, studied: boolean, vacation: boolean): string {
		const name = formatDay(day, { weekday: 'long' });
		return t(vacation ? 'study.plan.day.break' : studied ? 'study.plan.day.studied' : 'study.plan.day.none', {
			day: name
		});
	}
</script>

<div class="page-body">
	<PageHead title={t('study.plan.headTitle')} back="/stats/goals" backLabel={t('stats.backToProgress')} />

	<LoadState resource={plan} count={5} errorText={loadErrorText} noWorkspace={{ text: t('study.plan.noWorkspace') }}>
		{#snippet children(data: Loaded)}
			{@const view = data.view}
			<div class="plan">
				{#if view.kind === 'newer'}
					<StateNote
						kind="empty"
						layout="inline"
						title={t('goals.page.newerTitle')}
						text={t('study.plan.newer')}
					/>
				{:else if view.kind === 'none'}
					{#if lists.length === 0}
						<StateNote
							kind="empty"
							layout="inline"
							title={t('study.plan.noneTitle')}
							text={t('study.plan.noLists')}
						/>
					{:else}
						<StateNote
							kind="empty"
							layout="inline"
							title={t('study.plan.noneTitle')}
							text={t('study.plan.intro')}
							action={{ label: t('study.plan.form.title'), onclick: openForm }}
						/>
					{/if}
				{:else if view.kind === 'unavailable'}
					<StateNote
						kind="empty"
						layout="inline"
						title={t('study.plan.unavailableTitle')}
						text={t('study.plan.unavailable')}
						action={{ label: t('study.plan.form.change'), onclick: openForm }}
					/>
				{:else}
					{@const pace = view.pace}
					{@const characters = itemsAreCharacters(view.target)}
					{@const share = shareStarted(view.progress.words)}
					{@const projected = projectedText(pace)}
					{@const week = weekCells({
						monday: pace.week.from,
						today,
						studied: { ...view.progress.reviews.byDay, ...view.progress.words.byDay },
						vacation: data.vacation
					})}
					{@const weekLine = weekText(pace.week, characters)}
					<section class="head" aria-labelledby="plan-target" data-testid="plan-summary">
						<p class="kicker">{t('goals.page.target')}</p>
						<h2 id="plan-target">{targetTitle(view.target.levelName, view.target.row.date)}</h2>
						<p class="sub">
							{pace.status === 'passed'
								? t('study.plan.target.list', {
										list: view.target.scheme.name,
										date: formatDay(view.target.row.setOn)
									})
								: t('study.plan.headSub', {
										days: t('goals.page.daysLeft', {
											count: pace.daysLeft,
											n: formatNumber(pace.daysLeft)
										}),
										percent: formatPercent(share)
									})}
						</p>
						<ProgressLine
							label={t('study.plan.shareLabel')}
							value={Math.round(share * 100)}
							max={100}
							text={formatPercent(share)}
						/>
						<p class="status {pace.status}">
							<span class="dot" aria-hidden="true"></span>{statusText(pace.status)}
						</p>
						{#if pace.status === 'unknown'}<p class="sub">{t('study.plan.unknownHint')}</p>{/if}
						{#if pace.status === 'reached'}<p class="sub">{t('study.plan.reachedHint')}</p>{/if}
						{#if pace.status === 'passed'}<p class="sub">{t('study.plan.passedHint')}</p>{/if}
						{#if projected !== null}<p class="sub">{projected}</p>{/if}
					</section>

					<section aria-labelledby="plan-takes">
						<SectionHeading id="plan-takes" text={t('study.plan.takes')} />
						{#if pace.words.perDay !== null && pace.status !== 'reached'}
							<Row
								label={t(characters ? 'study.plan.row.charactersPerDay' : 'study.plan.row.wordsPerDay')}
								value={pace.recentPace === null
									? formatNumber(pace.words.perDay)
									: t('study.plan.row.youDo', {
											n: formatNumber(pace.words.perDay),
											recent: formatNumber(pace.recentPace, { maximumFractionDigits: 1 })
										})}
							/>
							<Row
								label={t('study.plan.row.reviewsPerDay')}
								value={t('study.plan.row.about', { n: formatNumber(pace.reviewsPerDay) })}
							/>
							{#if pace.grammar !== null && pace.grammar.perWeek !== null && pace.grammar.left > 0}
								<Row
									label={t('study.plan.row.grammarPerWeek')}
									value={formatNumber(pace.grammar.perWeek)}
									sub={t('study.plan.row.left', { n: formatNumber(pace.grammar.left) })}
								/>
							{/if}
							{#if pace.units !== null && pace.units.perWeek !== null && pace.units.left > 0}
								<Row
									label={t('study.plan.row.unitsPerWeek')}
									value={formatNumber(pace.units.perWeek)}
									sub={t('study.plan.row.left', { n: formatNumber(pace.units.left) })}
								/>
							{/if}
						{/if}
						<Row
							label={t(characters ? 'study.plan.row.charactersToGo' : 'study.plan.row.wordsToGo')}
							value={t('goals.progress.amountOfTarget', {
								amount: formatNumber(view.progress.words.remaining),
								target: formatNumber(view.progress.words.total)
							})}
						/>
						{#if pace.heavy}<p class="note" role="note">{t('study.plan.heavy')}</p>{/if}
						{#if view.course === null}<p class="note">{t('study.plan.wordsOnly')}</p>{/if}
						{#if goal !== null}
							<Button variant="plain" disabled={busy} onclick={() => (confirm = 'goal')}>
								{t('study.plan.adjust.goal', { count: goal.target, n: formatNumber(goal.target) })}
							</Button>
						{/if}
						{#if limit !== null}
							<Button variant="plain" disabled={busy} onclick={() => (confirm = 'limit')}>
								{t('study.plan.adjust.limit', { n: formatNumber(limit) })}
							</Button>
						{/if}
					</section>

					{#if pace.week.planned !== null || pace.status === 'reached'}
						<section aria-labelledby="plan-week">
							<SectionHeading id="plan-week" text={t('study.plan.thisWeek')}>
								{#snippet actions()}{#if weekLine !== null}<span class="meta">
											{weekLine}
										</span>{/if}{/snippet}
							</SectionHeading>
							<MonthDots
								label={weekLine ?? t('study.plan.thisWeek')}
								weekdays={week.map((c) => narrow(c.day))}
								cells={week.map((c) => ({ ...c, tip: dayTip(c.day, c.share > 0, c.vacation) }))}
							/>
						</section>
					{/if}
				{/if}

				{#if row !== null}
					<div class="bottom">
						{#if view.kind === 'ready'}<Button variant="plain" disabled={busy} onclick={openForm}>
								{t('study.plan.form.change')}
							</Button>{:else}<span></span>{/if}
						<ActionPair
							quiet={{
								label: t('study.plan.remove.action'),
								disabled: busy,
								onclick: () => (confirm = 'remove')
							}}
						/>
					</div>
				{/if}
				<p class="status-line" role="status">{status}</p>
			</div>
		{/snippet}
	</LoadState>
</div>

<Sheet
	bind:open={formOpen}
	label={row === null ? t('study.plan.form.title') : t('study.plan.form.change')}
	title={row === null ? t('study.plan.form.title') : t('study.plan.form.change')}
>
	<form
		class="form"
		onsubmit={(e) => {
			e.preventDefault();
			void saveTarget();
		}}
	>
		<Select label={t('study.plan.form.list')} options={lists} bind:value={choice.scheme} onchange={onList} />
		<Select label={t('study.plan.form.level')} options={levels} bind:value={choice.level} />
		<Field
			label={t('study.plan.form.date')}
			type="date"
			min={today}
			hint={t('study.plan.form.dateHint')}
			bind:value={choice.date}
			error={formError}
		/>
		<Button type="submit" variant="primary" wide {busy}>{t('study.plan.form.save')}</Button>
	</form>
</Sheet>

<ConfirmSheet
	open={confirm === 'remove'}
	title={t('study.plan.remove.title')}
	text={t('study.plan.remove.text')}
	confirmLabel={t('study.plan.remove.confirm')}
	{busy}
	onconfirm={() => void removeTarget()}
	oncancel={() => (confirm = null)}
/>

{#if (confirm === 'goal' && goal !== null) || (confirm === 'limit' && limit !== null)}
	<Sheet open={true} label={offerTitle} title={offerTitle} onclose={() => (confirm = null)}>
		<div class="offer">
			{#if confirm === 'goal' && goal !== null}
				<p>
					{ready?.goal === null
						? t('study.plan.adjust.goalNone', { count: goal.target, n: formatNumber(goal.target) })
						: t('study.plan.adjust.goalFrom', { count: goal.target, n: formatNumber(goal.target) })}
				</p>
				<p class="note">{t('study.plan.adjust.hint')}</p>
				<Button variant="primary" wide {busy} onclick={() => void useGoal(goal.target)}>
					{t('study.plan.adjust.goalConfirm')}
				</Button>
			{:else if limit !== null}
				<p>
					{t('study.plan.adjust.limitText', {
						old: formatNumber(ready?.limitNew ?? 0),
						n: formatNumber(limit)
					})}
				</p>
				<p class="note">{t('study.plan.adjust.hint')}</p>
				<Button variant="primary" wide {busy} onclick={() => void raiseLimit(limit)}>
					{t('study.plan.adjust.limitConfirm')}
				</Button>
			{/if}
			<Button variant="plain" tone="muted" disabled={busy} onclick={() => (confirm = null)}>
				{t('common.action.cancel')}
			</Button>
		</div>
	</Sheet>
{/if}

<style>
	.plan {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-5);
		margin-top: var(--space-2);
	}
	.head {
		display: grid;
		gap: var(--space-2);
	}
	.head p {
		margin: 0;
	}
	.kicker {
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	h2 {
		margin: 0;
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
		overflow-wrap: anywhere;
	}
	.sub,
	.note,
	.meta {
		margin: 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.meta {
		font-size: var(--font-size-xs);
	}
	.note {
		margin-top: var(--space-2);
	}
	.status {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
	}
	.dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--readable-muted);
	}
	.ahead,
	.on-track,
	.reached {
		color: var(--readable-grade-good);
	}
	.ahead .dot,
	.on-track .dot,
	.reached .dot {
		background: var(--readable-grade-good);
	}
	.behind,
	.passed {
		color: var(--readable-bad);
	}
	.behind .dot,
	.passed .dot {
		background: var(--readable-bad);
	}
	section > :global(.button) {
		margin-top: var(--space-1);
	}
	section > :global(.month) {
		margin-top: var(--space-3);
	}
	.bottom {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: var(--space-3);
	}
	.status-line {
		margin: 0;
		min-height: 1.2em;
	}
	.form,
	.offer {
		display: grid;
		gap: var(--space-4);
	}
	.offer p {
		margin: 0;
	}
</style>
