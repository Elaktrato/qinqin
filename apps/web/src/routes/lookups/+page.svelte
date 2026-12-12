<script lang="ts">
	// The lookup history of the current workspace (#72; the Lookups board, #361): what the learner looked up, by
	// when (Today, This week, All), each word a row that selects; the selection is added to a deck (chosen in a
	// sheet) or forgotten. The recording switch and Clear history are at the bottom. The rules live in
	// #lib/lookups; nothing here is kept in browser storage.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { onDestroy, tick } from 'svelte';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t } from '#lib/i18n/index.ts';
	import {
		PAGE_SIZE,
		addResultText,
		deckOptions,
		historyCountText,
		historyRows,
		rowSub,
		stateLabel,
		type HistoryFilter,
		type HistoryWhen
	} from '#lib/lookups/historyView.ts';
	import { promptItems } from '#lib/lookups/lookups.ts';
	import { addEntries, loadPage, type PageData } from '#lib/lookups/pageData.ts';
	import { clearHistory, removeFromHistory, saveLookupCfg } from '#lib/lookups/store.ts';
	import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import {
		ActionPair,
		Button,
		CheckRow,
		ConfirmSheet,
		IconButton,
		PageHead,
		RadioList,
		Sheet,
		Skeleton,
		StateNote,
		SwitchRow,
		Tabs
	} from '#lib/ui/index.ts';
	import { useSession } from '#lib/context/context.ts';

	const session = useSession();

	const ws = $derived(session.workspaces.current);
	const wsId = $derived(ws?.id ?? null);
	const wsName = $derived(ws ? ws.name || ws.language : '');

	let data = $state<PageData | null>(null);
	let loadError = $state('');
	let filter = $state<HistoryFilter>('all');
	let when = $state<HistoryWhen>('all');
	let shown = $state(PAGE_SIZE);
	let selected = $state<number[]>([]);
	let deckId = $state(GENERAL_DECK_ID);
	let deckSheet = $state(false);
	let busy = $state(false);
	let status = $state('');
	let actionError = $state('');
	let confirming = $state(false);
	let record = $state(true);
	let offerClear = $state(false);
	let mounted = true;
	let seq = 0;

	async function load(id: number): Promise<void> {
		const mine = ++seq;
		loadError = '';
		try {
			const next = await loadPage(session, id);
			if (mine !== seq) return;
			data = next;
			record = next.record;
		} catch {
			if (mine !== seq) return;
			loadError = t('lookups.loadFailed');
		}
	}

	$effect(() => {
		const id = wsId;
		data = null;
		selected = [];
		shown = PAGE_SIZE;
		confirming = false;
		status = '';
		filterAnnouncement = '';
		if (id !== null) void load(id);
	});

	onDestroy(() => (mounted = false));

	const day = session.zone.day();
	const today = day.today();
	const dayOf = (iso: string) => day.dayOf(Date.parse(iso));
	const lang = $derived(studyLang(ws?.language));
	const rows = $derived(
		data ? historyRows(data.history, data.bases, data.books, data.stateOf, dayOf, filter, when, today) : []
	);
	/** The words of the "when" tab before the no-card filter: what the count line counts against. */
	const inTab = $derived(
		data ? historyRows(data.history, data.bases, data.books, data.stateOf, dayOf, 'all', when, today).length : 0
	);
	const visible = $derived(rows.slice(0, shown));
	const decks = $derived(deckOptions(data?.decks ?? []));
	const deck = $derived(decks.find((d) => d.id === deckId) ?? decks[0]);
	const often = $derived(
		data
			? promptItems(data.history, data.stateOf)
					.filter((i) => data?.bases.has(i.entryId))
					.map((i) => i.entryId)
			: []
	);
	const oftenUnpicked = $derived(often.some((id) => !selected.includes(id)));

	/** The empty tab's title: every word already has a card, or nothing was looked up in this span. */
	const emptyTitle = $derived(
		filter === 'nocard' && inTab > 0
			? t('lookups.allCarded')
			: when === 'today'
				? t('lookups.when.emptyToday')
				: t('lookups.when.emptyWeek')
	);

	const whenTabs = $derived([
		{ id: 'today', label: t('lookups.when.today') },
		{ id: 'week', label: t('lookups.when.week') },
		{ id: 'all', label: t('lookups.when.all') }
	]);

	// What a screen reader hears after the filter changes (the visible count also follows Add and Forget, silently).
	let filterAnnouncement = $state('');

	async function announceFilter(): Promise<void> {
		await tick();
		filterAnnouncement = data ? historyCountText(rows.length, inTab, filter) : '';
	}

	function toggleFilter(): void {
		filter = filter === 'all' ? 'nocard' : 'all';
		void announceFilter();
	}

	function pickWhen(id: string): void {
		when = id as HistoryWhen;
		shown = PAGE_SIZE;
		void announceFilter();
	}

	function toggle(id: number, on: boolean): void {
		selected = on ? [...selected, id] : selected.filter((x) => x !== id);
	}

	async function act(work: () => Promise<void>): Promise<void> {
		if (busy || wsId === null) return;
		busy = true;
		status = '';
		actionError = '';
		try {
			await work();
		} catch (err) {
			actionError = errorText(err, t('lookups.actionFailed'));
		} finally {
			busy = false;
		}
	}

	function add(ids: number[]): Promise<void> {
		return act(async () => {
			const id = wsId as number;
			const target = deck;
			deckSheet = false;
			const result = await addEntries(session, id, ids, target);
			status = addResultText(result, target.name);
			selected = [];
			await load(id);
		});
	}

	function forget(ids: number[]): Promise<void> {
		return act(async () => {
			const history = await removeFromHistory(session.lookups, wsId as number, ids);
			if (data) data = { ...data, history };
			selected = selected.filter((x) => !ids.includes(x));
			status = t('lookups.removed', { count: ids.length });
		});
	}

	function clearAll(): Promise<void> {
		return act(async () => {
			const id = wsId as number;
			confirming = false;
			offerClear = false;
			try {
				// The store checks the row again 30 s later (another device's stale
				// write-back); reload when it had to clear again and the page is open.
				const out = await clearHistory(session.lookups, id, new Date(), {
					invalidateEvents: (w) => session.events.invalidate(w),
					onRepaired: (w) => {
						if (mounted && w === wsId) void load(w);
					}
				});
				if (data) data = { ...data, history: out.history };
				status = t('lookups.cleared');
			} catch (err) {
				// The row may be cleared even when the old search records were not.
				await load(id);
				throw err;
			} finally {
				selected = [];
			}
		});
	}

	function setRecord(on: boolean): Promise<void> {
		return act(async () => {
			try {
				await saveLookupCfg(session.lookups, on);
				record = on;
				offerClear = !on && (data?.history.items.length ?? 0) > 0;
			} catch (err) {
				record = !on;
				throw err;
			}
		});
	}
