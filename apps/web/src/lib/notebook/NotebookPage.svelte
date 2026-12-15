<script lang="ts">
	// The mistake notebook (#227; v0.11.0 Notebook board, #360): what the learner got wrong in the current workspace,
	// as rows under underline tabs by kind (All, then each group that has items), newest first; "Practise my mistakes
	// · n" (the notebook's drill items in one round) as the one primary, its due cards as a flashcards session, grammar
	// and course items through their own row; Clear the notebook as text at the bottom. The rules are the core's (lib/studycore/notebook.ts); the
	// words and links are view.ts; this component only shows and records the marks.
	import { goto } from '$app/navigation';
	import { t } from '#lib/i18n/index.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { useSession } from '#lib/context/context.ts';
	import { Button, ConfirmSheet, IconButton, PageHead, Row, Skeleton, StateNote, Tabs } from '#lib/ui/index.ts';
	import { saveConfig } from '#lib/features/flashcards/session/session.ts';
	import RoundView from '#lib/features/practice/RoundView.svelte';
	import { answerEvent } from '#lib/features/practice/answer.ts';
	import type { DrillAnswerInput, RoundEntry } from '#lib/features/practice/types.ts';
	import type { NotebookPayload } from '#lib/events/eventPayloads.ts';
	import { loadNotebook, type NotebookData } from './load';
	import { markEvent } from './marks';
	import { cardSessionConfig } from './practise';
	import { LEAVE_AFTER } from '#lib/studycore/notebook.ts';
	import {
		NOTEBOOK_HREF,
		PRACTISE_HREF,
		notebookSections,
		notebookTabs,
		parseNotebookRoute,
		practiseRound,
		tabRows,
		type NotebookTab
	} from './view';

	let { rest }: { rest: string } = $props();

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const route = $derived(parseNotebookRoute(rest));

	let data = $state.raw<NotebookData | null>(null);
	let error = $state('');
	let actionError = $state('');
	let busy = $state(false);
	let confirmClear = $state(false);
	let status = $state('');
	// A new load after a mark or a finished round ("Practise again").
	let generation = $state(0);
	let seq = 0;
	// The workspace the shown data is of: another workspace's notebook is never shown (or marked) meanwhile.
	let loadedFor = -1;

	$effect(() => {
		const ws = workspace;
		void rest;
		void generation;
		if (ws === null) return;
		const mine = ++seq;
		if (ws.id !== loadedFor) data = null;
		loadedFor = ws.id;
		error = '';
		loadNotebook(session, ws).then(
			(loaded) => {
				if (mine === seq) data = loaded;
			},
			(err) => {
				if (mine === seq) error = errorText(err, t('study.notebook.loadFailed'));
			}
		);
	});

	const sections = $derived(data === null ? [] : notebookSections(data.items, data.ctx));
	const round = $derived(data === null ? [] : practiseRound(data.items, data.ctx));
	const tabs = $derived(notebookTabs(sections));
	let tab = $state<NotebookTab['id']>('all');
	const rows = $derived(tabRows(sections, tab));
	// A tab whose last item left (removed, or right enough times) gives way to All.
	$effect(() => {
		if (!tabs.some((x) => x.id === tab)) tab = 'all';
	});
	const title = $derived(route.view === 'practise' ? t('study.notebook.practise.title') : t('study.notebook.title'));

	async function mark(payload: NotebookPayload, done: string): Promise<void> {
		const ws = workspace;
		if (ws === null || busy) return;
		busy = true;
		actionError = '';
		status = '';
		const kept = await session.outbox.recordEvent(markEvent(ws.id, payload));
		busy = false;
		if (kept === null) {
			actionError = t('study.notebook.notSaved');
			return;
		}
		status = done;
		generation += 1;
	}

	function remove(key: string, what: string): void {
		void mark({ action: 'remove', item: key }, t('study.notebook.removed', { item: what }));
	}

	function clear(): void {
		confirmClear = false;
		void mark({ action: 'clear' }, t('study.notebook.cleared'));
	}

	function reviewCards(): void {
		if (data === null || data.dueCards.length === 0) return;
		saveConfig(cardSessionConfig(data.cardDecks, data.dueCards, NOTEBOOK_HREF));
		void goto('/study/session');
	}

	// "Practise again": the round of the reloaded notebook (an item may have left it, the drills' next questions
	// differ), so the round view waits for the new load instead of remounting with the old data.
	function practiseAgain(): void {
		data = null;
		generation += 1;
	}

	async function record(entry: RoundEntry, answer: DrillAnswerInput): Promise<boolean> {
		const ws = workspace;
		if (ws === null) return false;
		const kept = await session.outbox.recordEvent(
			answerEvent(ws.id, entry.drill, entry.item.key, answer.mode, answer.grade, Date.now(), answer.extra)
		);
		return kept !== null;
	}
