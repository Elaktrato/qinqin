<script lang="ts">
	// The focus view of the study modal (#76, docs/contracts/study/focus.json): a session of the weakest characters'
	// cards or of the leeches, 20 cards by default. Its answers are ordinary reviews (the schedule and the mastery map
	// follow them), so it is not offered on a vacation day. The card types are the modal's; every deck counts. Start
	// hands the choice to the modal, which starts the session. Phone first: every group wraps; no romanised text.
	import { t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';
	import { scheduleIndex } from '../decks/deckStats';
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
		/** The language has a character map (the weakest characters are offered). */
		characters: boolean;
		/** The source the view opens on. */
		initial: FocusSource;
		/** The counts are known (the modal's data is loaded). */
		ready: boolean;
		onstart: (practice: PracticeConfig) => void;
		onback: () => void;
	}

	let { cards, reviews, weights, ctx, kinds, characters, initial, ready, onstart, onback }: Props = $props();

	// The view opens on the source it was asked for; without a character map only the leeches.
	// svelte-ignore state_referenced_locally
	let chosen = $state<FocusSource>(initial);
	const source = $derived<FocusSource>(characters ? chosen : 'leeches');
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
	<h3 class="title">{t('study.focus.title')}</h3>
	<p class="line muted">{t('study.focus.intro')}</p>

	{#if characters}
		<fieldset class="chips">
			<legend class="label">{t('study.focus.source')}</legend>
			<label class="chip" class:checked={source === 'weak'}>
				<input type="radio" name="focus-source" value="weak" bind:group={chosen} />
				<span>{t('study.focus.sourceWeak')}</span>
			</label>
			<label class="chip" class:checked={source === 'leeches'}>
				<input type="radio" name="focus-source" value="leeches" bind:group={chosen} />
				<span>{t('study.focus.sourceLeeches')}</span>
			</label>
		</fieldset>
	{/if}
	<p class="line muted">{source === 'weak' ? t('study.focus.weakHint') : t('study.focus.leechesHint')}</p>

	<fieldset class="chips">
		<legend class="label">{t('study.practice.size')}</legend>
		{#each sizes as n (n ?? 'all')}
			<label class="chip" class:checked={size === n}>
				<input type="radio" name="focus-size" value={n} bind:group={size} />
				<span>{n === null ? t('study.practice.sizeAll') : n}</span>
			</label>
		{/each}
	</fieldset>

	<p class="line" role="status" data-focus-count>
		{#if covered !== null}{#if source === 'weak'}{t('study.focus.weakCount', { count: weak })} · {/if}{t('study.focus.count', { count: covered })} · {t('study.modal.session', { count: sessionCount })}{/if}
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

	<div class="actions">
		<Button variant="primary" data-focus-start disabled={sessionCount === 0 || vacation} onclick={start}>{t('study.focus.start')}</Button>
		<Button onclick={onback}>{t('common.action.back')}</Button>
	</div>
</div>

<style>
	.focus {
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
	.chip:has(input:focus-visible) {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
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
