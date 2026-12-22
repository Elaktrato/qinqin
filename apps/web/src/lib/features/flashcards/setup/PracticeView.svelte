<script lang="ts">
	// The practice choices of StudyCustom (#303, docs/contracts/study/practice.json; v0.11.0 StudyCustom board,
	// #359): for review ahead or cram (StudyCustom's radio list picks which) the days, the cram source, the session
	// size and, for review ahead, "Count these as real reviews" (off by default, the owner's decision; never on a
	// vacation day). The decks or level and the card types are the modal's. Start practice hands the choice to the
	// modal, which starts the session. Phone first: every group wraps; no romanised text is shown.
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, InlineChoice, SwitchRow } from '#lib/ui/index.ts';
	import { scheduleIndex } from '#lib/studycore/scheduler.ts';
	import {
		DEFAULT_PRACTICE_SIZE,
		MAX_PRACTICE_DAYS,
		MIN_PRACTICE_DAYS,
		PRACTICE_DAY_CHOICES,
		PRACTICE_SIZES,
		practiceCandidates,
		validPracticeDays,
		type PracticeScope
	} from '../session/practicePlan';
	import type { PracticeConfig } from '../session/practiceSession';
	import type { StudyContext } from '#lib/studycore/studyContext.ts';
	import type { PracticeEvent, ReviewEvent, StudyCard, StudyCardKind } from '#lib/studycore/types.ts';

	interface Props {
		cards: readonly StudyCard[];
		reviews: readonly ReviewEvent[];
		practice: readonly PracticeEvent[];
		weights: readonly number[];
		ctx: StudyContext;
		scope: PracticeScope;
		kinds: readonly StudyCardKind[];
		/** Review ahead or cram (StudyCustom's choice). */
		type: 'ahead' | 'cram';
		/** The counts are known (the modal's data is loaded). */
		ready: boolean;
		onstart: (practice: PracticeConfig) => void;
	}

	let { cards, reviews, practice, weights, ctx, scope, kinds, type, ready, onstart }: Props = $props();

	let source = $state<'setup' | 'failed'>('setup');
	let dayChoice = $state<number | 'other'>(PRACTICE_DAY_CHOICES[1]);
	let otherDays = $state('14');
	let size = $state<number | null>(DEFAULT_PRACTICE_SIZE);
	// Off every time the choices open (the owner: off by default, never saved).
	let real = $state(false);

	const usesDays = $derived(type === 'ahead' || source === 'failed');
	const daysLabel = $derived(type === 'ahead' ? t('study.practice.daysAhead') : t('study.practice.daysBack'));
	const days = $derived(
		dayChoice === 'other' ? (/^\d+$/.test(otherDays.trim()) ? Number(otherDays.trim()) : null) : dayChoice
	);
	const daysValid = $derived(validPracticeDays(days));
	const realAllowed = $derived(!ctx.vacationToday);

	const schedules = $derived(scheduleIndex(cards, reviews, weights, ctx.clock));
	const covered = $derived.by((): number | null => {
		if (!ready || (usesDays && !daysValid)) return null;
		const d = days as number;
		const request =
			type === 'ahead'
				? { type, days: d, scope, kinds, size: null }
				: source === 'failed'
					? { type, source, days: d, scope, kinds, size: null }
					: { type, source, scope, kinds, size: null };
		return practiceCandidates({
			request,
			cards,
			scheduleOf: (id) => schedules.get(id) ?? null,
			reviews,
			practice,
			now: new Date(),
			day: ctx.day
		}).length;
	});
	const sessionCount = $derived(covered === null ? 0 : size === null ? covered : Math.min(size, covered));

	function start(): void {
		if (sessionCount === 0) return;
		const d = days as number;
		const choice: PracticeConfig =
			type === 'ahead'
				? { type: 'ahead', days: d, size, real: real && realAllowed }
				: source === 'failed'
					? { type: 'cram', source: 'failed', days: d, size }
					: { type: 'cram', source: 'setup', size };
		onstart(choice);
	}
</script>

<div class="practice">
	<!-- The promise holds only while the answers are practice: never with "Count these as real reviews" on. -->
	{#if !(type === 'ahead' && real && realAllowed)}
		<p class="line" data-practice-unchanged>{t('study.practice.unchanged')}</p>
	{/if}

	{#if type === 'cram'}
		<InlineChoice
			label={t('study.practice.source')}
			value={source}
			onchange={(v) => (source = v === 'failed' ? 'failed' : 'setup')}
			options={[
				{ value: 'setup', label: t('study.practice.sourceSetup') },
				{ value: 'failed', label: t('study.practice.sourceFailed') }
			]}
		/>
	{/if}

	{#if usesDays}
		<InlineChoice
			label={daysLabel}
			value={String(dayChoice)}
			options={[
				...PRACTICE_DAY_CHOICES.map((n) => ({
					value: String(n),
					label: t('study.practice.days', { count: n })
				})),
				{ value: 'other', label: t('study.practice.otherDays') }
			]}
			onchange={(v) => (dayChoice = v === 'other' ? 'other' : Number(v))}
		/>
		{#if dayChoice === 'other'}
			<div class="days">
				<Field
					label={t('study.practice.daysInput')}
					hideLabel
					type="number"
					inputmode="numeric"
					min={String(MIN_PRACTICE_DAYS)}
					max={String(MAX_PRACTICE_DAYS)}
					step="1"
					value={otherDays}
					aria-invalid={!daysValid}
					oninput={(event: Event & { currentTarget: HTMLInputElement }) =>
						(otherDays = event.currentTarget.value)}
				/>
			</div>
		{/if}
	{/if}

	<InlineChoice
		label={t('study.practice.size')}
		value={size === null ? 'all' : String(size)}
		options={PRACTICE_SIZES.map((n) => ({
			value: n === null ? 'all' : String(n),
			label: n === null ? t('study.practice.sizeAll') : String(n)
		}))}
		onchange={(v) => (size = v === 'all' ? null : Number(v))}
	/>

	{#if type === 'ahead'}
		<SwitchRow
			label={t('study.practice.real')}
			sub={realAllowed ? t('study.practice.realNote') : t('study.practice.realVacation')}
			bind:checked={real}
			disabled={!realAllowed}
		/>
	{/if}

	<p class="line" role="status" data-practice-count>
		{#if covered !== null}{t('study.practice.count', { count: covered })} · {t('study.modal.session', {
				count: sessionCount
			})}{/if}
	</p>
	<p class="line muted note">{t('study.practice.fromSetup')}</p>

	<Button variant="primary" wide data-practice-start disabled={sessionCount === 0} onclick={start}>
		{t('study.practice.start')}
	</Button>
</div>

<style>
	.practice {
		display: grid;
		gap: var(--space-3);
		min-width: 0;
	}
	.line {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.muted {
		color: var(--readable-muted);
	}
	.note {
		font-size: var(--font-size-label);
	}
	.days {
		width: 6rem;
	}
</style>
