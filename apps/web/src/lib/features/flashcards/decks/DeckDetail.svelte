<script lang="ts">
	// One deck (#360, DeckMine and DeckSelect boards): the deck's name large with its numbers, the icon actions (share,
	// export, settings) and Select, Study this deck as the one primary, a search, the tabs All / Due / New / Suspended
	// over the deck's words (kind and order in a filters sheet), word rows that open the word's cards (WordCards). In
	// select mode the rows take checkboxes and the action bar moves, suspends or deletes them. The deck's numbers, the
	// card browser link, and Rename and Delete deck (a confirm sheet) close the page.
	import { withStudy } from '#lib/studycore/data.ts';
	import { readingBeside } from '#lib/entry/displayForm.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { goto } from '$app/navigation';
	import { onDestroy, tick, untrack } from 'svelte';
	import { loadEntryBases } from '#lib/api/entryBases.ts';
	import type { EntryBase } from '#lib/api/types.ts';
	import type { Deck } from '#lib/studycore/types.ts';
	import { createCardActions, type CardActionsState } from './cardActions';
	import { saveConfig } from '../session/session';
	import { here } from '#lib/routing/here.ts';
	import {
		deleteCards,
		dropSiblingCards,
		moveCards,
		restoreCards,
		skipKind,
		suspendCards,
		unskipKind,
		unsuspendCards
	} from '../commands/cards';
	import { isSuspended } from '#lib/studycore/suspend.ts';
	import { CARD_KINDS, type StudyCardKind, GENERAL_DECK_ID } from '#lib/studycore/types.ts';
	import { studyLang, wordReadingLang } from '#lib/i18n/lang.ts';
	import { flashcardsHref } from '../route';
	import {
		PAGE_SIZE,
		deckRows,
		filterRows,
		rowDue,
		visibleCount,
		type DeckRow,
		type RowQuery
	} from './deckRows';
	import { copiedFrom } from './systemDecks';
	import { deckNumbers } from './deckStats';
	import { createDecksData } from './decksData.svelte';
	import { onContextStale } from '#lib/studycore/currentContext.ts';
	import { deckLeftText } from '../session/limitsText';
	import { limitsLeftToday } from './DeckLimitsSlot';
	import { deckSessionConfig, loadedSetup, sessionKinds } from './studyStart';
	import { ActionBar, Button, ConfirmSheet, Field, IconButton, PageHead, RadioList, Row, SearchField, Select, Sheet, Skeleton, StageMark, StateNote, Tabs } from '#lib/ui/index.ts';
	import { formatRelativeFrom } from '#lib/i18n/format.ts';
	import { deleteDeck, renameDeck } from '../commands/decks';
	import { errorText } from '#lib/api/apiErrors.ts';
	import DeckStatsPanel from './DeckStatsPanel.svelte';
	import ExportDialog from '../browse/ExportDialog.svelte';
	import { buildRows, cardFacts, rowBaseOf } from '../browse/browseRows';
	import { buriedNow } from '../session/siblings';
	import { useSession } from '#lib/context/context.ts';
	import PublishDeckDialog from '../shared/PublishDeckDialog.svelte';
	const session = useSession();
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	const roman = useRomanisation();

	let { deckId }: { deckId: string } = $props();

	// Sharing (#142): a deck of the learner's own, when their groups allow publishing.
	let publishing = $state(false);
	const canPublish = $derived(deckId !== GENERAL_DECK_ID && session.permissions.can('publishDecks'));

	const store = createDecksData(session);
	const workspaceId = $derived(session.workspaces.current?.id ?? null);
	$effect(() => {
		void store.load(workspaceId);
	});
	// A new learner day (or zone) changes what is due and on vacation.
	$effect(() => onContextStale(session.zone, () => void store.load(workspaceId)));

	const KIND_KEYS: Record<StudyCardKind, MessageKey> = {
		vocab: 'study.cardType.vocab',
		sentence: 'study.cardType.sentence',
		writing: 'study.cardType.writing',
		tone: 'study.cardType.tone',
		reverse: 'study.cardType.reverse',
		cloze: 'study.cardType.cloze',
		read: 'study.cardType.read',
		listening: 'study.cardType.listening',
		dictation: 'study.cardType.dictation',
		speaking: 'study.cardType.speaking'
	};

	const data = $derived(store.data);
	const deck = $derived(
		data === null
			? null
			: deckId === GENERAL_DECK_ID
				? ({ id: GENERAL_DECK_ID, name: t('flashcards.deck.general') } as Deck)
				: (data.decks.find((d) => d.id === deckId) ?? null)
	);

	// ---- entry bases: visible rows first, then the rest ------------------------------------------
	let bases = $state.raw<ReadonlyMap<number, EntryBase>>(new Map());
	let basesFailed = $state(false);
	let basesSeq = 0;
	const entryIds = $derived.by(() => {
		if (data === null) return [] as number[];
		const ids = new Set<number>();
		for (const card of data.cards) if (card.deckIds.includes(deckId)) ids.add(card.entryId);
		return [...ids].sort((a, b) => a - b);
	});

	async function loadBases(ids: number[]): Promise<void> {
		const mine = ++basesSeq;
		basesFailed = false;
		if (ids.length === 0) return;
		const merge = (map: Map<number, EntryBase>): void => {
			if (mine === basesSeq) bases = new Map([...untrack(() => bases), ...map]);
		};
		try {
			const first = ids.slice(0, PAGE_SIZE);
			merge(await loadEntryBases(session.caches.entryBases, first));
			if (ids.length > first.length) merge(await loadEntryBases(session.caches.entryBases, ids, { priority: first }));
		} catch {
			if (mine === basesSeq) basesFailed = true;
		}
	}
	$effect(() => {
		const ids = entryIds;
		untrack(() => void loadBases(ids));
	});

	// ---- rows, search, filters --------------------------------------------------------------------
	const rows = $derived(
		data === null ? [] : deckRows(data.cards, deckId, data.index, bases)
	);
	let text = $state('');
	let applied = $state('');
	let searchTimer: ReturnType<typeof setTimeout> | undefined;
	type Tab = 'all' | 'due' | 'new' | 'suspended';
	let tab = $state<Tab>('all');
	let kind = $state<StudyCardKind | 'all'>('all');
	let sort = $state<RowQuery['sort']>('added');
	let pages = $state(1);
	let filtersOpen = $state(false);

	$effect(() => {
		const value = text;
		clearTimeout(searchTimer);
		searchTimer = setTimeout(() => (applied = value), 150);
	});

	const query = $derived<RowQuery>({
		text: applied,
		state: tab === 'new' ? 'new' : 'all',
		kind,
		dueNow: tab === 'due',
		sort,
		suspended: tab === 'suspended'
	});
	const tabs = $derived<{ id: Tab; label: string }[]>([
		{ id: 'all', label: t('flashcards.deck.tab.all') },
		{ id: 'due', label: t('flashcards.deck.tab.due') },
		{ id: 'new', label: t('flashcards.deck.tab.new') },
		{ id: 'suspended', label: t('flashcards.deck.tab.suspended') }
	]);
	const filtered = $derived(filterRows(rows, query, data?.now ?? new Date()));
	// A new query starts at the first page again.
	$effect(() => {
		void query;
		pages = 1;
	});
	const shown = $derived(filtered.slice(0, visibleCount(filtered.length, pages)));
	const remaining = $derived(filtered.length - shown.length);

	const leftText = $derived(
		data === null || limitsLeftToday === null
			? null
			: deckLeftText(
					limitsLeftToday(deckId, data, sessionKinds(session.setups.of(data.workspaceId).setup, [deckId], data.deckSettings, session.workspaces.current?.language ?? ''))
				)
	);

	const numbers = $derived(
		data === null || deck === null
			? null
			: deckNumbers({
					...data,
					w: data.weights,
					deckId,
					kinds: sessionKinds(session.setups.of(data.workspaceId).setup, [deckId], data.deckSettings, session.workspaces.current?.language ?? '')
				})
	);

	// ---- selection and card management ------------------------------------------------------------
	let selected = $state<number[]>([]);
	let selecting = $state(false);
	let target = $state('');
	let confirming = $state(false);
	let confirmingMove = $state(false);
	let root: HTMLElement | undefined = $state();

	const chosen = $derived(selected.filter((id) => filtered.some((row) => row.entryId === id)));
	const allChosen = $derived(filtered.length > 0 && chosen.length === filtered.length);
	$effect(() => {
		void chosen.length;
		confirming = false;
		confirmingMove = false;
	});

	const actions = createCardActions({
		deleteCards: withStudy(session.study, deleteCards),
		moveCards: withStudy(session.study, moveCards),
		restoreCards: withStudy(session.study, restoreCards),
		dropSiblingCards: withStudy(session.study, dropSiblingCards),
		skipKind: withStudy(session.study, skipKind),
		unskipKind: withStudy(session.study, unskipKind),
		suspendCards: withStudy(session.study, suspendCards),
		unsuspendCards: withStudy(session.study, unsuspendCards),
		onchanged: () => store.load(untrack(() => workspaceId), true)
	});
	let controller = $state<CardActionsState>({ busy: false, error: '', undo: null });
	const unsubscribe = actions.state.subscribe((next) => (controller = next));
	onDestroy(() => {
		unsubscribe();
		actions.destroy();
		clearTimeout(searchTimer);
	});

	/** The cards a row's delete/move acts on: its word, or every remaining card when the word is gone. */
	function rowIds(row: DeckRow): string[] {
		return row.vocab !== null ? [row.vocab.id] : row.siblings.map((card) => card.id);
	}

	const moveTargets = $derived(
		data === null
			? []
			: [{ id: GENERAL_DECK_ID, name: t('flashcards.deck.general') }, ...data.decks].filter((d) => d.id !== deckId)
	);

	function idsOf(entryIds: number[]): string[] {
		return rows.filter((row) => entryIds.includes(row.entryId)).flatMap(rowIds);
	}

	function toggleAll(): void {
		selected = allChosen ? [] : filtered.map((row) => row.entryId);
	}

	async function focusRow(index: number): Promise<void> {
		await tick();
		const inputs = root?.querySelectorAll<HTMLInputElement>('.rows .pick');
		if (inputs !== undefined && inputs.length > 0) inputs[Math.min(index, inputs.length - 1)].focus();
		else root?.querySelector<HTMLElement>('h1')?.focus();
	}

	/** The workspace of the rows on screen, captured when the user acts (#174). */
	const shownWorkspace = (): number | null => data?.workspaceId ?? null;

	async function remove(): Promise<void> {
		const ws = shownWorkspace();
		if (ws === null) return;
		const entries = [...chosen];
		const index = Math.min(...entries.map((id) => filtered.findIndex((r) => r.entryId === id)).filter((i) => i >= 0));
		confirming = false;
		await actions.remove(ws, idsOf(entries));
		selected = selected.filter((id) => !entries.includes(id));
		await focusRow(Number.isFinite(index) ? index : 0);
	}

	function act(write: (ws: number) => Promise<void>): Promise<void> {
		const ws = shownWorkspace();
		return ws === null ? Promise.resolve() : write(ws);
	}

	/** suspend or unsuspend the chosen words (#302); undoable from the toast like a move. */
	async function setSuspended(suspend: boolean): Promise<void> {
		const ws = shownWorkspace();
		if (chosen.length === 0 || ws === null) return;
		const ids = idsOf([...chosen]);
		await (suspend ? actions.suspend(ws, ids) : actions.unsuspend(ws, ids));
		selected = [];
	}

	const chosenRows = $derived(rows.filter((row) => chosen.includes(row.entryId)));
	const anySuspended = $derived(chosenRows.some((row) => row.suspended > 0));
	// A word suspends its vocab and companion cards; its Read the sentence cards are its own (#184).
	const anyActive = $derived(
		chosenRows.some((row) => [row.vocab, ...row.siblings].some((card) => card !== null && card.kind !== 'read' && !isSuspended(card)))
	);

	const targetName = $derived(moveTargets.find((d) => d.id === target)?.name ?? target);

	function openMoveConfirm(): void {
		if (chosen.length === 0) return;
		confirming = false;
		target = moveTargets[0]?.id ?? '';
		confirmingMove = true;
	}

	async function move(): Promise<void> {
		const ws = shownWorkspace();
		if (target === '' || chosen.length === 0 || ws === null) return;
		const entries = [...chosen];
		const index = Math.min(...entries.map((id) => filtered.findIndex((r) => r.entryId === id)).filter((i) => i >= 0));
		confirmingMove = false;
		await actions.move(ws, idsOf(entries), target, targetName);
		selected = [];
		await focusRow(Number.isFinite(index) ? index : 0);
	}

	function openConfirm(): void {
		confirmingMove = false;
		confirming = true;
	}

	// The saved setup's limits and kinds count here; a deep link must not start from the defaults.
	$effect(() => {
		if (workspaceId !== null) void session.setups.refresh(workspaceId);
	});

	async function study(): Promise<void> {
		if (data === null) return;
		const setup = await loadedSetup(session.setups, data.workspaceId);
		saveConfig(
			deckSessionConfig(setup, deckId, sessionKinds(setup, [deckId], data.deckSettings, session.workspaces.current?.language ?? ''), here())
		);
		void goto('/study/session');
	}

	function toggleNum(list: readonly number[], id: number): number[] {
		return list.includes(id) ? list.filter((item) => item !== id) : [...list, id];
	}

	const kindLabel = (k: StudyCardKind): string => t(KIND_KEYS[k]);

	function dueText(row: DeckRow): string {
		const due = rowDue(row, data?.now ?? new Date());
		if (due.kind === 'suspended') return t('flashcards.deck.due.suspended');
		if (due.kind === 'notStarted') return t('flashcards.deck.due.notStarted');
		if (due.kind === 'now') return t('flashcards.deck.due.now');
		return formatRelativeFrom(due.at, data?.now ?? new Date());
	}

	/** How many kinds of card the word has in this deck ("4 kinds"). */
	function kindCount(row: DeckRow): number {
		return new Set([...(row.vocab ? ['vocab'] : []), ...row.siblings.map((c) => c.kind)]).size;
	}

	function leaveSelect(): void {
		selecting = false;
		selected = [];
	}

	// ---- export (DeckExport board): the deck's cards as the card browser's rows ---------------------
	let exporting = $state(false);
	const exportRows = $derived.by(() => {
		if (!exporting || data === null) return [];
		const cards = data.cards.filter((card) => card.deckIds.includes(deckId));
		const rowBases = new Map([...bases].map(([id, b]) => [id, rowBaseOf(b)]));
		const buried = buriedNow({ cards: data.cards, reviews: data.reviews, now: data.now, studyDay: data.ctx.day }).cardIds;
		return buildRows({ cards, facts: cardFacts(data.reviews), index: data.index, bases: rowBases, buried });
	});

	// ---- rename and delete the deck (DeckDelete board; the same commands and wording as before) -------
	let renaming = $state(false);
	let renameName = $state('');
	let deckError = $state('');
	let deletingDeck = $state(false);
	let deleteBusy = $state(false);
	const isGeneral = $derived(deckId === GENERAL_DECK_ID);

	function beginRename(): void {
		renameName = deck?.name ?? '';
		deckError = '';
		renaming = true;
	}

	async function submitRename(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const name = renameName.trim();
		if (name === '') {
			deckError = t('study.decks.nameEmpty');
			return;
		}
		const ws = shownWorkspace();
		if (ws === null) return;
		deckError = '';
		try {
			await renameDeck(session.study, ws, deckId, name);
			renaming = false;
			if (workspaceId === ws) await store.load(ws, true);
		} catch (err) {
			deckError = errorText(err, t('study.decks.renameFailed'));
		}
	}

	async function removeDeck(): Promise<void> {
		const ws = shownWorkspace();
		if (ws === null || deleteBusy) return;
		deleteBusy = true;
		deckError = '';
		try {
			await deleteDeck(session.study, ws, deckId);
			deletingDeck = false;
			await goto(flashcardsHref({ view: 'list' }));
		} catch (err) {
			deckError = errorText(err, t('study.decks.deleteFailed'));
		} finally {
			deleteBusy = false;
		}
	}
