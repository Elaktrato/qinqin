<script lang="ts">
	import { onMount } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { deleteVacation, saveVacation } from '#lib/studycore/commands/keyed.ts';
	import { saveWorkspaceLimits } from '#lib/features/flashcards/commands/settings.ts';
	import LimitField from './LimitField.svelte';
	import NoteSettings from './NoteSettings.svelte';
	import { workspaceFieldFrom, workspaceRowFrom, type FieldState } from './limitsForm';
	import { getStudyData } from '#lib/studycore/data.ts';
	import { newUlid } from '#lib/events/ulid.ts';
	import {
		parseVacation,
		planCancel,
		planCreate,
		planEndEarly,
		type Draft,
		type VacationPeriod,
		type VacationWrite
	} from '#lib/studycore/vacation.ts';
	import { onContextStale } from '#lib/studycore/currentContext.ts';
	import { workspaceDisplay } from '#lib/languages/index.ts';
	import { describePeriod, errorText, periodStatus, reviewedTodayIn, startNowNote } from './vacationForm';
	import { Button, Field, InlineChoice, Row, Section, SwitchRow } from '#lib/ui/index.ts';
	import { useSession } from '#lib/context/context.ts';

	const session = useSession();

	// Settings → Study (`part` study: the limits and notes; the Daily goals row is the page's) and Settings → Study → Time off (`part` timeoff,
	// #366, the SettingsTimeOff board: when, until when, which workspaces, and the periods planned). One loader.
	let { part = 'study' }: { part?: 'study' | 'timeoff' } = $props();

	// Vacation: freezes the schedule (nothing due, streak neutral). Periods are
	// user-global rows; the pure rules live in lib/studycore/vacation.ts.

	let day = $state.raw(session.zone.day());
	// A new learner day (or a zone change) moves "today": min dates and plan rules follow.
	$effect(() => onContextStale(session.zone, () => (day = session.zone.day())));
	const today = $derived(day.today());

	let periods = $state.raw<VacationPeriod[]>([]);
	let newState = $state<FieldState>(workspaceFieldFrom(null, 'new'));
	let reviewsState = $state<FieldState>(workspaceFieldFrom(null, 'reviews'));
	let limitsMessage = $state('');
	let limitsError = $state('');
	let loaded = $state(false);
	let busy = $state(false);
	let error = $state('');
	let note = $state('');

	let startMode = $state<'now' | 'date'>('now');
	let startDate = $state('');
	let endMode = $state<'week' | 'twoweeks' | 'open' | 'date'>('open');
	let endDate = $state('');
	let scopeMode = $state<'all' | 'chosen'>('all');
	let chosen = $state<number[]>([]);

	const list = $derived(session.workspaces.list);
	const workspaceId = $derived(session.workspaces.current?.id ?? null);
	const named = $derived(
		list.map((w) => {
			const display = workspaceDisplay(list, w);
			return { id: w.id, name: display.showName ? display.name : display.label };
		})
	);
	const visible = $derived(
		periods
			.filter((p) => periodStatus(p, today) !== 'past')
			.sort((a, b) => (a.start < b.start ? -1 : a.start > b.start ? 1 : 0))
	);

	/** The workspace whose limits the form holds: set together with them, and the one Save writes (#174). */
	let loadedWorkspace = $state<number | null>(null);

	async function load(force = false): Promise<void> {
		const ws = workspaceId;
		if (ws === null) {
			periods = [];
			loadedWorkspace = null;
			loaded = true;
			return;
		}
		try {
			const data = await getStudyData(session.study, ws, { force });
			// A late answer for a workspace no longer selected is dropped.
			if (ws !== workspaceId) return;
			loadedWorkspace = ws;
			newState = workspaceFieldFrom(data.limits?.workspace ?? null, 'new');
			reviewsState = workspaceFieldFrom(data.limits?.workspace ?? null, 'reviews');
			periods = (data.vacations ?? [])
				.map((p) => parseVacation(`vacation:${p.id}`, p))
				.filter((p): p is VacationPeriod => p !== null);
		} catch {
			if (ws !== workspaceId) return;
			error = t('settings.vacation.loadFailed');
		}
		loaded = true;
	}

	onMount(() => void load());
	$effect(() => {
		void workspaceId;
		void load();
	});

	async function apply(writes: VacationWrite[]): Promise<void> {
		for (const write of writes) {
			if ('put' in write) await saveVacation(session.study, write.put);
			else await deleteVacation(session.study, write.delete);
		}
		await load(true);
	}

	async function stamps(ids: number[]): Promise<Map<number, number[]>> {
		const out = new Map<number, number[]>();
		await Promise.all(
			ids.map(async (id) => {
				const events = await session.events.load(id);
				out.set(
					id,
					events.filter((e) => e.type === 'review').map((e) => Date.parse(e.ts))
				);
			})
		);
		return out;
	}

	/** The last day off of a preset: a week (or two) of days from the first one, that one included. */
	function presetEnd(from: string, days: number): string {
		const d = new Date(`${from}T00:00:00Z`);
		d.setUTCDate(d.getUTCDate() + days - 1);
		return d.toISOString().slice(0, 10);
	}

	async function create(): Promise<void> {
		error = '';
		note = '';
		busy = true;
		try {
			const draft: Draft = {
				start: startMode === 'now' ? 'now' : startDate,
				end:
					endMode === 'open'
						? null
						: endMode === 'date'
							? endDate
							: presetEnd(
									startMode === 'date' && startDate !== '' ? startDate : today,
									endMode === 'week' ? 7 : 14
								),
				scope: scopeMode === 'all' ? 'all' : { workspaces: [...chosen].sort((a, b) => a - b) }
			};
			const covered = scopeMode === 'all' ? list.map((w) => w.id) : chosen;
			const reviewed = reviewedTodayIn(await stamps(covered), day, Date.now());
			const plan = planCreate(periods, draft, {
				today,
				now: new Date(),
				reviewedToday: reviewed,
				newId: () => newUlid()
			});
			if ('error' in plan) {
				error = errorText(plan.error);
				return;
			}
			await apply(plan.writes);
			note = startNowNote(plan.startsTomorrow);
		} catch {
			error = errorText('');
		} finally {
			busy = false;
		}
	}

	async function run(action: () => VacationWrite | { error: string }): Promise<void> {
		error = '';
		note = '';
		busy = true;
		try {
			const result = action();
			if ('error' in result) {
				error = errorText(result.error);
				return;
			}
			await apply([result]);
		} catch {
			error = errorText('');
		} finally {
			busy = false;
		}
	}

	// The daily limits save themselves once a choice is made or a number committed (the designer review: an edited
	// limit was lost on leaving the screen, the only Save button among self-saving settings). A change while one is
	// saving is saved right after it.
	let saveAgain = false;
	async function saveLimits(event?: SubmitEvent): Promise<void> {
		event?.preventDefault();
		if (busy) {
			saveAgain = true;
			return;
		}
		limitsMessage = '';
		limitsError = '';
		// The workspace whose limits the form shows, captured now (#174).
		const ws = loadedWorkspace;
		if (ws === null) return;
		const plan = workspaceRowFrom(newState, reviewsState);
		if ('error' in plan) {
			limitsError = plan.error;
			return;
		}
		busy = true;
		try {
			await saveWorkspaceLimits(session.study, ws, plan.row);
			limitsMessage = t('common.state.saved');
			await load(true);
		} catch {
			limitsError = t('settings.deckLimits.saveFailed');
		} finally {
			busy = false;
			if (saveAgain) {
				saveAgain = false;
				void saveLimits();
			}
		}
	}

	function toggle(id: number): void {
		chosen = chosen.includes(id) ? chosen.filter((c) => c !== id) : [...chosen, id];
	}
