<script lang="ts">
	// The focus choices of StudyCustom (#76, docs/contracts/study/focus.json; v0.11.0 StudyCustom board, #359): a
	// session of the weakest characters' cards or of the leeches (StudyCustom's radio list picks which), 20 cards by
	// default. Its answers are ordinary reviews (the schedule and the mastery map follow them), so it is not offered on
	// a vacation day. The card types are the modal's; every deck counts. Start hands the choice to the modal, which
	// starts the session. Phone first: every group wraps; no romanised text.
	import { t } from '#lib/i18n/index.ts';
	import { Button, InlineChoice } from '#lib/ui/index.ts';
	import { scheduleIndex } from '#lib/studycore/scheduler.ts';
	import { flashcardsHref } from '../route';
	import {
		DEFAULT_FOCUS_SIZE,
		FOCUS_SIZES,
		focusCandidates,
		suspendedLeeches,
		weakCharacters,
		type FocusSource
	} from '../session/focusPlan';
	import { LEECHES_QUERY } from '../session/leechStep';
	import type { PracticeConfig } from '../session/practiceSession';
	import type { StudyContext } from '#lib/studycore/studyContext.ts';
	import type { ReviewEvent, StudyCard, StudyCardKind } from '#lib/studycore/types.ts';

	interface Props {
		cards: readonly StudyCard[];
		reviews: readonly ReviewEvent[];
		weights: readonly number[];
		ctx: StudyContext;
		kinds: readonly StudyCardKind[];
		/** The weakest characters or the leeches (StudyCustom's choice). */
		source: FocusSource;
		/** The counts are known (the modal's data is loaded). */
		ready: boolean;
		onstart: (practice: PracticeConfig) => void;
	}

	let { cards, reviews, weights, ctx, kinds, source, ready, onstart }: Props = $props();

	let size = $state<number | null>(DEFAULT_FOCUS_SIZE);
	// "All" is offered for the leeches only; the weakest characters always have a size.
	const sizes = $derived<(number | null)[]>(source === 'leeches' ? [...FOCUS_SIZES, null] : [...FOCUS_SIZES]);
	$effect(() => {
		if (source === 'weak' && size === null) size = DEFAULT_FOCUS_SIZE;
	});

	const vacation = $derived(ctx.vacationToday);
	const schedules = $derived(scheduleIndex(cards, reviews, weights, ctx.clock));
	const scheduleOf = (id: string) => schedules.get(id) ?? null;
	const weak = $derived(ready && source === 'weak' ? weakCharacters(cards, scheduleOf).length : 0);
	const covered = $derived.by((): number | null => {
		if (!ready) return null;
		return focusCandidates({
			request: { source, kinds, size: null },
			cards,
			scheduleOf,
			reviews,
			now: new Date(),
			day: ctx.day
		}).length;
	});
	const suspended = $derived(ready && source === 'leeches' ? suspendedLeeches(cards, kinds) : 0);
	const sessionCount = $derived(covered === null ? 0 : size === null ? covered : Math.min(size, covered));

	function start(): void {
		if (sessionCount === 0 || vacation) return;
		onstart({ type: 'focus', source, size: source === 'weak' && size === null ? DEFAULT_FOCUS_SIZE : size });
	}
</script>

<div class="focus">
	<p class="line muted">{t('study.focus.intro')}</p>

	<InlineChoice
		label={t('study.practice.size')}
		value={size === null ? 'all' : String(size)}
		options={sizes.map((n) => ({
			value: n === null ? 'all' : String(n),
			label: n === null ? t('study.practice.sizeAll') : String(n)
		}))}
		onchange={(v) => (size = v === 'all' ? null : Number(v))}
	/>

	<p class="line" role="status" data-focus-count>
		{#if covered !== null}{#if source === 'weak'}{t('study.focus.weakCount', { count: weak })} ·
			{/if}{t('study.focus.count', { count: covered })} · {t('study.modal.session', { count: sessionCount })}{/if}
	</p>
	{#if suspended > 0}
		<p class="line muted note">
			{t('study.focus.suspended', { count: suspended })}
			<a href={`${flashcardsHref({ view: 'cards' })}?${LEECHES_QUERY}`}>{t('study.session.leech.show')}</a>
		</p>
	{/if}
	{#if vacation}
		<p class="line" role="status">{t('study.practice.realVacation')}</p>
	{/if}
	<p class="line muted note">{t('study.focus.fromSetup')}</p>

	<Button variant="primary" wide data-focus-start disabled={sessionCount === 0 || vacation} onclick={start}>
		{t('study.focus.start')}
	</Button>
</div>

<style>
	.focus {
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
</style>
