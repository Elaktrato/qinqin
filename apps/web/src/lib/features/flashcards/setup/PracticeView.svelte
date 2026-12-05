<script lang="ts">
	// The practice choices of the study modal (#303, docs/contracts/study/practice.json): review ahead or cram,
	// the days, the cram source, the session size and, for review ahead, "Count these as real reviews" (off by
	// default, the owner's decision; never on a vacation day). The decks or level and the card types are the
	// modal's. Start practice hands the choice to the modal, which starts the session. Phone first: every group
	// wraps; no romanised text is shown.
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field } from '#lib/ui/index.ts';
	import { scheduleIndex } from '../decks/deckStats';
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
		/** The counts are known (the modal's data is loaded). */
		ready: boolean;
		onstart: (practice: PracticeConfig) => void;
		onback: () => void;
	}

	let { cards, reviews, practice, weights, ctx, scope, kinds, ready, onstart, onback }: Props = $props();

	let type = $state<'ahead' | 'cram'>('ahead');
	let source = $state<'setup' | 'failed'>('setup');
	let dayChoice = $state<number | 'other'>(PRACTICE_DAY_CHOICES[1]);
	let otherDays = $state('14');
	let size = $state<number | null>(DEFAULT_PRACTICE_SIZE);
	// Off every time the choices open (the owner: off by default, never saved).
	let real = $state(false);

	const usesDays = $derived(type === 'ahead' || source === 'failed');
	const days = $derived(dayChoice === 'other' ? (/^\d+$/.test(otherDays.trim()) ? Number(otherDays.trim()) : null) : dayChoice);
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
	<h3 class="title">{t('study.practice.title')}</h3>

	<fieldset class="chips">
		<legend class="label">{t('study.practice.type')}</legend>
		<label class="chip" class:checked={type === 'ahead'}>
			<input type="radio" name="practice-type" value="ahead" bind:group={type} />
			<span>{t('study.practice.ahead')}</span>
		</label>
		<label class="chip" class:checked={type === 'cram'}>
			<input type="radio" name="practice-type" value="cram" bind:group={type} />
			<span>{t('study.practice.cram')}</span>
		</label>
	</fieldset>
	<p class="line muted">{type === 'ahead' ? t('study.practice.aheadHint') : t('study.practice.cramHint')}</p>
	<!-- The promise holds only while the answers are practice: never with "Count these as real reviews" on. -->
	{#if !(type === 'ahead' && real && realAllowed)}
		<p class="line" data-practice-unchanged>{t('study.practice.unchanged')}</p>
	{/if}

	{#if type === 'cram'}
		<fieldset class="chips">
			<legend class="label">{t('study.practice.source')}</legend>
			<label class="chip" class:checked={source === 'setup'}>
				<input type="radio" name="practice-source" value="setup" bind:group={source} />
				<span>{t('study.practice.sourceSetup')}</span>
			</label>
			<label class="chip" class:checked={source === 'failed'}>
				<input type="radio" name="practice-source" value="failed" bind:group={source} />
				<span>{t('study.practice.sourceFailed')}</span>
			</label>
		</fieldset>
	{/if}

	{#if usesDays}
		<fieldset class="chips">
			<legend class="label">{type === 'ahead' ? t('study.practice.daysAhead') : t('study.practice.daysBack')}</legend>
			{#each PRACTICE_DAY_CHOICES as n (n)}
				<label class="chip" class:checked={dayChoice === n}>
					<input type="radio" name="practice-days" value={n} bind:group={dayChoice} />
					<span>{t('study.practice.days', { count: n })}</span>
				</label>
			{/each}
			<label class="chip" class:checked={dayChoice === 'other'}>
				<input type="radio" name="practice-days" value="other" bind:group={dayChoice} />
				<span>{t('study.practice.otherDays')}</span>
			</label>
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
						oninput={(event: Event & { currentTarget: HTMLInputElement }) => (otherDays = event.currentTarget.value)}
					/>
				</div>
			{/if}
		</fieldset>
	{/if}

	<fieldset class="chips">
		<legend class="label">{t('study.practice.size')}</legend>
		{#each PRACTICE_SIZES as n (n ?? 'all')}
			<label class="chip" class:checked={size === n}>
				<input type="radio" name="practice-size" value={n} bind:group={size} />
				<span>{n === null ? t('study.practice.sizeAll') : n}</span>
			</label>
		{/each}
	</fieldset>

	{#if type === 'ahead'}
		<label class="switch">
			<input type="checkbox" bind:checked={real} disabled={!realAllowed} data-real />
			<span>{t('study.practice.real')}</span>
		</label>
		<p class="line muted note">{realAllowed ? t('study.practice.realNote') : t('study.practice.realVacation')}</p>
	{/if}

	<p class="line" role="status" data-practice-count>
		{#if covered !== null}{t('study.practice.count', { count: covered })} · {t('study.modal.session', { count: sessionCount })}{/if}
	</p>
	<p class="line muted note">{t('study.practice.fromSetup')}</p>

	<div class="actions">
		<Button variant="primary" data-practice-start disabled={sessionCount === 0} onclick={start}>{t('study.practice.start')}</Button>
		<Button onclick={onback}>{t('common.action.back')}</Button>
	</div>
</div>

<style>
	.practice {
		display: grid;
		gap: var(--space-3);
		min-width: 0;
	}
	.title {
		margin: 0;
		font-size: var(--font-size-m, var(--font-size-label));
		font-weight: var(--weight-strong);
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
	.chips {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		border: 0;
		min-width: 0;
	}
	.label {
		width: 100%;
		padding: 0;
		margin-block-end: var(--space-1);
		font-size: var(--font-size-label);
		font-weight: var(--weight-medium);
	}
	/* The study modal's chip (design §9): a label on a --raised wash; a checked one in the primary wash. */
	.chip {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		min-height: var(--hit);
		padding: 0 var(--space-3);
		border-radius: var(--radius);
		background: var(--raised);
		font-size: var(--font-size-label);
		font-weight: var(--weight-medium);
		cursor: pointer;
	}
	.chip.checked {
		background: var(--primary-wash);
	}
	.chip input {
		margin: 0;
		accent-color: var(--accent);
	}
	.chip:has(input:focus-visible),
	.switch:has(input:focus-visible) {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.days {
		width: 6rem;
	}
	.switch {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--hit);
		font-weight: var(--weight-medium);
		cursor: pointer;
	}
	.switch input {
		margin: 0;
		accent-color: var(--accent);
	}
	.switch:has(input:disabled) {
		cursor: default;
		color: var(--readable-muted);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	@media (forced-colors: active) {
		.chip {
			outline: 1px solid CanvasText;
		}
	}
</style>
