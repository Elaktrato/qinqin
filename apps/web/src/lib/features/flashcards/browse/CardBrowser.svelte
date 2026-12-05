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
	import { errorText } from '#lib/api/apiErrors.ts';
	import { loadEntryBases } from '#lib/api/entryBases.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { onContextStale } from '#lib/studycore/currentContext.ts';
	import { CARD_KINDS, GENERAL_DECK_ID } from '#lib/studycore/types.ts';
	import { normalizeTag } from '#lib/studycore/tags.ts';
	import { keyedData } from '#lib/sync/keyed.ts';
	import { Button, Dialog, Field, Select, Sheet } from '#lib/ui/index.ts';
	import { bulkCards, bulkRestore, type BulkChange } from '../commands/bulk';
	import { catchUpLeeches } from '../commands/leeches';
	import { LEECHES_QUERY } from '../session/leechStep';
	import { PartialCardsError } from '../commands/cards';
	import { UNDO_MS } from '../decks/cardActions';
	import { createDecksData } from '../decks/decksData.svelte';
	import { flashcardsHref } from '../route';
	import { buriedNow } from '../session/siblings';
	import BrowseList from './BrowseList.svelte';
	import CardPanel from './CardPanel.svelte';
	import ExportDialog from './ExportDialog.svelte';
	import FilterPanel from './FilterPanel.svelte';
	import { buildRows, cardFacts, rowBaseOf, type BrowseRow, type RowBase } from './browseRows';
	import { cardHistory } from './cardHistory';
	import { cramSelection } from './cram';
	import { searchTextAfter } from './searchText';
	import { saveConfig } from '../session/session';
	import { here } from '#lib/routing/here.ts';
	import { doneText } from './browseView';
	import { activeFilters, filterRows, parseQuery, rowState, writeQuery, type BrowseQuery, type QueryEnv, type SortKey } from './query';
	import {
		CARD_FILTERS_KEY,
		newFilterId,
		parseSavedFilters,
		savedFiltersData,
		withSavedFilter,
		withoutSavedFilter,
		type SavedFilter
	} from './savedFilters';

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
	let bases = $state.raw<Map<number, RowBase>>(new Map());
	let basesFailed = $state(false);
	let basesSeq = 0;
	const entryIds = $derived.by(() => {
		if (data === null) return [] as number[];
		return [...new Set(data.cards.map((card) => card.entryId))];
	});
	const BASES_STEP = 2000;
	async function loadBases(ids: number[]): Promise<void> {
		const mine = ++basesSeq;
		basesFailed = false;
		try {
			for (let i = 0; i < ids.length; i += BASES_STEP) {
				const got = await loadEntryBases(session.caches.entryBases, ids.slice(i, i + BASES_STEP));
				if (mine !== basesSeq) return;
				const next = new Map(untrack(() => bases));
				for (const [id, base] of got) next.set(id, rowBaseOf(base));
				bases = next;
			}
		} catch {
			if (mine === basesSeq) basesFailed = true;
		}
	}
	$effect(() => {
		const ids = entryIds;
		untrack(() => void loadBases(ids));
	});
	const basesMissing = $derived(entryIds.filter((id) => !bases.has(id)).length);

	// ---- rows and the query -----------------------------------------------------------------------
	const facts = $derived(data === null ? new Map() : cardFacts(data.reviews));
	const buried = $derived(
		data === null ? new Set<string>() : buriedNow({ cards: data.cards, reviews: data.reviews, now: data.now, studyDay: data.ctx.day }).cardIds
	);
	const rows = $derived(data === null ? [] : buildRows({ cards: data.cards, facts, index: data.index, bases, buried }));

	const deckList = $derived(
		data === null ? [] : [{ id: GENERAL_DECK_ID, name: t('flashcards.deck.general') }, ...data.decks.map((d) => ({ id: d.id, name: d.name }))]
	);
	const deckNames = $derived(new Map(deckList.map((d) => [d.id, d.name])));
	const deckName = (id: string): string => deckNames.get(id) ?? id;

	const query = $derived(parseQuery(page.url.searchParams));
	const openId = $derived(page.url.searchParams.get('card'));
	const env = $derived<QueryEnv | null>(
		data === null
			? null
			: {
					now: data.now.getTime(),
					today: data.ctx.day.dayOf(data.now.getTime()),
					dayOf: (ms: number) => data.ctx.day.dayOf(ms),
					vacationToday: data.ctx.vacationToday,
					deckName
				}
	);
	const filtered = $derived(env === null ? [] : filterRows(rows, query, env));
	const showReading = $derived(rows.some((row) => row.reading !== null && roman.text(row.reading, language) !== ''));
	const kinds = $derived(CARD_KINDS.filter((k) => data?.cards.some((c) => c.kind === k)));
	const levels = $derived([...new Set(rows.flatMap((r) => r.levels))].sort());
	const tags = $derived.by(() => {
		const out = new Map<string, string>();
		for (const card of data?.cards ?? []) for (const tag of card.tags ?? []) if (!out.has(tag.toLowerCase())) out.set(tag.toLowerCase(), tag);
		return [...out.values()].sort((a, b) => a.toLowerCase().localeCompare(b.toLowerCase()));
	});

	function hrefOf(q: BrowseQuery, card: string | null): string {
		const params = new URLSearchParams(writeQuery(q));
		if (card !== null) params.set('card', card);
		const s = params.toString();
		return `${flashcardsHref({ view: 'cards' })}${s === '' ? '' : `?${s}`}`;
	}

	function setQuery(next: BrowseQuery): void {
		sentQ = next.q;
		void goto(hrefOf(next, openId), { replaceState: true, keepFocus: true, noScroll: true });
	}

	// The search field: the address follows after a short pause.
	let text = $state(untrack(() => parseQuery(page.url.searchParams).q));
	// The text this page last wrote to the address: anything else came from Back, Forward or a saved filter.
	let sentQ = untrack(() => parseQuery(page.url.searchParams).q);
	let searchTimer: ReturnType<typeof setTimeout> | undefined;
	function onSearch(value: string): void {
		text = value;
		clearTimeout(searchTimer);
		searchTimer = setTimeout(() => setQuery({ ...query, q: value }), 200);
	}
	$effect(() => {
		const urlQ = query.q;
		untrack(() => {
			const next = searchTextAfter(urlQ, sentQ, text);
			if (next !== text) {
				clearTimeout(searchTimer);
				text = next;
			}
			sentQ = urlQ;
		});
	});

	function sortBy(key: SortKey): void {
		setQuery({ ...query, sort: key, dir: query.sort === key && query.dir === 'asc' ? 'desc' : 'asc' });
	}

	// ---- the card panel ---------------------------------------------------------------------------
	let pushedCard = false;
	const openRow = $derived(openId === null ? null : (rows.find((row) => row.card.id === openId) ?? null));
	const history = $derived(openRow === null || data === null ? [] : cardHistory(openRow.card.id, data.reviews, data.weights, data.ctx.clock));
	let panelOpen = $state(false);
	$effect(() => {
		panelOpen = openRow !== null;
	});

	function openCard(row: BrowseRow): void {
		pushedCard = true;
		void goto(hrefOf(query, row.card.id), { keepFocus: true, noScroll: true });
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
			void goto(hrefOf(query, null), { replaceState: true, keepFocus: true, noScroll: true });
		}
	}

	// ---- selection --------------------------------------------------------------------------------
	let selecting = $state(false);
	let selected = $state.raw<Set<string>>(new Set());
	let anchor: number | null = null;
	const chosen = $derived(filtered.filter((row) => selected.has(row.card.id)).map((row) => row.card.id));
	const allChosen = $derived(filtered.length > 0 && chosen.length === filtered.length);

	function toggle(row: BrowseRow, index: number, range: boolean): void {
		const next = new Set(selected);
		if (range && anchor !== null) {
			const [from, to] = anchor < index ? [anchor, index] : [index, anchor];
			for (const r of filtered.slice(from, to + 1)) next.add(r.card.id);
		} else if (next.has(row.card.id)) next.delete(row.card.id);
		else next.add(row.card.id);
		anchor = index;
		selected = next;
	}

	function longPress(row: BrowseRow, index: number): void {
		selecting = true;
		anchor = index;
		selected = new Set([...selected, row.card.id]);
	}

	function toggleAll(): void {
		selected = allChosen ? new Set() : new Set(filtered.map((row) => row.card.id));
	}

	function endSelection(): void {
		selecting = false;
		selected = new Set();
		anchor = null;
	}

	// ---- bulk actions and the undo ----------------------------------------------------------------
	let busy = $state(false);
	let progress = $state<{ done: number; total: number } | null>(null);
	let error = $state('');
	let undo = $state<{ ws: number; rows: import('#lib/studycore/types.ts').StudyCard[]; revive: boolean; text: string } | null>(null);
	let undoTimer: ReturnType<typeof setTimeout> | undefined;
	let undoPaused = false;

	function armUndo(): void {
		clearTimeout(undoTimer);
		if (!undoPaused) undoTimer = setTimeout(() => (undo = null), UNDO_MS);
	}

	async function run(change: BulkChange, ids: readonly string[]): Promise<void> {
		const ws = data?.workspaceId ?? null;
		if (ws === null || ids.length === 0 || busy) return;
		busy = true;
		error = '';
		undo = null;
		clearTimeout(undoTimer);
		const asked = new Set(ids);
		const target = change.type === 'move' ? deckName(change.deckId) : '';
		try {
			const before = await bulkCards(session.study, ws, ids, change, { onProgress: (done, total) => (progress = { done, total }) });
			const count = before.filter((row) => asked.has(row.id)).length || before.length;
			if (before.length > 0) {
				undo = { ws, rows: before, revive: change.type === 'delete', text: doneText(change, count, target) };
				armUndo();
			}
			if (change.type === 'delete') selected = new Set([...selected].filter((id) => !asked.has(id)));
		} catch (err) {
			error = errorText(err, t('flashcards.browse.failed'));
			if (err instanceof PartialCardsError && err.rows.length > 0) {
				undo = { ws, rows: err.rows, revive: change.type === 'delete', text: doneText(change, err.rows.length, target) };
				armUndo();
			}
		} finally {
			busy = false;
			progress = null;
			await store.load(ws, true);
		}
	}

	async function undoLast(): Promise<void> {
		const slot = undo;
		if (slot === null || busy) return;
		undo = null;
		clearTimeout(undoTimer);
		busy = true;
		try {
			await bulkRestore(session.study, slot.ws, slot.rows, { revive: slot.revive, onProgress: (done, total) => (progress = { done, total }) });
		} catch (err) {
			error = errorText(err, t('study.store.undoFailed'));
		} finally {
			busy = false;
			progress = null;
			await store.load(slot.ws, true);
		}
	}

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
	const exportRows = $derived(chosen.length > 0 ? filtered.filter((row) => selected.has(row.card.id)) : filtered);
	function openExport(): void {
		exportStarted = false;
		exportOpen = true;
	}

	// The dialogs of the bulk bar.
	let dialog = $state<DialogKind | null>(null);
	let dialogOpen = $state(false);
	let moveTarget = $state('');
	let tagInput = $state('');
	let tagError = $state('');
	let saveName = $state('');
	let saveError = $state('');

	function openDialog(kind: NonNullable<typeof dialog>): void {
		dialog = kind;
		tagError = '';
		saveError = '';
		if (kind === 'tag' || kind === 'untag') tagInput = '';
		if (kind === 'move') moveTarget = '';
		if (kind === 'save') saveName = currentSaved?.name ?? '';
		dialogOpen = true;
	}

	type DialogKind = 'move' | 'tag' | 'untag' | 'reset' | 'delete' | 'save';

	function dialogTitle(kind: DialogKind, count: number): string {
		switch (kind) {
			case 'move':
				return t('flashcards.browse.move.title', { count });
			case 'tag':
				return t('flashcards.browse.tag.addTitle', { count });
			case 'untag':
				return t('flashcards.browse.tag.removeTitle', { count });
			case 'reset':
				return t('flashcards.browse.reset.title');
			case 'delete':
				return t('flashcards.browse.delete.title', { count });
			case 'save':
				return t('flashcards.browse.saved.saveTitle');
		}
	}

	function dialogConfirm(kind: DialogKind, count: number): string {
		switch (kind) {
			case 'move':
				return t('flashcards.browse.move.confirm');
			case 'tag':
				return t('flashcards.browse.tag.add');
			case 'untag':
				return t('flashcards.browse.tag.remove');
			case 'reset':
				return t('flashcards.browse.reset.confirm', { count });
			case 'delete':
				return t('flashcards.browse.delete.confirm', { count });
			case 'save':
				return t('common.action.save');
		}
	}

	function closeDialog(): void {
		dialogOpen = false;
		dialog = null;
	}

	const chosenTags = $derived.by(() => {
		const ids = new Set(chosen);
		const out = new Map<string, string>();
		for (const row of filtered) if (ids.has(row.card.id)) for (const tag of row.card.tags ?? []) out.set(tag.toLowerCase(), tag);
		return [...out.values()].sort();
	});

	function confirmDialog(): void {
		const ids = [...chosen];
		switch (dialog) {
			case 'move':
				if (moveTarget === '') return;
				closeDialog();
				void run({ type: 'move', deckId: moveTarget }, ids);
				return;
			case 'tag':
			case 'untag':
				if (normalizeTag(tagInput) === null) {
					tagError = t('flashcards.browse.tag.invalid');
					return;
				}
				{
					const change: BulkChange = dialog === 'tag' ? { type: 'tag', tag: tagInput } : { type: 'untag', tag: tagInput };
					closeDialog();
					void run(change, ids);
				}
				return;
			case 'reset':
				closeDialog();
				void run({ type: 'reset' }, ids);
				return;
			case 'delete':
				closeDialog();
				void run({ type: 'delete' }, ids);
				return;
			case 'save':
				void saveFilter();
				return;
		}
	}

	// ---- saved filters ----------------------------------------------------------------------------
	let saved = $state.raw<SavedFilter[]>([]);
	$effect(() => {
		const ws = workspaceId;
		saved = [];
		if (ws === null) return;
		keyedData(ws, api)
			.find(CARD_FILTERS_KEY)
			.then((value) => {
				if (ws === untrack(() => workspaceId)) saved = parseSavedFilters(value);
			})
			.catch(() => undefined);
	});
	const canonical = $derived(writeQuery(query));
	const currentSaved = $derived(saved.find((f) => f.query === canonical) ?? null);
	// The built-in Leeches view (#66): first in the list, not stored, never deleted.
	const LEECHES_ID = 'builtin:leeches';
	const selectedSaved = $derived(currentSaved?.id ?? (canonical === LEECHES_QUERY ? LEECHES_ID : ''));

	function applySaved(id: string): void {
		if (id === LEECHES_ID) {
			const next = parseQuery(LEECHES_QUERY);
			setQuery(next);
			text = next.q;
			return;
		}
		const filter = saved.find((f) => f.id === id);
		if (filter === undefined) return;
		const next = parseQuery(filter.query);
		setQuery(next);
		text = next.q;
	}

	async function storeSaved(next: SavedFilter[]): Promise<boolean> {
		const ws = workspaceId;
		if (ws === null) return false;
		try {
			await keyedData(ws, api).put(CARD_FILTERS_KEY, savedFiltersData(next));
			saved = next;
			return true;
		} catch (err) {
			saveError = errorText(err, t('flashcards.browse.saved.failed'));
			error = saveError;
			return false;
		}
	}

	async function saveFilter(): Promise<void> {
		const next = withSavedFilter(saved, saveName, canonical, newFilterId);
		if (next === 'empty') {
			saveError = t('flashcards.browse.saved.empty');
			return;
		}
		if (next === 'full') {
			saveError = t('flashcards.browse.saved.full');
			return;
		}
		if (await storeSaved(next)) closeDialog();
	}

	function deleteSaved(): void {
		if (currentSaved !== null) void storeSaved(withoutSavedFilter(saved, currentSaved.id));
	}

	onDestroy(() => {
		clearTimeout(searchTimer);
		clearTimeout(undoTimer);
	});

	const dayEnv = $derived(env === null ? { today: '', dayOf: (ms: number) => String(ms) } : { today: env.today, dayOf: env.dayOf });
	const filterCount = $derived(activeFilters(query));
	const n = (value: number): string => formatNumber(value);