</script>

<div bind:this={root} class="deck-page">
	{#if store.status === 'loading'}
		<PageHead title={t('flashcards.title.deck')} back={flashcardsHref({ view: 'list' })} />
		<Skeleton count={6} />
	{:else if store.status === 'no-workspace'}
		<StateNote kind="no-workspace" text={t('flashcards.deck.noWorkspace')} />
	{:else if store.status === 'error'}
		<StateNote kind="error" text={store.error} action={{ label: t('flashcards.deck.tryAgain'), onclick: () => void store.load(workspaceId, true) }} />
	{:else if deck === null || numbers === null}
		<StateNote kind="not-found" text={t('flashcards.deck.notFound')} action={{ label: t('flashcards.deck.backToDecks'), href: flashcardsHref({ view: 'list' }) }} />
	{:else if selecting}
		<PageHead title={t('flashcards.deck.selected', { count: chosen.length })} focusable>
			{#snippet actions()}
				<Button variant="plain" onclick={toggleAll}>{allChosen ? t('flashcards.deck.selectNone') : t('flashcards.deck.selectAllCount', { count: filtered.length })}</Button>
				<Button variant="plain" onclick={leaveSelect}>{t('common.action.done')}</Button>
			{/snippet}
		</PageHead>
		<ul class="rows">
			{#each shown as row (row.entryId)}
				<li data-entry={row.entryId} class:picked={chosen.includes(row.entryId)}>
					<label class="pick-row">
						<input
							class="pick"
							type="checkbox"
							aria-label={t('flashcards.deck.select', { word: row.written })}
							checked={chosen.includes(row.entryId)}
							onchange={() => (selected = toggleNum(selected, row.entryId))}
						/>
						<span class="word" lang={studyLang(session.workspaces.current?.language)}>{row.written}</span>
						<span class="reading" lang={wordReadingLang(session.workspaces.current?.language)}
							>{roman.text(readingBeside(row.written, bases.get(row.entryId)?.readings ?? []), session.workspaces.current?.language ?? '')}</span
						>
						<span class="due">{dueText(row)}</span>
					</label>
				</li>
			{/each}
		</ul>
		{#if remaining > 0}
			<Button onclick={() => (pages += 1)}>{t('flashcards.deck.showMore', { count: Math.min(PAGE_SIZE, remaining) })}</Button>
		{/if}
		<ActionBar
			label={t('flashcards.deck.selected', { count: chosen.length })}
			actions={[
				{ id: 'move', label: t('flashcards.deck.move'), icon: 'move', onclick: openMoveConfirm, disabled: chosen.length === 0 || controller.busy || moveTargets.length === 0 },
				anySuspended && !anyActive
					? { id: 'unsuspend', label: t('entry.cards.unsuspend'), icon: 'suspend', onclick: () => void setSuspended(false), disabled: controller.busy }
					: { id: 'suspend', label: t('entry.cards.suspend'), icon: 'suspend', onclick: () => void setSuspended(true), disabled: !anyActive || controller.busy },
				{ id: 'delete', label: t('flashcards.deck.delete'), icon: 'delete', onclick: openConfirm, danger: true, disabled: chosen.length === 0 || controller.busy }
			]}
		/>
	{:else}
		<PageHead
			title={deck.name}
			back={flashcardsHref({ view: 'list' })}
			big
			focusable
			sub={data?.ctx.vacationToday
				? t('flashcards.deck.metaVacation', { words: t('flashcards.deck.words', { count: numbers.words }), cards: t('flashcards.deck.cards', { count: numbers.cards }) })
				: t('flashcards.deck.meta', { words: t('flashcards.deck.words', { count: numbers.words }), cards: t('flashcards.deck.cards', { count: numbers.cards }), due: numbers.due })}
		>
			{#snippet actions()}
				{#if canPublish && workspaceId !== null}
					<IconButton icon="share" label={t('flashcards.publish.open')} onclick={() => (publishing = true)} />
				{/if}
				{#if rows.length > 0 && workspaceId !== null}
					<IconButton icon="download" label={t('flashcards.deck.export')} onclick={() => (exporting = true)} />
				{/if}
				{#if rows.length > 0}<Button variant="plain" onclick={() => (selecting = true)}>{t('flashcards.deck.selectMode')}</Button>{/if}
				<IconButton icon="settings" label={t('flashcards.deck.settings')} href={flashcardsHref({ view: 'settings', deckId })} />
			{/snippet}
		</PageHead>
		{#if deck.source !== undefined}
			<p class="quiet">{t('flashcards.deck.copiedFrom', { source: copiedFrom(deck.source) })}</p>
		{/if}
		{#if leftText !== null && !data?.ctx.vacationToday}<p class="quiet">{leftText}</p>{/if}
		{#if numbers.suspended > 0}<p class="quiet">{t('flashcards.deck.suspendedCount', { count: numbers.suspended })}</p>{/if}
		<div class="study"><Button variant="primary" wide onclick={study}>{t('flashcards.deck.studyThis')}</Button></div>
		{#if canPublish && workspaceId !== null}
			<PublishDeckDialog bind:open={publishing} {workspaceId} {deckId} deckName={deck.name} />
		{/if}

		{#if rows.length === 0}
			<StateNote kind="empty" layout="inline" title={t('flashcards.deck.emptyTitle')} text={t('flashcards.deck.emptyText')} />
		{:else}
			<SearchField label={t('flashcards.deck.search')} placeholder={t('flashcards.deck.searchPlaceholder')} bind:value={text} />
			<Tabs label={t('flashcards.deck.tabs')} {tabs} bind:selected={tab} />
			<p class="count" aria-live="polite">
				<span>{t('flashcards.deck.count', { shown: filtered.length, total: rows.length })}</span>
				<Button variant="plain" onclick={() => (filtersOpen = true)}>{t('flashcards.deck.filters')}</Button>
			</p>
			{#if basesFailed}<p class="quiet">{t('flashcards.deck.basesFailed')}</p>{/if}
			{#if filtered.length === 0}<p class="quiet">{t('flashcards.deck.noMatch')}</p>{/if}
			<ul class="rows">
				{#each shown as row (row.entryId)}
					<li data-entry={row.entryId}>
						<Row
							href={flashcardsHref({ view: 'word', deckId, entryId: row.entryId })}
							label={roman.text(readingBeside(row.written, bases.get(row.entryId)?.readings ?? []), session.workspaces.current?.language ?? '') || row.written}
							sub={t('flashcards.deck.kinds', { count: kindCount(row) })}
							value={dueText(row)}
							tone={rowDue(row, data?.now ?? new Date()).kind === 'now' ? 'accent' : 'muted'}
							chevron={false}
						>
							{#snippet lead()}
								<span class="mark"><StageMark glyph={row.written} stage={row.vocab ? row.state : 'none'} lang={studyLang(session.workspaces.current?.language)} size={20} /></span>
							{/snippet}
						</Row>
					</li>
				{/each}
			</ul>
			{#if remaining > 0}
				<Button onclick={() => (pages += 1)}>{t('flashcards.deck.showMore', { count: Math.min(PAGE_SIZE, remaining) })}</Button>
			{/if}
		{/if}
		<Row href="/search" label={t('flashcards.deck.addCard')} chevron={false} />

		<div class="numbers"><DeckStatsPanel {numbers} label={t('flashcards.deck.numbersLabel', { name: deck.name })} /></div>
		<Row href={`${flashcardsHref({ view: 'cards' })}?${new URLSearchParams({ deck: deckId })}`} label={t('flashcards.browse.linkDeck')} />

		{#if !isGeneral}
			<div class="deck-actions">
				<Button variant="plain" onclick={beginRename}>{t('flashcards.deck.rename')}</Button>
				<Button variant="plain" tone="danger" onclick={() => ((deckError = ''), (deletingDeck = true))}>{t('flashcards.deck.deleteDeck')}</Button>
			</div>
			{#if deckError && !renaming && !deletingDeck}<p class="error" role="alert">{deckError}</p>{/if}
		{/if}
	{/if}
	{#if controller.error}
		<p class="error" role="alert">{controller.error}</p>
	{/if}

	<Sheet bind:open={filtersOpen} label={t('flashcards.deck.filters')} title={t('flashcards.deck.filters')}>
		<div class="filters">
			<Select
				label={t('flashcards.deck.kind')}
				bind:value={kind}
				options={[{ value: 'all', label: t('flashcards.deck.all') }, ...CARD_KINDS.map((k) => ({ value: k, label: kindLabel(k) }))]}
			/>
			<RadioList
				label={t('flashcards.deck.sort')}
				bind:value={sort}
				options={[
					{ value: 'added', label: t('flashcards.deck.sortAdded') },
					{ value: 'due', label: t('flashcards.deck.sortDue') },
					{ value: 'state', label: t('flashcards.deck.sortState') }
				]}
			/>
			<Button variant="primary" wide onclick={() => (filtersOpen = false)}>{t('common.action.done')}</Button>
		</div>
	</Sheet>

	<Sheet bind:open={confirmingMove} label={t('flashcards.deck.confirmMove')} title={t('flashcards.deck.moveQuestion', { count: chosen.length, deck: targetName })}>
		<div class="filters">
			<p class="quiet">{t('flashcards.deck.moveNote')}</p>
			<RadioList label={t('flashcards.deck.moveTo')} bind:value={target} options={moveTargets.map((d) => ({ value: d.id, label: d.name }))} />
			<Button variant="primary" wide disabled={target === '' || controller.busy} onclick={() => void move()}>{t('flashcards.deck.moveWords', { count: chosen.length })}</Button>
		</div>
	</Sheet>

	<ConfirmSheet
		bind:open={confirming}
		title={t('flashcards.deck.deleteQuestion', { count: chosen.length })}
		confirmLabel={t('flashcards.deck.deleteWords', { count: chosen.length })}
		busy={controller.busy}
		onconfirm={() => void remove()}
	/>

	{#if deck !== null}
		<Sheet bind:open={renaming} label={t('flashcards.deck.rename')} title={t('flashcards.deck.rename')}>
			<form class="filters" onsubmit={submitRename}>
				<Field label={t('study.decks.newName', { deck: deck.name })} bind:value={renameName} maxlength={80} autocomplete="off" />
				{#if deckError}<p class="error" role="alert">{deckError}</p>{/if}
				<Button type="submit" variant="primary" wide>{t('common.action.save')}</Button>
			</form>
		</Sheet>
		<ConfirmSheet
			bind:open={deletingDeck}
			title={t('flashcards.deck.deleteDeckQuestion', { deck: deck.name })}
			text={t('flashcards.deck.deleteDeckText')}
			confirmLabel={t('flashcards.deck.deleteDeck')}
			busy={deleteBusy}
			error={deckError}
			onconfirm={() => void removeDeck()}
		/>
	{/if}

	{#if exporting && data !== null}
		<ExportDialog bind:open={exporting} rows={exportRows} workspaceId={data.workspaceId} generalDeck={t('flashcards.deck.general')} />
	{/if}

	<div class="toast-region" role="status" aria-live="polite">
		{#if controller.undo}
			<div
				class="toast"
				role="presentation"
				onmouseenter={() => actions.pauseTimer()}
				onmouseleave={() => actions.resumeTimer()}
				onfocusin={() => actions.pauseTimer()}
				onfocusout={() => actions.resumeTimer()}
			>
				<span>{controller.undo.text}</span>
				<Button disabled={controller.busy} onclick={() => void actions.undo()}>{t('flashcards.deck.undo')}</Button>
			</div>
		{/if}
	</div>
</div>

<style>
	.quiet {
		margin: 0 0 var(--space-2);
		font-size: var(--font-size-s);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.study {
		margin: var(--space-3) 0 var(--space-4);
	}
	.count {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.mark {
		display: inline-flex;
		justify-content: center;
		min-width: 3.5rem;
	}
	.pick-row {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-height: var(--row-min);
		padding: var(--space-2) var(--space-1);
		border-bottom: 1px solid var(--hair);
		cursor: pointer;
	}
	.picked .pick-row {
		background: var(--accent-14);
	}
	.pick {
		flex: none;
		width: 1.25rem;
		height: 1.25rem;
		margin: 0;
		accent-color: var(--accent);
	}
	.word {
		font-size: var(--font-size-l);
	}
	.reading {
		flex: 1;
		min-width: 0;
		font-size: var(--font-size-s);
		overflow-wrap: anywhere;
	}
	.due {
		flex: none;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.numbers {
		margin-top: var(--space-4);
	}
	.deck-actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-2);
		margin-top: var(--space-4);
	}
	.filters {
		display: grid;
		gap: var(--space-3);
	}
	.error {
		margin: var(--space-2) 0 0;
		color: var(--readable-bad);
		font-weight: var(--weight-strong);
	}
	.toast-region {
		position: fixed;
		/* Above the phone bottom bar (#188) and the safe area. */
		inset: auto var(--space-3) calc(var(--space-3) + max(var(--bottom-bar-space, 0px), env(safe-area-inset-bottom, 0px))) var(--space-3);
		z-index: var(--layer-float);
		display: flex;
		justify-content: center;
		pointer-events: none;
	}
	.toast {
		pointer-events: auto;
		display: flex;
		gap: var(--space-3);
		align-items: center;
		padding: var(--space-2) var(--space-3);
		border: 1px solid var(--float-edge);
		border-radius: var(--radius);
		background: var(--panel);
		color: var(--text);
		box-shadow: var(--shadow-float);
	}
</style>
