<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { readingBeside } from '#lib/entry/displayForm.ts';
	import { getFrequencyPacks } from '#lib/api/frequency.ts';
	import type { StarterEntry } from '#lib/api/frequency.ts';
	import { WORD_STATES } from '#lib/stats/wordStates.ts';
	import { wordStage } from '#lib/stages/stages.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { knownEntries } from '#lib/studycore/known.ts';
	import { PartialPushError } from '#lib/sync/push.ts';
	import { loadRawStudyData } from '#lib/studycore/data.ts';
	import { pushStudy } from '#lib/studycore/commands/write.ts';
	import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { flashcardsHref, type FlashcardsRoute } from '../route';
	import { addPlanRows, planAddToDeck } from './addToDeck';
	import { createDecksData } from './decksData.svelte';
	import {
		loadStarterEntries,
		starterAddItems,
		starterAddedText,
		starterCredit,
		starterDecks,
		starterTarget,
		starterView,
		duplicateGlosses,
		type StarterDeck
	} from './starterDecks';
	import { Button, PageHead, ProgressLine, Row, SectionHeading, Skeleton, StateNote } from '#lib/ui/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	const roman = useRomanisation();

	// A starter deck (#75; v0.11.0 LevelDeck board, #360): the pack's top words as the server resolves them, with the
	// learner's state; known words are skipped and never added. It has no session of its own: "Add the n to my decks"
	// is the one primary, then study the copy like any deck.
	let { route }: { route: Extract<FlashcardsRoute, { view: 'system-frequency' }> } = $props();

	const store = createDecksData(session);
	const workspace = $derived(session.workspaces.current);
	const workspaceId = $derived(workspace?.id ?? null);
	$effect(() => {
		void store.load(workspaceId);
	});

	let deck = $state.raw<StarterDeck | null | undefined>(undefined); // undefined: still loading
	let entries = $state.raw<StarterEntry[] | null>(null);
	let loadError = $state('');

	$effect(() => {
		const language = workspace?.language;
		const wanted = route;
		deck = undefined;
		entries = null;
		loadError = '';
		if (language === undefined) {
			deck = null;
			return;
		}
		getFrequencyPacks()
			.then(async (packs) => {
				const found =
					starterDecks(Array.isArray(packs) ? packs : [], language).find(
						(d) => d.packId === wanted.packId && d.size === wanted.size
					) ?? null;
				deck = found;
				if (found !== null)
					entries = await loadStarterEntries(session.caches.starters, found.packNumId, found.size);
			})
			.catch((err) => {
				loadError = errorText(err, t('flashcards.system.loadDeckFailed'));
			});
	});

	const data = $derived(store.data);
	const known = $derived(
		data === null ? new Set<number>() : knownEntries(data.cards, (id) => data.index.get(id) ?? null, data.known)
	);
	const view = $derived(starterView(entries ?? [], known));
	const glosses = $derived(duplicateGlosses(view.shown));
	const existingIds = $derived(new Set([GENERAL_DECK_ID, ...(data?.decks ?? []).map((d) => d.id)]));
	const vocabByEntry = $derived.by(() => {
		const map = new Map<number, string>();
		for (const card of data?.cards ?? []) {
			if (card.kind === 'vocab' && card.deckIds.some((id) => existingIds.has(id))) map.set(card.entryId, card.id);
		}
		return map;
	});
	const ownedCount = $derived(view.shown.filter((e) => vocabByEntry.has(e.id)).length);
	const missing = $derived(view.shown.filter((e) => !vocabByEntry.has(e.id)));
	const owned = $derived(view.shown.filter((e) => vocabByEntry.has(e.id)));
	const target = $derived(deck ? starterTarget(deck) : null);
	const existingCopy = $derived(target === null ? null : (data?.decks.find((d) => d.id === target.id) ?? null));

	function stateLabel(entryId: number): string {
		const cardId = vocabByEntry.get(entryId);
		if (cardId === undefined || data === null) return t('flashcards.system.notStudied');
		const state = wordStage(data.index.get(cardId) ?? null);
		return WORD_STATES.find((s) => s.state === state)?.label ?? t('flashcards.system.notStudied');
	}

	let busy = $state(false);
	let progress = $state<{ done: number; total: number } | null>(null);
	let result = $state('');
	let error = $state('');

	async function add(): Promise<void> {
		if (deck === null || deck === undefined || target === null || entries === null || workspaceId === null) return;
		busy = true;
		result = '';
		error = '';
		progress = null;
		let headRows = 0;
		try {
			// Known words come from a fresh load of the study history: with the page's
			// data missing (a failed load) every known word would be added.
			await store.load(workspaceId, true);
			const fresh = store.data;
			if (store.status !== 'ready' || fresh === null) {
				error = t('flashcards.system.knownFailed');
				return;
			}
			const knownNow = knownEntries(fresh.cards, (id) => fresh.index.get(id) ?? null, fresh.known);
			// Planned from the stored rows right now, so a retry adds only the rest.
			const raw = await loadRawStudyData(session.study, workspaceId);
			const named = { ...target, name: raw.decks.find((d) => d.id === target.id)?.name ?? target.name };
			const plan = planAddToDeck({
				items: starterAddItems(entries),
				target: named,
				existingDeck: raw.decks.find((d) => d.id === target.id) ?? null,
				rawCards: raw.cards,
				unreadable: raw.unreadable,
				now: new Date(),
				exclude: knownNow,
				// Joined cards keep their older createdAt, so the copy studies by frequency.
				settings: { newOrder: { by: 'frequency' }, exists: raw.deckSettings?.[target.id] !== undefined }
			});
			const rows = addPlanRows(plan, raw);
			if (plan.writes.length === 0) {
				// A deck or settings row alone (a deleted copy) is still written.
				if (rows.length > 0) await pushStudy(session.study, workspaceId, rows);
				result = t('flashcards.system.nothingNew', { name: named.name });
				return;
			}
			headRows = rows.length - plan.writes.length;
			const total = plan.writes.length;
			progress = { done: 0, total };
			await pushStudy(session.study, workspaceId, rows, {
				onProgress: (done) => (progress = { done: Math.max(0, done - headRows), total })
			});
			result = starterAddedText(plan);
		} catch (err) {
			error =
				err instanceof PartialPushError && err.skipped === 0
					? t('flashcards.system.addedPartial', { count: Math.max(0, err.done - headRows) })
					: errorText(err, t('flashcards.system.addFailed'));
		} finally {
			busy = false;
			progress = null;
			void store.load(workspaceId, true);
		}
	}