</script>

<svelte:head>
	<title>{pageTitle(route.view === 'practise' ? title : '', t('study.notebook.title'))}</title>
</svelte:head>

<div class="page-body notebook">
	{#if workspace === null}
		<PageHead title={t('study.notebook.title')} back="/study" />
		<StateNote kind="no-workspace" text={t('study.notebook.chooseWorkspace')} />
	{:else if error}
		<PageHead {title} back={route.view === 'practise' ? NOTEBOOK_HREF : '/study'} />
		<StateNote
			kind="error"
			text={error}
			action={{ label: t('common.action.retry'), onclick: () => (generation += 1) }}
		/>
	{:else if data === null}
		<PageHead {title} back={route.view === 'practise' ? NOTEBOOK_HREF : '/study'} />
		<Skeleton count={5} />
	{:else if route.view === 'practise'}
		{#key generation}
			<RoundView
				{title}
				entries={round}
				drills={[...data.ctx.drills.values()]}
				{record}
				backHref={NOTEBOOK_HREF}
				onAgain={practiseAgain}
			/>
		{/key}
	{:else}
		<PageHead {title} back="/study" />
		<p class="intro">{t('study.notebook.intro', { n: LEAVE_AFTER })}</p>
		<p class="status" role="status">{status}</p>
		{#if actionError}<p class="error" role="alert">{actionError}</p>{/if}
		{#if data.items.length === 0}
			<StateNote kind="empty" title={t('study.notebook.emptyTitle')} text={t('study.notebook.empty')} />
		{:else}
			{#if tabs.length > 2}
				<Tabs
					label={t('study.notebook.tabs')}
					tabs={tabs.map((x) => ({ id: x.id, label: x.label }))}
					bind:selected={tab}
					scroll
				/>
			{/if}
			<ul class="items">
				{#each rows as row (row.key)}
					<li class="item">
						<div class="row">
							<Row
								href={row.href ?? undefined}
								label={row.wrong}
								sub={[row.source, row.progress ?? row.last].join(' · ')}
								value={row.mistakes}
								tone="bad"
								chevron={false}
							>
								{#snippet lead()}<span
										class="what"
										lang={row.inStudyLanguage ? workspace.language : undefined}
									>
										{row.title}
									</span>{/snippet}
							</Row>
						</div>
						<IconButton
							icon="close"
							disabled={busy}
							label={t('study.notebook.removeLabel', { item: row.title })}
							onclick={() => remove(row.key, row.title)}
						/>
					</li>
				{/each}
			</ul>
			<div class="actions">
				{#if round.length > 0}
					<Button variant="primary" wide href={PRACTISE_HREF}>
						{t('study.notebook.practise.button', { count: round.length })}
					</Button>
				{/if}
				{#if data.dueCards.length > 0}
					<Button variant={round.length > 0 ? 'secondary' : 'primary'} wide onclick={reviewCards}>
						{t('study.notebook.practise.reviewCardsCount', { count: data.dueCards.length })}
					</Button>
				{/if}
				<Button variant="plain" tone="muted" disabled={busy} onclick={() => (confirmClear = true)}>
					{t('study.notebook.clear')}
				</Button>
			</div>
		{/if}
	{/if}
</div>

<ConfirmSheet
	bind:open={confirmClear}
	title={t('study.notebook.clearTitle')}
	text={t('study.notebook.clearText')}
	confirmLabel={t('study.notebook.clearYes')}
	onconfirm={clear}
	oncancel={() => (confirmClear = false)}
/>

<style>
	.intro {
		margin: 0 0 var(--space-2);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.status:empty {
		display: none;
	}
	.error {
		color: var(--readable-bad);
	}
	.items {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.item {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		border-bottom: 1px solid var(--hair);
	}
	.row {
		flex: 1;
		min-width: 0;
	}
	/* The Row's own hairline is the item's, under the remove button too. */
	.row :global(.row) {
		border-bottom: 0;
	}
	.what {
		display: inline-block;
		min-width: 3.5rem;
		max-width: 38vw;
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
		overflow-wrap: anywhere;
	}
	.actions {
		display: grid;
		justify-items: center;
		gap: var(--space-2);
		margin-top: var(--space-5);
	}
</style>
