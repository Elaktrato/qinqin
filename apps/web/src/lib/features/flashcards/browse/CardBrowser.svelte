<script lang="ts">
	// The card browser (#305, /flashcards/cards): every card of the workspace
	// in one virtualised list, with search, filters, saved filters, bulk
	// actions (each undoable once from the toast) and a panel per card. The
	// filters live in the address (query.ts), `card=<id>` opens a card's panel
	// (Back closes it). Rows are built once per load and per arriving chunk of
	// entry bases (browseRows.ts); filtering and sorting 20,000 of them takes a
	// few milliseconds (timings: docs/superpowers/plans/2026-11-30-305-card-browser.md).
	import { onDestroy, untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '#lib/api/client.ts';
	import { loadEntryBases } from '#lib/api/entryBases.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { onContextStale } from '#lib/studycore/currentContext.ts';
	import { CARD_KINDS } from '#lib/studycore/types.ts';
	import { Button, Field, PageHead, Sheet } from '#lib/ui/index.ts';
	import { bulkCards, bulkRestore, type BulkChange } from '../commands/bulk';
	import { catchUpLeeches } from '../commands/leeches';
	import { createDecksData } from '../decks/decksData.svelte';
	import { flashcardsHref } from '../route';
	import { buriedNow } from '../session/siblings';
	import BrowseList from './BrowseList.svelte';
	import BulkDialog from './BulkDialog.svelte';
	import CardPanel from './CardPanel.svelte';
	import ExportDialog from './ExportDialog.svelte';
	import FilterPanel from './FilterPanel.svelte';
	import { BrowseBases } from './browseBases.svelte';
	import { buildRows, cardFacts, type BrowseRow } from './browseRows';
	import { BulkDialogState } from './bulkDialog.svelte';
	import { BulkRun } from './bulkRun.svelte';
	import { cardHistory } from './cardHistory';
	import { cramSelection } from './cram';
	import { SearchBox } from './searchBox.svelte';
	import { saveConfig } from '../session/session';
	import { here } from '#lib/routing/here.ts';
	import {
		browseHref,
		chosenTagsOf,
		dayEnvOf,
		deckChoices,
		distinctTags,
		queryEnv,
		type DialogKind
	} from './browseView';
	import { BrowseSelection } from './selection.svelte';
	import { choiceQuery, savedFilterChoices, selectedChoice } from './savedFilterChoices';
	import {
		activeFilters,
		filterRows,
		parseQuery,
		rowState,
		writeQuery,
		type BrowseQuery,
		type SortKey
	} from './query';
	import { newFilterId, withSavedFilter, withoutSavedFilter, type SavedFilter } from './savedFilters';
	import { SavedFiltersStore } from './savedFiltersStore.svelte';

	const session = useSession();
	const app = useApp();
	const roman = useRomanisation();
	const store = createDecksData(session);
	const workspaceId = $derived(session.workspaces.current?.id ?? null);
	const language = $derived(session.workspaces.current?.language ?? '');
	$effect(() => {
		void store.load(workspaceId);
	});
	// A new learner day (or zone) changes what is due.
	$effect(() => onContextStale(session.zone, () => void store.load(workspaceId)));

	const data = $derived(store.data);

	// ---- leeches (#66) ----------------------------------------------------------------------------
	// Once per workspace while the browser is open (and online), the leech rule acts on every card it is
	// due on (answers given offline, a lowered threshold), so the Leeches view is right without a session.
	const caughtUp = new Set<number>();
	$effect(() => {
		const snap = data;
		if (snap === null || caughtUp.has(snap.workspaceId) || !app.offline.online) return;
		caughtUp.add(snap.workspaceId);
		untrack(() => {
			catchUpLeeches(session.study, snap.workspaceId, snap)
				.then((marked) => {
					if (marked.length > 0 && snap.workspaceId === workspaceId) void store.load(snap.workspaceId);
				})
				.catch(() => undefined);
		});
	});

	// ---- layout -----------------------------------------------------------------------------------
	// The table from 64rem; a list of two-line rows below (one structure, BrowseList).
	let wide = $state(false);
	$effect(() => {
		if (typeof window.matchMedia !== 'function') return;
		const query = window.matchMedia('(min-width: 64rem)');
		wide = query.matches;
		const change = (): void => void (wide = query.matches);
		query.addEventListener('change', change);
		return () => query.removeEventListener('change', change);
	});
	let filtersOpen = $state(false);

	// ---- entry bases: readings, glosses, levels ---------------------------------------------------
	const basesLoad = new BrowseBases((ids) => loadEntryBases(session.caches.entryBases, ids));
	const bases = $derived(basesLoad.bases);
	const entryIds = $derived.by(() => {
		if (data === null) return [] as number[];
		return [...new Set(data.cards.map((card) => card.entryId))];
	});
	$effect(() => {
		const ids = entryIds;
		untrack(() => void basesLoad.load(ids));
	});
	const basesMissing = $derived(basesLoad.missing(entryIds));

	// ---- rows and the query -----------------------------------------------------------------------
	const facts = $derived(data === null ? new Map() : cardFacts(data.reviews));
	const buried = $derived(
		data === null
			? new Set<string>()
			: buriedNow({ cards: data.cards, reviews: data.reviews, now: data.now, studyDay: data.ctx.day }).cardIds
	);
	const rows = $derived(
		data === null ? [] : buildRows({ cards: data.cards, facts, index: data.index, bases, buried })
	);

	const deckList = $derived(data === null ? [] : deckChoices(data.decks));
	const deckNames = $derived(new Map(deckList.map((d) => [d.id, d.name])));
	const deckName = (id: string): string => deckNames.get(id) ?? id;

	const query = $derived(parseQuery(page.url.searchParams));
	const openId = $derived(page.url.searchParams.get('card'));
	const env = $derived(data === null ? null : queryEnv(data, deckName));
	const filtered = $derived(env === null ? [] : filterRows(rows, query, env));
	const showReading = $derived(rows.some((row) => row.reading !== null && roman.text(row.reading, language) !== ''));
	const kinds = $derived(CARD_KINDS.filter((k) => data?.cards.some((c) => c.kind === k)));
	const levels = $derived([...new Set(rows.flatMap((r) => r.levels))].sort());

	const tags = $derived(distinctTags(data?.cards ?? []));

	function setQuery(next: BrowseQuery): void {
		search.sent(next.q);
		void goto(browseHref(next, openId), { replace: true, reset: false });
	}

	// The search field: the address follows after a short pause.
	const search = new SearchBox(
		session.deps.timers,
		untrack(() => parseQuery(page.url.searchParams).q),
		(q) => setQuery({ ...query, q })
	);
	$effect(() => {
		const urlQ = query.q;
		untrack(() => search.follow(urlQ));
	});

	function sortBy(key: SortKey): void {
		setQuery({ ...query, sort: key, dir: query.sort === key && query.dir === 'asc' ? 'desc' : 'asc' });
	}

	// ---- the card panel ---------------------------------------------------------------------------
	let pushedCard = false;
	const openRow = $derived(openId === null ? null : (rows.find((row) => row.card.id === openId) ?? null));
	const history = $derived(
		openRow === null || data === null
			? []
			: cardHistory(openRow.card.id, data.reviews, data.weights, data.ctx.clock)
	);
	let panelOpen = $derived(openRow !== null);

	function openCard(row: BrowseRow): void {
		pushedCard = true;
		void goto(browseHref(query, row.card.id), { reset: false });
	}

	function closeCard(): void {
		// Back already closed it (the dialog reports its own close as it goes): nothing more to undo.
		if (page.url.searchParams.get('card') === null) {
			pushedCard = false;
			return;
		}
		if (pushedCard) {
			pushedCard = false;
			window.history.back();
		} else {
			void goto(browseHref(query, null), { replace: true, reset: false });
		}
	}

	// ---- selection --------------------------------------------------------------------------------
	const selection = new BrowseSelection();
	const chosen = $derived(filtered.filter((row) => selection.selected.has(row.card.id)).map((row) => row.card.id));
	const allChosen = $derived(filtered.length > 0 && chosen.length === filtered.length);
	const chosenTags = $derived(chosenTagsOf(filtered, chosen));

	// ---- bulk actions and the undo ----------------------------------------------------------------
	const bulk = new BulkRun({
		timers: session.deps.timers,
		bulk: (ws, ids, change, opts) => bulkCards(session.study, ws, ids, change, opts),
		restore: (ws, rows, opts) => bulkRestore(session.study, ws, rows, opts),
		reload: (ws) => store.load(ws, true),
		current: () => workspaceId,
		deckName: (id) => deckName(id),
		onDeleted: (ids) => selection.drop(ids)
	});
	$effect(() => {
		const ws = workspaceId;
		untrack(() => bulk.follow(ws));
	});
	const run = (change: BulkChange, ids: readonly string[]): Promise<void> =>
		bulk.run(data?.workspaceId ?? null, change, ids);

	/** Cram these cards (#303): a practice session over exactly the selection; Done comes back here. */
	function cram(): void {
		if (chosen.length === 0) return;
		saveConfig(cramSelection(chosen, here()));
		void goto('/study/session');
	}

	// ---- export (#141) ------------------------------------------------------------------------------
	// The selection, or every card the filters show; the server builds the file.
	let exportOpen = $state(false);
	let exportStarted = $state(false);
	const exportRows = $derived(
		chosen.length > 0 ? filtered.filter((row) => selection.selected.has(row.card.id)) : filtered
	);
	function openExport(): void {
		exportStarted = false;
		exportOpen = true;
	}

	// The dialogs of the bulk bar.
	const dialog = new BulkDialogState();
	const openDialog = (kind: DialogKind): void => dialog.show(kind, currentSaved?.name ?? null);

	function confirmDialog(): void {
		const ids = [...chosen];
		const action = dialog.confirm();
		if (action === 'save') void saveFilter();
		else if (action !== null) void run(action, ids);
	}

	// ---- saved filters ----------------------------------------------------------------------------
	const saved = new SavedFiltersStore(api, () => workspaceId);
	$effect(() => saved.load(workspaceId));
	const canonical = $derived(writeQuery(query));
	const currentSaved = $derived(saved.list.find((f) => f.query === canonical) ?? null);
	const selectedSaved = $derived(selectedChoice(currentSaved, canonical));
	// The saved filters to choose from in the filters: the built-in leeches first.
	const savedChoices = $derived(savedFilterChoices(saved.list));

	function applySaved(id: string): void {
		const next = choiceQuery(id, saved.list);
		if (next === null) return;
		setQuery(next);
		search.set(next.q);
	}

	async function storeSaved(next: SavedFilter[]): Promise<boolean> {
		const result = await saved.store(workspaceId, next);
		if (typeof result === 'object') {
			dialog.saveError = result.error;
			bulk.error = result.error;
		}
		return result === 'stored';
	}

	async function saveFilter(): Promise<void> {
		const next = withSavedFilter(saved.list, dialog.saveName, canonical, newFilterId);
		if (next === 'empty') {
			dialog.saveError = t('flashcards.browse.saved.empty');
			return;
		}
		if (next === 'full') {
			dialog.saveError = t('flashcards.browse.saved.full');
			return;
		}
		if (await storeSaved(next)) dialog.close();
	}

	function deleteSaved(): void {
		if (currentSaved !== null) void storeSaved(withoutSavedFilter(saved.list, currentSaved.id));
	}

	onDestroy(() => {
		search.dispose();
		bulk.dispose();
	});

	const dayEnv = $derived(dayEnvOf(env));
	const filterCount = $derived(activeFilters(query));
	const n = (value: number): string => formatNumber(value);
</script>

<div class="browser">
	<!-- The screen head (#369): the back chevron to Decks and the title, as every Study page. -->
	<PageHead
		title={t('flashcards.browse.title')}
		back={flashcardsHref({ view: 'list' })}
		backLabel={t('flashcards.deck.back')}
	/>

	{#if store.status === 'loading'}
		<p role="status">{t('flashcards.browse.loading')}</p>
	{:else if store.status === 'no-workspace'}
		<p role="status">{t('flashcards.deck.noWorkspace')}</p>
	{:else if store.status === 'error'}
		<p role="alert">{store.error}</p>
		<Button onclick={() => void store.load(workspaceId, true)}>{t('flashcards.deck.tryAgain')}</Button>
	{:else if data !== null && env !== null}
		{#if rows.length === 0}
			<p class="hint">{t('flashcards.browse.empty')}</p>
		{:else}
			<div class="toolbar">
				<div class="search">
					<Field
						label={t('flashcards.browse.search')}
						type="search"
						value={search.text}
						oninput={(e) => search.input(e.currentTarget.value)}
						placeholder={t('flashcards.browse.searchPlaceholder')}
					/>
				</div>
				{#if !wide}
					<Button onclick={() => (filtersOpen = true)}>
						{filterCount > 0
							? t('flashcards.browse.filtersCount', { count: filterCount })
							: t('flashcards.browse.filters')}
					</Button>
				{/if}
			</div>

			{#if wide}
				<details class="wide-filters" open>
					<summary>
						{filterCount > 0
							? t('flashcards.browse.filtersCount', { count: filterCount })
							: t('flashcards.browse.filters')}
					</summary>
					<FilterPanel
						{query}
						decks={deckList}
						{kinds}
						{levels}
						{tags}
						{showReading}
						onchange={setQuery}
						saved={savedChoices}
						{selectedSaved}
						savedName={currentSaved?.name ?? null}
						onapplysaved={applySaved}
						onsave={() => openDialog('save')}
						ondeletesaved={deleteSaved}
						count={filtered.length}
					/>
				</details>
			{:else}
				<Sheet
					bind:open={filtersOpen}
					label={t('flashcards.browse.filters')}
					title={t('flashcards.browse.filters')}
				>
					<FilterPanel
						{query}
						decks={deckList}
						{kinds}
						{levels}
						{tags}
						{showReading}
						onchange={setQuery}
						saved={savedChoices}
						{selectedSaved}
						savedName={currentSaved?.name ?? null}
						onapplysaved={applySaved}
						onsave={() => {
							filtersOpen = false;
							openDialog('save');
						}}
						ondeletesaved={deleteSaved}
						count={filtered.length}
						onshow={() => (filtersOpen = false)}
					/>
				</Sheet>
			{/if}

			<p class="count" aria-live="polite">
				{t('flashcards.browse.count', { count: rows.length, shown: n(filtered.length) })}
			</p>
			{#if basesLoad.failed}
				<p class="hint">{t('flashcards.browse.basesFailed')}</p>
			{:else if basesMissing > 0}
				<p class="hint" role="status">{t('flashcards.browse.basesLoading', { count: basesMissing })}</p>
			{/if}

			<div class="bar" role="group" aria-label={t('flashcards.browse.selection')}>
				<label class="check">
					<input
						type="checkbox"
						checked={allChosen}
						disabled={filtered.length === 0}
						onchange={() => selection.toggleAll(filtered, allChosen)}
					/>
					{t('flashcards.browse.selectAll', { count: filtered.length })}
				</label>
				{#if selection.selecting || chosen.length > 0}
					<span>{t('flashcards.browse.selected', { count: chosen.length })}</span>
					<Button onclick={() => selection.end()}>{t('flashcards.browse.endSelection')}</Button>
				{:else if !wide}
					<Button onclick={() => (selection.selecting = true)}>{t('flashcards.browse.select')}</Button>
				{/if}
				<Button disabled={bulk.busy || exportRows.length === 0} onclick={openExport} data-export-open>
					{t('flashcards.browse.export.open')}
				</Button>
			</div>
			{#if !wide && !selection.selecting}
				<p class="hint">{t('flashcards.browse.longPressHint')}</p>
			{/if}

			{#if chosen.length > 0}
				<div class="bar actions" role="group" aria-label={t('flashcards.browse.actions')}>
					<Button disabled={bulk.busy} onclick={() => openDialog('move')}>
						{t('flashcards.browse.bulk.move')}
					</Button>
					<Button disabled={bulk.busy} onclick={() => void run({ type: 'suspend' }, [...chosen])}>
						{t('entry.cards.suspend')}
					</Button>
					<Button disabled={bulk.busy} onclick={() => void run({ type: 'unsuspend' }, [...chosen])}>
						{t('entry.cards.unsuspend')}
					</Button>
					<Button disabled={bulk.busy} onclick={() => openDialog('reset')}>
						{t('flashcards.browse.bulk.reset')}
					</Button>
					<Button disabled={bulk.busy} onclick={() => openDialog('tag')}>
						{t('flashcards.browse.bulk.addTag')}
					</Button>
					<Button disabled={bulk.busy || chosenTags.length === 0} onclick={() => openDialog('untag')}>
						{t('flashcards.browse.bulk.removeTag')}
					</Button>
					<Button disabled={bulk.busy} onclick={cram}>{t('flashcards.browse.bulk.cram')}</Button>
					<Button tone="danger" disabled={bulk.busy} onclick={() => openDialog('delete')}>
						{t('flashcards.browse.bulk.delete')}
					</Button>
				</div>
			{/if}
			{#if bulk.progress !== null}
				<p role="status" class="hint">
					{t('flashcards.browse.working', { done: n(bulk.progress.done), total: n(bulk.progress.total) })}
				</p>
			{/if}
			{#if bulk.error}
				<p class="error" role="alert">{bulk.error}</p>
			{/if}
			{#if exportStarted}
				<p class="hint" role="status">{t('flashcards.browse.export.started')}</p>
			{/if}

			{#if filtered.length === 0}
				<p class="hint">{t('flashcards.browse.noMatch')}</p>
			{:else}
				<BrowseList
					rows={filtered}
					{wide}
					selecting={selection.selecting}
					selected={selection.selected}
					{language}
					{roman}
					{dayEnv}
					{deckName}
					sort={query.sort}
					dir={query.dir}
					{showReading}
					onsort={sortBy}
					onopen={openCard}
					ontoggle={(row, index, range) => selection.toggle(filtered, row, index, range)}
					onlongpress={(row, index) => selection.longPress(row, index)}
				/>
			{/if}
		{/if}

		{#if openRow !== null}
			<Sheet bind:open={panelOpen} label={openRow.written} onclose={closeCard}>
				<CardPanel
					row={openRow}
					{history}
					{language}
					{roman}
					{dayEnv}
					{deckName}
					busy={bulk.busy}
					cardState={rowState(openRow, env)}
					onsuspend={() => void run({ type: 'suspend' }, [openRow.card.id])}
					onunsuspend={() => void run({ type: 'unsuspend' }, [openRow.card.id])}
					onreset={() => void run({ type: 'reset' }, [openRow.card.id])}
					ontag={(tag) => void run({ type: 'tag', tag }, [openRow.card.id])}
					onuntag={(tag) => void run({ type: 'untag', tag }, [openRow.card.id])}
					workspaceId={data.workspaceId}
					onrescue={(change) => void run(change, [openRow.card.id])}
				/>
			</Sheet>
		{/if}

		{#if exportOpen && data !== null}
			<ExportDialog
				bind:open={exportOpen}
				rows={exportRows}
				workspaceId={data.workspaceId}
				generalDeck={t('flashcards.deck.general')}
				onstarted={() => (exportStarted = true)}
			/>
		{/if}

		<BulkDialog {dialog} count={chosen.length} decks={deckList} {chosenTags} onconfirm={confirmDialog} />
	{/if}

	<div class="toast-region" role="status" aria-live="polite">
		{#if bulk.undo}
			<div
				class="toast"
				role="presentation"
				onpointerenter={() => bulk.pause()}
				onpointerleave={() => bulk.resume()}
				onfocusin={() => bulk.pause()}
				onfocusout={() => bulk.resume()}
			>
				<span>{bulk.undo.text}</span>
				<Button disabled={bulk.busy} onclick={() => void bulk.undoLast()}>{t('common.action.undo')}</Button>
			</div>
		{/if}
	</div>
</div>

<style>
	.browser {
		min-width: 0;
	}

	.toolbar,
	.bar {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: 0.5rem 1rem;
		margin: 0.5rem 0;
	}

	.search {
		flex: 1 1 14rem;
		min-width: 0;
	}

	.bar {
		align-items: center;
	}

	.check {
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
		min-height: 2.75rem;
	}

	.check input {
		width: 1.25rem;
		height: 1.25rem;
	}

	.wide-filters {
		margin: 0.5rem 0;
	}

	.wide-filters summary {
		cursor: pointer;
		font-weight: 600;
		padding: 0.4rem 0;
	}

	.count,
	.hint {
		margin: 0.25rem 0;
		font-size: 0.85rem;
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
		font-weight: 600;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}

	.toast-region {
		position: fixed;
		inset: auto 1rem calc(1rem + max(var(--bottom-bar-space, 0px), var(--safe-bottom))) 1rem;
		z-index: var(--layer-float);
		display: flex;
		justify-content: center;
		pointer-events: none;
	}

	.toast {
		pointer-events: auto;
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem 1rem;
		align-items: center;
		padding: 0.5rem 1rem;
		border: 1px solid var(--float-edge);
		border-radius: 0.5rem;
		background: var(--panel);
		color: var(--text);
		box-shadow: var(--shadow-float);
		max-width: 100%;
	}
</style>