</script>

{#if part === 'study'}
	<Section title={t('settings.limits.title')}>
		<p class="hint">{t('settings.limits.hint')}</p>
		<form novalidate onsubmit={saveLimits} aria-label={t('settings.limits.formLabel')}>
			<LimitField
				legend={t('settings.deckLimits.newPerDay')}
				name="ws-new"
				bind:state={newState}
				onchange={() => void saveLimits()}
			/>
			<LimitField
				legend={t('settings.deckLimits.reviewsPerDay')}
				name="ws-reviews"
				bind:state={reviewsState}
				onchange={() => void saveLimits()}
			/>
			<p class="saved" role="status">{limitsMessage}</p>
		</form>
		{#if limitsError}
			<p class="error" role="alert">{limitsError}</p>
		{/if}
	</Section>
	<NoteSettings />
{:else}
	<p class="hint">{t('settings.vacation.hint')}</p>

	<form
		class="timeoff"
		onsubmit={(e) => {
			e.preventDefault();
			void create();
		}}
	>
		<Section title={t('settings.vacation.dates')}>
			<InlineChoice
				label={t('settings.vacation.start')}
				value={startMode}
				options={[
					{ value: 'now', label: t('settings.vacation.startNow') },
					{ value: 'date', label: t('settings.vacation.onDate') }
				]}
				onchange={(v) => (startMode = v === 'date' ? 'date' : 'now')}
			/>
			{#if startMode === 'date'}
				<Field
					label={t('settings.vacation.startDate')}
					type="date"
					min={today}
					bind:value={startDate}
					required
				/>
			{/if}
			<InlineChoice
				label={t('settings.vacation.end')}
				value={endMode}
				options={[
					{ value: 'week', label: t('settings.vacation.oneWeek') },
					{ value: 'twoweeks', label: t('settings.vacation.twoWeeks') },
					{ value: 'open', label: t('settings.vacation.untilEnd') },
					{ value: 'date', label: t('settings.vacation.untilDate') }
				]}
				onchange={(v) => (endMode = v === 'week' || v === 'twoweeks' || v === 'date' ? v : 'open')}
			/>
			{#if endMode === 'date'}
				<Field
					label={t('settings.vacation.endDate')}
					type="date"
					min={startMode === 'date' && startDate !== '' ? startDate : today}
					bind:value={endDate}
					required
				/>
			{/if}
			<InlineChoice
				label={t('settings.vacation.appliesTo')}
				value={scopeMode}
				options={[
					{ value: 'all', label: t('settings.vacation.scopeAll') },
					{ value: 'chosen', label: t('settings.vacation.scopeChosen') }
				]}
				onchange={(v) => (scopeMode = v === 'chosen' ? 'chosen' : 'all')}
			/>
			{#if scopeMode === 'chosen'}
				{#each named as space (space.id)}
					<SwitchRow
						label={space.name}
						checked={chosen.includes(space.id)}
						onchange={() => toggle(space.id)}
					/>
				{/each}
			{/if}
		</Section>

		<Button type="submit" variant="primary" wide disabled={busy}>
			{startMode === 'now' ? t('settings.vacation.startSubmit') : t('settings.vacation.schedule')}
		</Button>
	</form>

	{#if error}
		<p class="error" role="alert">{error}</p>
	{/if}
	{#if note}
		<p class="note" role="status">{note}</p>
	{/if}

	{#if loaded && visible.length > 0}
		<Section title={t('settings.vacation.yours')}>
			<ul class="periods">
				{#each visible as period (period.id)}
					{@const status = periodStatus(period, today)}
					<li>
						<Row
							label={describePeriod(period, today, named)}
							value={status === 'active'
								? t('settings.vacation.active')
								: t('settings.vacation.scheduled')}
							tone={status === 'active' ? 'accent' : 'muted'}
						>
							{#snippet trail()}
								{#if status === 'active'}
									<Button
										variant="plain"
										disabled={busy}
										aria-label={t('settings.vacation.endNowLabel', {
											period: describePeriod(period, today, named)
										})}
										onclick={() => void run(() => planEndEarly(period, today))}
									>
										{t('settings.vacation.endNow')}
									</Button>
								{:else}
									<Button
										variant="plain"
										tone="danger"
										disabled={busy}
										aria-label={t('settings.vacation.cancelLabel', {
											period: describePeriod(period, today, named)
										})}
										onclick={() => void run(() => planCancel(period, today))}
									>
										{t('common.action.cancel')}
									</Button>
								{/if}
							{/snippet}
						</Row>
					</li>
				{/each}
			</ul>
		</Section>
	{/if}
{/if}

<style>
	form:not(.timeoff) {
		display: grid;
		gap: var(--space-3);
	}

	.timeoff {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-4);
	}

	.saved {
		margin: var(--space-1) 0 0;
		min-height: 1lh;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.periods {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.hint {
		margin: 0 0 var(--space-3);
		color: var(--readable-muted);
	}

	.error,
	.note {
		margin-block: var(--space-2);
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
