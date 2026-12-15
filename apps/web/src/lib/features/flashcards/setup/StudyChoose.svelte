<script lang="ts">
	// "What to study" (v0.11.0 StudyChoose board; #358): a view of the study sheet, opened from its What row. From
	// my decks (each with what it holds today) or a level (the scheme and the level); every choice is saved at once
	// to the setup (session.setups), as on /study/advanced, which the Advanced link opens for the limits, the order
	// and the card kinds per deck. Done returns to Start.
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import type { Level } from '#lib/api/types.ts';
	import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';
	import type { StudySessionMode } from '../session/session';
	import type { SetupPatch } from './setupStore.svelte';
	import type { SetupPlanner } from './setupPlanner.svelte';
	import { deckDue } from './setupPlan';
	import { Button, CheckGrid, InlineChoice, Row } from '#lib/ui/index.ts';

	let {
		planner,
		advancedHref,
		onadvanced,
		ondone
	}: { planner: SetupPlanner; advancedHref: string; onadvanced: () => void; ondone: () => void } = $props();

	const session = useSession();
	const data = $derived(planner.data);
	const setup = $derived(planner.setup);

	let heading = $state<HTMLElement>();
	$effect(() => heading?.focus());

	const allDecks = $derived([
		{ id: GENERAL_DECK_ID, name: t('flashcards.deck.general'), createdAt: '' },
		...[...data.decks]
			.filter((d) => d.id !== GENERAL_DECK_ID)
			.sort((a, b) => a.createdAt.localeCompare(b.createdAt) || a.id.localeCompare(b.id))
	]);
	const due = $derived(
		setup === null || !planner.ready
			? {}
			: deckDue(
					{
						status: 'ready',
						mode: 'decks',
						deckIds: planner.deckIds,
						kinds: planner.kinds,
						newLimit: setup.newLimit,
						reviewLimit: setup.reviewLimit,
						cards: data.cards,
						reviews: data.reviews,
						deckSettings: data.deckSettings,
						weights: data.weights,
						ctx: data.ctx,
						language: planner.language,
						skip: session.eligibility.skip(),
						level: {
							scheme: null,
							levelName: null,
							schemesLoaded: false,
							schemeError: '',
							schemeCount: 0,
							entries: [],
							loading: false,
							error: ''
						}
					},
					allDecks.map((d) => d.id),
					new Date()
				)
	);
	const deckOptions = $derived(
		allDecks.map((deck) => {
			const n = (due as Record<string, number>)[deck.id];
			const label =
				n === undefined
					? deck.name
					: n > 0
						? t('study.choose.deckDue', { deck: deck.name, count: n })
						: t('study.choose.deckNothing', { deck: deck.name });
			// The last ticked deck cannot be unticked: a session needs one.
			return { value: deck.id, label, disabled: planner.deckIds.length === 1 && planner.deckIds[0] === deck.id };
		})
	);
	const schemeLevels = $derived.by((): Level[] =>
		planner.scheme === null ? [] : [...planner.scheme.levels].sort((a, b) => a.ord - b.ord)
	);

	function save(change: SetupPatch): void {
		const ws = planner.workspaceId;
		if (ws === null || setup === null) return;
		void session.setups.update(ws, change);
	}

	function firstLevel(levels: readonly Level[]): string | null {
		return [...levels].sort((a, b) => a.ord - b.ord)[0]?.name ?? null;
	}

	function selectMode(next: string): void {
		const mode = next as StudySessionMode;
		if (setup === null) return;
		if (mode === 'levels' && planner.scheme === null && data.schemes.length > 0) {
			const first = data.schemes[0];
			save({ mode, schemeId: first.id, levelName: firstLevel(first.levels) });
			return;
		}
		save({ mode });
	}

	function selectDecks(values: string[]): void {
		if (values.length === 0) return;
		save({
			decks:
				values.length === allDecks.length
					? 'all'
					: allDecks.map((d) => d.id).filter((id) => values.includes(id))
		});
	}

	function selectScheme(id: string): void {
		const chosen = data.schemes.find((s) => String(s.id) === id);
		if (chosen !== undefined) save({ mode: 'levels', schemeId: chosen.id, levelName: firstLevel(chosen.levels) });
	}
</script>

<div class="choose">
	<h2 class="title" tabindex="-1" bind:this={heading}>{t('study.choose.title')}</h2>
	{#if setup !== null}
		<InlineChoice
			label={t('study.choose.from')}
			value={setup.mode}
			options={[
				{ value: 'decks', label: t('study.setup.myDecks') },
				{ value: 'levels', label: t('study.choose.level') }
			]}
			onchange={selectMode}
		/>
		{#if setup.mode === 'decks'}
			{#if !planner.ready}
				<p class="line muted" role="status">{t('study.modal.loading')}</p>
			{:else}
				<CheckGrid
					label={t('study.decks.title')}
					columns={1}
					values={[...planner.deckIds]}
					options={deckOptions}
					onchange={selectDecks}
				/>
			{/if}
		{:else if data.schemeError}
			<p class="line error" role="alert">{data.schemeError}</p>
		{:else if !data.schemesLoaded}
			<p class="line muted" role="status">{t('study.level.loadingSchemes')}</p>
		{:else if data.schemes.length === 0}
			<p class="line muted">{t('study.level.noSchemes')}</p>
		{:else}
			{#if data.schemes.length > 1}
				<InlineChoice
					label={t('study.level.scheme')}
					value={planner.scheme === null ? '' : String(planner.scheme.id)}
					options={data.schemes.map((s) => ({ value: String(s.id), label: s.name }))}
					onchange={selectScheme}
				/>
			{/if}
			<InlineChoice
				label={t('study.level.level')}
				value={setup.levelName ?? ''}
				options={schemeLevels.map((level) => ({ value: level.name, label: level.name }))}
				onchange={(name) => save({ mode: 'levels', schemeId: planner.scheme?.id ?? null, levelName: name })}
			/>
			<p class="line muted">{t('study.choose.levelNote')}</p>
			{#if data.levelError}<p class="line error" role="alert">{data.levelError}</p>{/if}
		{/if}
		<Row label={t('study.choose.advanced')} href={advancedHref} onclick={onadvanced} />
	{/if}
	<div class="done"><Button variant="primary" wide onclick={ondone}>{t('study.choose.done')}</Button></div>
</div>

<style>
	.choose {
		display: grid;
		gap: var(--space-3);
	}
	.title {
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
	}
	.title:focus {
		outline: none;
	}
	.line {
		margin: 0;
	}
	.muted {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
	}
	.done {
		margin-top: var(--space-2);
	}
</style>