</script>

{#snippet itemRow(item: StarterEntry, value?: string)}
	{@const reading = roman.text(readingBeside(item.written, item.readings), workspace?.language ?? '')}
	<li>
		<Row
			href={`/entry/${item.id}`}
			label={item.written}
			lang={studyLang(workspace?.language)}
			sub={[reading, glosses.get(item.id) ?? ''].filter(Boolean).join(' · ') || undefined}
			{value}
		/>
	</li>
{/snippet}

{#if loadError}
	<StateNote kind="error" level={1} text={loadError} />
{:else if deck === undefined || store.status === 'loading'}
	<PageHead title={t('flashcards.list.ready')} back={flashcardsHref({ view: 'ready' })} />
	<Skeleton count={6} />
{:else if deck === null || target === null}
	<StateNote
		kind="not-found"
		level={1}
		text={t('flashcards.deck.notFound')}
		action={{ label: t('flashcards.deck.backToDecks'), href: flashcardsHref({ view: 'list' }) }}
	/>
{:else}
	<PageHead
		title={target.name}
		big
		back={flashcardsHref({ view: 'ready' })}
		backLabel={t('flashcards.list.ready')}
		sub={entries === null
			? undefined
			: `${t('flashcards.system.words', { count: view.shown.length })} · ${t('flashcards.system.inYourDecks', { count: ownedCount })} · ${t('flashcards.system.notYetCount', { count: view.shown.length - ownedCount })}`}
	/>
	<p class="hint">
		<span>{starterCredit(deck)}</span> · <a href="/sources">{t('flashcards.system.dataLicences')}</a>
	</p>
	{#if entries === null}
		<Skeleton count={6} label={t('flashcards.system.loadingWords')} />
	{:else}
		<ProgressLine
			label={t('flashcards.system.inYourDecks', { count: ownedCount })}
			value={ownedCount}
			max={Math.max(1, view.shown.length)}
			text={`${formatNumber(ownedCount)} / ${formatNumber(view.shown.length)}`}
		/>
		{#if view.knownLine !== null}
			<p class="hint">{view.knownLine}</p>
		{/if}
		<div class="actions">
			<Button variant="primary" wide disabled={busy} onclick={add}>
				{missing.length > 0
					? t('flashcards.system.addCount', { count: missing.length })
					: t('flashcards.system.addToMine')}
			</Button>
			{#if existingCopy !== null}
				<Button wide href={flashcardsHref({ view: 'deck', deckId: existingCopy.id })}>
					{t('flashcards.starter.openCopy')}
				</Button>
			{/if}
		</div>
		{#if progress !== null}
			<p role="status" aria-label={t('flashcards.system.adding')}>
				{t('flashcards.system.addingProgress', { done: progress.done, total: progress.total })}
			</p>
		{/if}
		{#if result}
			<p role="status">{result}</p>
		{/if}
		{#if error}
			<p class="error" role="alert">{error}</p>
			<Button variant="plain" disabled={busy} onclick={add}>{t('flashcards.deck.tryAgain')}</Button>
		{/if}
		{#if missing.length > 0}
			<section aria-labelledby="starter-missing">
				<SectionHeading id="starter-missing" text={t('flashcards.system.notYet')} />
				<ul class="items">
					{#each missing as item (item.id)}{@render itemRow(item)}{/each}
				</ul>
			</section>
		{/if}
		{#if owned.length > 0}
			<section aria-labelledby="starter-owned">
				<SectionHeading id="starter-owned" text={t('flashcards.system.inYourDecksTitle')} />
				<ul class="items">
					{#each owned as item (item.id)}{@render itemRow(item, stateLabel(item.id))}{/each}
				</ul>
			</section>
		{/if}
	{/if}
{/if}

<style>
	.hint {
		margin: 0 0 var(--space-3);
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}

	.actions {
		display: grid;
		gap: var(--space-2);
		margin-block: var(--space-3);
	}

	section {
		margin-top: var(--space-4);
	}

	.items {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.error {
		color: var(--readable-bad);
	}
</style>