</script>

<div class="browser">
	<p class="back"><a href={flashcardsHref({ view: 'list' })}>{t('flashcards.deck.back')}</a></p>
	<h1>{t('flashcards.browse.title')}</h1>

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
						value={text}
						oninput={(e) => onSearch(e.currentTarget.value)}
						placeholder={t('flashcards.browse.searchPlaceholder')}
					/>
				</div>
				{#if !wide}
					<Button onclick={() => (filtersOpen = true)}
						>{filterCount > 0 ? t('flashcards.browse.filtersCount', { count: filterCount }) : t('flashcards.browse.filters')}</Button
					>
				{/if}
			</div>

			<div class="saved">
				<Select
					label={t('flashcards.browse.saved.label')}
					value={selectedSaved}
					onchange={(e) => applySaved((e.currentTarget as HTMLSelectElement).value)}
					options={[
						{ value: '', label: saved.length === 0 ? t('flashcards.browse.saved.none') : t('flashcards.browse.saved.choose') },
						{ value: LEECHES_ID, label: t('flashcards.browse.saved.leeches') },
						...saved.map((f) => ({ value: f.id, label: f.name }))
					]}
				/>
				<Button onclick={() => openDialog('save')}>{t('flashcards.browse.saved.save')}</Button>
				{#if currentSaved !== null}
					<Button tone="danger" onclick={deleteSaved} aria-label={t('flashcards.browse.saved.deleteNamed', { name: currentSaved.name })}
						>{t('flashcards.browse.saved.delete')}</Button
					>
				{/if}
			</div>

			{#if wide}
				<details class="wide-filters" open>
					<summary>{filterCount > 0 ? t('flashcards.browse.filtersCount', { count: filterCount }) : t('flashcards.browse.filters')}</summary>
					<FilterPanel {query} decks={deckList} {kinds} {levels} {tags} {showReading} onchange={setQuery} />
				</details>
			{:else}
				<Sheet bind:open={filtersOpen} label={t('flashcards.browse.filters')}>
					<FilterPanel {query} decks={deckList} {kinds} {levels} {tags} {showReading} onchange={setQuery} />
				</Sheet>
			{/if}

			<p class="count" aria-live="polite">{t('flashcards.browse.count', { count: rows.length, shown: n(filtered.length) })}</p>
			{#if basesFailed}
				<p class="hint">{t('flashcards.browse.basesFailed')}</p>
			{:else if basesMissing > 0}
				<p class="hint" role="status">{t('flashcards.browse.basesLoading', { count: basesMissing })}</p>
			{/if}

			<div class="bar" role="group" aria-label={t('flashcards.browse.selection')}>
				<label class="check">
					<input type="checkbox" checked={allChosen} disabled={filtered.length === 0} onchange={toggleAll} />
					{t('flashcards.browse.selectAll', { count: filtered.length })}
				</label>
				{#if selecting || chosen.length > 0}
					<span>{t('flashcards.browse.selected', { count: chosen.length })}</span>
					<Button onclick={endSelection}>{t('flashcards.browse.endSelection')}</Button>
				{:else if !wide}
					<Button onclick={() => (selecting = true)}>{t('flashcards.browse.select')}</Button>
				{/if}
				<Button disabled={busy || exportRows.length === 0} onclick={openExport} data-export-open>{t('flashcards.browse.export.open')}</Button>
			</div>
			{#if !wide && !selecting}
				<p class="hint">{t('flashcards.browse.longPressHint')}</p>
			{/if}

			{#if chosen.length > 0}
				<div class="bar actions" role="group" aria-label={t('flashcards.browse.actions')}>
					<Button disabled={busy} onclick={() => openDialog('move')}>{t('flashcards.browse.bulk.move')}</Button>
					<Button disabled={busy} onclick={() => void run({ type: 'suspend' }, [...chosen])}>{t('entry.cards.suspend')}</Button>
					<Button disabled={busy} onclick={() => void run({ type: 'unsuspend' }, [...chosen])}>{t('entry.cards.unsuspend')}</Button>
					<Button disabled={busy} onclick={() => openDialog('reset')}>{t('flashcards.browse.bulk.reset')}</Button>
					<Button disabled={busy} onclick={() => openDialog('tag')}>{t('flashcards.browse.bulk.addTag')}</Button>
					<Button disabled={busy || chosenTags.length === 0} onclick={() => openDialog('untag')}>{t('flashcards.browse.bulk.removeTag')}</Button>
					<Button disabled={busy} onclick={cram}>{t('flashcards.browse.bulk.cram')}</Button>
					<Button tone="danger" disabled={busy} onclick={() => openDialog('delete')}>{t('flashcards.browse.bulk.delete')}</Button>
				</div>
			{/if}
			{#if progress !== null}
				<p role="status" class="hint">{t('flashcards.browse.working', { done: n(progress.done), total: n(progress.total) })}</p>
			{/if}
			{#if error}
				<p class="error" role="alert">{error}</p>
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
					{selecting}
					{selected}
					{language}
					{roman}
					{dayEnv}
					{deckName}
					sort={query.sort}
					dir={query.dir}
					{showReading}
					onsort={sortBy}
					onopen={openCard}
					ontoggle={toggle}
					onlongpress={longPress}
				/>
			{/if}
		{/if}

		{#if openRow !== null}
			<Dialog bind:open={panelOpen} title={openRow.written} onclose={closeCard}>
				<CardPanel
					row={openRow}
					{history}
					{language}
					{roman}
					{dayEnv}
					{deckName}
					{busy}
					cardState={rowState(openRow, env)}
					onsuspend={() => void run({ type: 'suspend' }, [openRow.card.id])}
					onunsuspend={() => void run({ type: 'unsuspend' }, [openRow.card.id])}
					onreset={() => void run({ type: 'reset' }, [openRow.card.id])}
					ontag={(tag) => void run({ type: 'tag', tag }, [openRow.card.id])}
					onuntag={(tag) => void run({ type: 'untag', tag }, [openRow.card.id])}
				/>
				{#snippet actions()}
					<Button onclick={closeCard}>{t('common.action.close')}</Button>
				{/snippet}
			</Dialog>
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

		{#if dialog !== null}
			<Dialog
				bind:open={dialogOpen}
				title={dialogTitle(dialog, chosen.length)}
				onclose={closeDialog}
			>
				<form
					id="browse-dialog"
					onsubmit={(e) => {
						e.preventDefault();
						confirmDialog();
					}}
				>
					{#if dialog === 'move'}
						<Select
							label={t('flashcards.browse.move.deck')}
							bind:value={moveTarget}
							options={[{ value: '', label: t('flashcards.deck.chooseDeck') }, ...deckList.map((d) => ({ value: d.id, label: d.name }))]}
						/>
					{:else if dialog === 'tag'}
						<Field label={t('flashcards.browse.tag.label')} bind:value={tagInput} hint={t('flashcards.browse.tag.hint')} error={tagError} autocomplete="off" />
					{:else if dialog === 'untag'}
						<Select
							label={t('flashcards.browse.tag.label')}
							bind:value={tagInput}
							error={tagError}
							options={[{ value: '', label: t('flashcards.browse.tag.choose') }, ...chosenTags.map((tag) => ({ value: tag, label: tag }))]}
						/>
					{:else if dialog === 'reset'}
						<p>{t('flashcards.browse.reset.text', { count: chosen.length })}</p>
					{:else if dialog === 'delete'}
						<p>{t('flashcards.browse.delete.text', { count: chosen.length })}</p>
					{:else if dialog === 'save'}
						<Field label={t('flashcards.browse.saved.name')} bind:value={saveName} error={saveError} autocomplete="off" maxlength={60} />
					{/if}
				</form>
				{#snippet actions()}
					<Button onclick={closeDialog}>{t('common.action.cancel')}</Button>
					<Button
						variant="primary"
						tone={dialog === 'delete' ? 'danger' : 'default'}
						type="submit"
						form="browse-dialog"
						disabled={(dialog === 'move' && moveTarget === '') || (dialog === 'untag' && tagInput === '')}
						>{dialogConfirm(dialog ?? 'save', chosen.length)}</Button
					>
				{/snippet}
			</Dialog>
		{/if}
	{/if}

	<div class="toast-region" role="status" aria-live="polite">
		{#if undo}
			<div
				class="toast"
				role="presentation"
				onpointerenter={() => {
					undoPaused = true;
					clearTimeout(undoTimer);
				}}
				onpointerleave={() => {
					undoPaused = false;
					armUndo();
				}}
				onfocusin={() => {
					undoPaused = true;
					clearTimeout(undoTimer);
				}}
				onfocusout={() => {
					undoPaused = false;
					armUndo();
				}}
			>
				<span>{undo.text}</span>
				<Button disabled={busy} onclick={() => void undoLast()}>{t('common.action.undo')}</Button>
			</div>
		{/if}
	</div>
</div>

<style>
	.browser {
		min-width: 0;
	}

	.back {
		margin: 0;
	}

	.toolbar,
	.saved,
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

	.saved :global(.field) {
		flex: 1 1 12rem;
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
		inset: auto 1rem calc(1rem + max(var(--bottom-bar-space, 0px), env(safe-area-inset-bottom, 0px))) 1rem;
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
		border: 1px solid var(--hair);
		border-radius: 0.5rem;
		background: var(--panel);
		color: var(--text);
		box-shadow: var(--shadow-float);
		max-width: 100%;
	}
</style>