</script>

<svelte:head>
	<title>{pageTitle(t('lookups.title'))}</title>
</svelte:head>

<div class="page-body lookups-page">
	<PageHead title={t('lookups.title')} back="/search" backLabel={t('search.backToDictionary')} />

	{#if wsId === null}
		<StateNote kind="no-workspace" text={t('lookups.noWorkspace')} />
	{:else if loadError}
		<StateNote
			kind="error"
			text={loadError}
			action={{ label: t('common.action.retry'), onclick: () => wsId !== null && void load(wsId) }}
		/>
	{:else if data === null}
		<Skeleton shape="rows" count={5} label={t('common.loading')} />
	{:else if data.history.items.length === 0}
		<StateNote kind="empty" title={t('lookups.emptyTitle')} text={t('lookups.emptyText')} />
	{:else}
		<Tabs label={t('lookups.when.label')} tabs={whenTabs} bind:selected={when} onselect={pickWhen} />

		<div class="count-line">
			<p class="history-count">{historyCountText(rows.length, inTab, filter)}</p>
			<Button variant="plain" aria-pressed={filter === 'nocard'} onclick={toggleFilter}>
				{t('lookups.filter.noCard')}
			</Button>
		</div>
		<!-- Read out only when the filter changes: Add and Forget have their own status. -->
		<p class="filter-live visually-hidden" aria-live="polite">{filterAnnouncement}</p>
		{#if often.length > 0 && oftenUnpicked}
			<Button variant="plain" onclick={() => (selected = [...new Set([...selected, ...often])])}>
				{t('lookups.selectOften', { count: often.length })}
			</Button>
		{/if}

		<p role="status" class="status">{status}</p>
		{#if actionError}<p role="alert" class="error">{actionError}</p>{/if}

		{#if rows.length === 0}
			<StateNote kind="empty" layout="inline" title={emptyTitle} />
		{:else}
			<ul class="list" aria-label={t('lookups.list')}>
				{#each visible as row (row.entryId)}
					<li>
						<CheckRow
							label={row.missing ? t('lookups.missing') : (row.written ?? '')}
							word={!row.missing}
							lang={row.missing ? undefined : lang}
							text={row.gloss || undefined}
							sub={rowSub(row, today)}
							value={row.missing ? undefined : stateLabel(row.state)}
							tone={row.state === 'new' ? 'accent' : 'muted'}
							checked={selected.includes(row.entryId)}
							disabled={busy}
							onchange={(on) => toggle(row.entryId, on)}
						>
							{#snippet trail()}
								{#if !row.missing}
									<IconButton
										label={t('lookups.open', { word: row.written ?? '' })}
										icon="entry"
										href={`/entry/${row.entryId}`}
									/>
								{/if}
							{/snippet}
						</CheckRow>
					</li>
				{/each}
			</ul>
			{#if rows.length > shown}
				<Button variant="plain" onclick={() => (shown += PAGE_SIZE)}>{t('lookups.showMore')}</Button>
			{/if}
		{/if}

		{#if selected.length > 0}
			<div class="selection" role="group" aria-label={t('lookups.selection', { count: selected.length })}>
				<Button variant="primary" disabled={busy} onclick={() => (deckSheet = true)} aria-haspopup="dialog">
					{t('lookups.addTo', { count: selected.length })}
				</Button>
				<Button disabled={busy} onclick={() => forget([...selected])}>
					{t('lookups.forget', { count: selected.length })}
				</Button>
			</div>
		{/if}
	{/if}

	{#if wsId !== null}
		<div class="settings">
			<SwitchRow
				label={t('lookups.record')}
				sub={t('lookups.recordHint')}
				checked={record}
				disabled={busy || data === null}
				onchange={(on) => void setRecord(on)}
			/>
			{#if offerClear}
				<p class="offer">
					{t('lookups.recordingOff')}
					<Button variant="plain" tone="danger" onclick={() => ((confirming = true), (offerClear = false))}>
						{t('lookups.clearToo')}
					</Button>
				</p>
			{/if}
			{#if data !== null && data.history.items.length > 0}
				<ActionPair
					danger={{ label: t('lookups.clear'), onclick: () => (confirming = true), disabled: busy }}
				/>
			{/if}
		</div>
	{/if}
</div>

<Sheet bind:open={deckSheet} label={t('lookups.deckSheet.title')} title={t('lookups.deckSheet.title')}>
	<RadioList
		label={t('lookups.deck')}
		bind:value={deckId}
		options={decks.map((d) => ({ value: d.id, label: d.name }))}
	/>
	<div class="sheet-action">
		<Button variant="primary" wide disabled={busy} onclick={() => add([...selected])}>
			{t('lookups.deckSheet.add', { deck: deck.name })}
		</Button>
	</div>
</Sheet>

<ConfirmSheet
	bind:open={confirming}
	title={t('lookups.clearLabel')}
	text={t('lookups.clearConfirm', { workspace: wsName })}
	confirmLabel={t('common.action.delete')}
	{busy}
	onconfirm={() => void clearAll()}
/>

<style>
	.lookups-page {
		display: flex;
		flex-direction: column;
	}

	.count-line {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		margin-top: var(--space-2);
	}

	.history-count {
		margin: 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.status:empty {
		display: none;
	}

	.status,
	.error {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-s);
	}

	.error {
		color: var(--readable-bad);
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
		white-space: nowrap;
	}

	.list {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	/* The board's pair at the bottom of the view: sticky above the phone's bottom bar while words are selected. */
	.selection {
		position: sticky;
		bottom: var(--bottom-bar-space, 0px);
		display: flex;
		gap: var(--space-3);
		align-items: center;
		margin-top: var(--space-4);
		padding-block: var(--space-3) calc(var(--space-3) + var(--bottom-safe-pad));
		background: var(--panel);
	}

	.selection :global(.button.primary) {
		flex: 1 1 0;
		min-width: 0;
	}

	.settings {
		margin-top: var(--space-6);
	}

	.offer {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.sheet-action {
		margin-top: var(--space-4);
	}
</style>
