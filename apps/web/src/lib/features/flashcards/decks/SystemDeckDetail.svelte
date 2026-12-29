<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { readingBeside } from '#lib/entry/displayForm.ts';
	import { goto } from '$app/navigation';
	import { getSchemes } from '#lib/api/schemes.ts';
	import type { EntryBase } from '#lib/api/types.ts';
	import { WORD_STATES } from '#lib/stats/wordStates.ts';
	import { wordStage } from '#lib/stages/stages.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { saveConfig } from '../session/session';
	import { here } from '#lib/routing/here.ts';
	import { PartialPushError } from '#lib/sync/push.ts';
	import { loadRawStudyData } from '#lib/studycore/data.ts';
	import { pushStudy } from '#lib/studycore/commands/write.ts';
	import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { flashcardsHref, type FlashcardsRoute } from '../route';
	import { addPlanRows, planAddToDeck } from './addToDeck';
	import { createDecksData } from './decksData.svelte';
	import { loadLevelItems } from './systemDeckItems';
	import { levelDecks, ownedLevelDeckId, type LevelDeck } from './systemDecks';
	import { levelSessionConfig, loadedSetup } from './studyStart';
	import { Button, PageHead, ProgressLine, Row, SectionHeading, Select, Skeleton, StateNote } from '#lib/ui/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	const roman = useRomanisation();

	// A read-only level deck (v0.11.0 LevelDeck board, #360): how much of it is yours, "Add the n to my decks" as the
	// one primary (idempotent, see addToDeck.ts; into a copy of its own or any deck), Study this level, then its words:
	// the ones not in the learner's decks yet, and the rest with their stage.
	let { route }: { route: Extract<FlashcardsRoute, { view: 'system-level' }> } = $props();

	const store = createDecksData(session);
	const workspace = $derived(session.workspaces.current);
	const workspaceId = $derived(workspace?.id ?? null);
	$effect(() => {
		void store.load(workspaceId);
	});

	let deck = $state.raw<LevelDeck | null | undefined>(undefined); // undefined: still loading
	let items = $state.raw<EntryBase[] | null>(null);
	let loadError = $state('');

	$effect(() => {
		const language = workspace?.language;
		const wanted = route;
		deck = undefined;
		items = null;
		loadError = '';
		if (wanted.view !== 'system-level' || language === undefined) {
			deck = null;
			return;
		}
		getSchemes(session.caches.schemeList)
			.then(async (schemes) => {
				const found =
					levelDecks(schemes, language).find((d) => d.packId === wanted.packId && d.level === wanted.level) ??
					null;
				deck = found;
				if (found !== null) items = await loadLevelItems(session.caches.levelItems, found);
			})
			.catch((err) => {
				loadError = errorText(err, t('flashcards.system.loadDeckFailed'));
			});
	});

	const data = $derived(store.data);
	const existingIds = $derived(new Set([GENERAL_DECK_ID, ...(data?.decks ?? []).map((d) => d.id)]));
	const vocabByEntry = $derived.by(() => {
		const map = new Map<number, string>();
		for (const card of data?.cards ?? []) {
			if (card.kind === 'vocab' && card.deckIds.some((id) => existingIds.has(id))) map.set(card.entryId, card.id);
		}
		return map;
	});
	const ownedCount = $derived((items ?? []).filter((e) => vocabByEntry.has(e.id)).length);
	const missing = $derived((items ?? []).filter((e) => !vocabByEntry.has(e.id)));
	const owned = $derived((items ?? []).filter((e) => vocabByEntry.has(e.id)));
	const allAdded = $derived(items !== null && items.length > 0 && missing.length === 0);

	function stateLabel(entryId: number): string {
		const cardId = vocabByEntry.get(entryId);
		if (cardId === undefined || data === null) return t('flashcards.system.notStudied');
		const state = wordStage(data.index.get(cardId) ?? null);
		return WORD_STATES.find((s) => s.state === state)?.label ?? t('flashcards.system.notStudied');
	}

	const newName = $derived(deck ? `${deck.schemeName} · ${deck.level}` : '');
	const ownedId = $derived(deck ? ownedLevelDeckId(deck.packId, deck.level) : '');
	// The owned copy of this level, if there already is one (it may have been renamed).
	const existingCopy = $derived(data?.decks.find((d) => d.id === ownedId) ?? null);
	let targetChoice = $state('new');
	let busy = $state(false);
	let progress = $state<{ done: number; total: number } | null>(null);
	let result = $state('');
	let error = $state('');
	// A push the server partly skipped may be retried once from a fresh pull; the same
	// skip again means a newer row is out of reach, and a third try cannot help.
	let retryable = $state(true);
	let skippedBefore = false;

	// The saved setup's limits count here; a deep link must not start from the defaults.
	$effect(() => {
		if (workspaceId !== null) void session.setups.refresh(workspaceId);
	});

	async function study(): Promise<void> {
		const level = deck;
		if (level === null || level === undefined) return;
		const ws = session.workspaces.current?.id ?? null;
		if (ws === null) return;
		const setup = await loadedSetup(session.setups, ws);
		saveConfig(levelSessionConfig(setup, level.schemeId, level.level, here()));
		void goto('/study/session');
	}

	function words(n: number): string {
		return deck?.unit === 'character'
			? t('flashcards.system.characters', { count: n })
			: t('flashcards.system.words', { count: n });
	}

	async function add(): Promise<void> {
		if (deck === null || deck === undefined || items === null || workspaceId === null) return;
		busy = true;
		result = '';
		error = '';
		retryable = true;
		const retrying = skippedBefore;
		progress = null;
		let deckRows = 0;
		try {
			// Planned from the stored rows right now, so a retry adds only the rest.
			const raw = await loadRawStudyData(session.study, workspaceId);
			const id = ownedLevelDeckId(deck.packId, deck.level);
			let target: { id: string; name: string; source?: { type: 'level'; packId: string; level: string } };
			if (targetChoice === 'new') {
				// An existing copy keeps the name the learner gave it.
				target = {
					id,
					name: raw.decks.find((d) => d.id === id)?.name ?? newName,
					source: { type: 'level', packId: deck.packId, level: deck.level }
				};
			} else if (targetChoice === GENERAL_DECK_ID) {
				target = { id: GENERAL_DECK_ID, name: t('flashcards.deck.general') };
			} else {
				const chosen = raw.decks.find((d) => d.id === targetChoice);
				if (chosen === undefined) {
					// Another tab deleted it: never write a deck row named only by an id.
					error = t('flashcards.system.targetRemoved');
					targetChoice = 'new';
					retryable = false;
					return;
				}
				target = { id: chosen.id, name: chosen.name };
			}
			const plan = planAddToDeck({
				items: items.map((e) => ({
					entryId: e.id,
					written: e.written,
					...(deck?.unit === 'character' ? { entryKind: 'character' as const } : {})
				})),
				target,
				existingDeck: raw.decks.find((d) => d.id === target.id) ?? null,
				rawCards: raw.cards,
				unreadable: raw.unreadable,
				now: new Date()
			});
			const rows = addPlanRows(plan, raw);
			if (rows.length === 0) {
				result = t('flashcards.system.nothingNew', { name: target.name });
				return;
			}
			deckRows = plan.deck === null ? 0 : 1;
			const total = plan.writes.length;
			progress = { done: 0, total };
			await pushStudy(session.study, workspaceId, rows, {
				onProgress: (done) => (progress = { done: Math.max(0, done - deckRows), total })
			});
			result = t('flashcards.system.added', { items: words(plan.created + plan.joined), name: target.name });
			skippedBefore = false;
		} catch (err) {
			if (err instanceof PartialPushError) {
				if (err.skipped > 0) {
					skippedBefore = true;
					retryable = !retrying;
					error = retrying ? t('flashcards.system.serverNewer', { count: err.skipped }) : err.text;
				} else {
					skippedBefore = false;
					error = t('flashcards.system.addedPartial', { count: Math.max(0, err.done - deckRows) });
				}
			} else {
				skippedBefore = false;
				error = errorText(err, t('flashcards.system.addFailed'));
			}
		} finally {
			busy = false;
			progress = null;
			void store.load(workspaceId, true);
		}
	}
</script>

{#snippet itemRow(item: EntryBase, value?: string)}
	{@const reading = roman.text(readingBeside(item.written, item.readings), workspace?.language ?? '')}
	<li>
		<Row
			href={`/entry/${item.id}`}
			label={item.written}
			lang={studyLang(workspace?.language)}
			sub={reading || undefined}
			{value}
		/>
	</li>
{/snippet}

{#if loadError}
	<StateNote kind="error" level={1} text={loadError} />
{:else if deck === undefined || store.status === 'loading'}
	<PageHead title={t('flashcards.list.ready')} back={flashcardsHref({ view: 'ready' })} />
	<Skeleton count={6} />
{:else if deck === null}
	<StateNote
		kind="not-found"
		level={1}
		text={t('flashcards.deck.notFound')}
		action={{ label: t('flashcards.deck.backToDecks'), href: flashcardsHref({ view: 'list' }) }}
	/>
{:else}
	<PageHead
		title={newName}
		big
		back={flashcardsHref({ view: 'ready' })}
		backLabel={t('flashcards.list.ready')}
		sub={items === null
			? undefined
			: `${words(items.length)} · ${t('flashcards.system.inYourDecks', { count: formatNumber(ownedCount) })} · ${t('flashcards.system.notYetCount', { count: formatNumber(items.length - ownedCount) })}`}
	/>
	<p class="hint">
		{deck.unit === 'character' ? t('flashcards.system.introCharacters') : t('flashcards.system.introWords')}
	</p>
	{#if items === null}
		<Skeleton count={6} label={t('flashcards.system.loadingItems')} />
	{:else}
		<ProgressLine
			label={t('flashcards.system.inYourDecks', { count: formatNumber(ownedCount) })}
			value={ownedCount}
			max={Math.max(1, items.length)}
			text={`${formatNumber(ownedCount)} / ${formatNumber(items.length)}`}
		/>
		<div class="actions">
			<Select
				label={t('flashcards.system.addTo')}
				bind:value={targetChoice}
				disabled={busy}
				options={[
					{
						value: 'new',
						label:
							existingCopy === null
								? t('flashcards.system.newDeck', { name: newName })
								: t('flashcards.system.existingCopy', { name: existingCopy.name })
					},
					{ value: GENERAL_DECK_ID, label: t('flashcards.deck.general') },
					...(data?.decks ?? []).map((d) => ({ value: d.id, label: d.name }))
				]}
			/>
			<!-- All of it in the decks: adding is no longer the next step (it still copies into another deck), studying is. -->
			<Button variant={allAdded ? 'secondary' : 'primary'} wide disabled={busy} onclick={add}>
				{missing.length > 0
					? t('flashcards.system.addCount', { count: missing.length })
					: t('flashcards.system.addToMine')}
			</Button>
			<Button variant={allAdded ? 'primary' : 'secondary'} wide onclick={study}>
				{t('flashcards.system.studyLevel')}
			</Button>
		</div>
		{#if allAdded && !result}
			<p class="done" data-testid="level-all-added">{t('flashcards.system.allAdded')}</p>
		{/if}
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
			{#if retryable}
				<Button variant="plain" disabled={busy} onclick={add}>{t('flashcards.deck.tryAgain')}</Button>
			{/if}
		{/if}
		{#if missing.length > 0}
			<section aria-labelledby="level-missing">
				<SectionHeading id="level-missing" text={t('flashcards.system.notYet')} />
				<ul class="items">
					{#each missing as item (item.id)}{@render itemRow(item)}{/each}
				</ul>
			</section>
		{/if}
		{#if owned.length > 0}
			<section aria-labelledby="level-owned">
				<SectionHeading id="level-owned" text={t('flashcards.system.inYourDecksTitle')} />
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

	.done {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}

	.error {
		color: var(--readable-bad);
	}
</style>
