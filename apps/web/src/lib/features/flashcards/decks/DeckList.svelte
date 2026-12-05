<script lang="ts">
	import { NOTEBOOK_HREF } from '#lib/notebook/href.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { goto } from '$app/navigation';
	import { saveConfig } from '../session/session';
	import { here } from '#lib/routing/here.ts';
	import { createDeck, deleteDeck, renameDeck } from '../commands/decks';
	import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';
	import { knownEntries } from '#lib/studycore/known.ts';
	import { summarizeDecks } from './deckSummaries';
	import { progressShares, progressSummary } from './deckStats';
	import { createDecksData } from './decksData.svelte';
	import DeckStatsPanel from './DeckStatsPanel.svelte';
	import { Button, Field, Section } from '#lib/ui/index.ts';
	import SystemDecks from './SystemDecks.svelte';
	import StarterDecks from './StarterDecks.svelte';
	import { deckSessionConfig, loadedSetup, sessionKinds } from './studyStart';
	import { onContextStale } from '#lib/studycore/currentContext.ts';
	import { onStudyChange, touches } from '#lib/studycore/data.ts';
	import { deckLeftText } from '../session/limitsText';
	import { limitsLeftToday } from './DeckLimitsSlot';
	import { flashcardsHref } from '../route';
	import { useSession } from '#lib/context/context.ts';
	import type { StudyCardKind } from '#lib/studycore/types.ts';
	const session = useSession();

	const store = createDecksData(session);
	const workspaceId = $derived(session.workspaces.current?.id ?? null);

	$effect(() => {
		void store.load(workspaceId);
	});
	// The saved setup's kinds count here; another device may have changed it.
	$effect(() => {
		if (workspaceId !== null) void session.setups.refresh(workspaceId);
	});
	const language = $derived(session.workspaces.current?.language ?? '');
	// A new learner day (or zone) changes what is due and on vacation.
	$effect(() => onContextStale(session.zone, () => void store.load(workspaceId)));
	// Rows written elsewhere (another device, the Anki import on the server) arrive in a later round: follow it.
	$effect(() => {
		const id = workspaceId;
		const again = (touched: number): void => {
			if (touches(touched, id)) void store.load(id);
		};
		const offLog = session.events.onChange(again);
		const offWrite = onStudyChange(session.study, again);
		return () => {
			offLog();
			offWrite();
		};
	});

	const summary = $derived.by(() => {
		const data = store.data;
		if (data === null) return null;
		return summarizeDecks({
			...data,
			w: data.weights,
			kindsFor: (ids) => sessionKinds(session.setups.of(data.workspaceId).setup, ids, data.deckSettings, language)
		});
	});

	// Words that already have a card in one of the learner's decks.
	const ownedEntryIds = $derived.by(() => {
		const data = store.data;
		if (data === null) return new Set<number>();
		const ids = new Set(['general', ...data.decks.map((d) => d.id)]);
		return new Set(
			data.cards
				.filter((card) => card.kind === 'vocab' && card.deckIds.some((id) => ids.has(id)))
				.map((card) => card.entryId)
		);
	});

	const deckIds = $derived(new Set((store.data?.decks ?? []).map((deck) => deck.id)));
	const knownIds = $derived.by(() => {
		const data = store.data;
		if (data === null) return new Set<number>();
		return knownEntries(data.cards, (id) => data.index.get(id) ?? null, data.known ?? []);
	});
	const reload = () => void store.load(workspaceId, true);

	let newName = $state('');
	let creating = $state(false);
	let formError = $state('');

	async function create(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const name = newName.trim();
		if (name === '') {
			formError = t('flashcards.list.nameMissing');
			return;
		}
		// The workspace whose decks are listed, captured at the click (#174).
		const ws = workspaceId;
		if (ws === null) return;
		creating = true;
		formError = '';
		try {
			await createDeck(session.study, ws, name);
			newName = '';
			// Reload the workspace written; after a switch the view already loads the new one.
			if (workspaceId === ws) await store.load(ws, true);
		} catch (err) {
			formError = errorText(err, t('flashcards.list.createFailed'));
		} finally {
			creating = false;
		}
	}

	// Rename and delete (moved from the study page: the same commands, confirmation and wording).
	let renamingId = $state<string | null>(null);
	let renameName = $state('');
	let deletingId = $state<string | null>(null);
	let deckError = $state('');
	let deckErrorId = $state<string | null>(null);

	function beginRename(id: string, name: string): void {
		renamingId = id;
		renameName = name;
		deckError = '';
	}

	async function submitRename(event: SubmitEvent, id: string): Promise<void> {
		event.preventDefault();
		const name = renameName.trim();
		deckErrorId = id;
		if (name === '') {
			deckError = t('study.decks.nameEmpty');
			return;
		}
		const ws = workspaceId;
		if (ws === null) return;
		deckError = '';
		try {
			await renameDeck(session.study, ws, id, name);
			renamingId = null;
			if (workspaceId === ws) await store.load(ws, true);
		} catch (err) {
			deckError = errorText(err, t('study.decks.renameFailed'));
		}
	}

	async function removeDeck(id: string, name: string): Promise<void> {
		const ws = workspaceId;
		if (deletingId !== null || ws === null) return;
		if (!confirm(t('study.decks.confirmDelete', { deck: name }))) return;
		deletingId = id;
		deckErrorId = id;
		deckError = '';
		try {
			await deleteDeck(session.study, ws, id);
			if (workspaceId === ws) await store.load(ws, true);
		} catch (err) {
			deckError = errorText(err, t('study.decks.deleteFailed'));
		} finally {
			deletingId = null;
		}
	}

	async function study(deckId: string, kinds: readonly StudyCardKind[]): Promise<void> {
		if (workspaceId === null) return;
		saveConfig(deckSessionConfig(await loadedSetup(session.setups, workspaceId), deckId, kinds, here()));
		void goto('/study/session');
	}

</script>

<h1>{t('flashcards.list.title')}</h1>
<p class="browse-link">
	<a href={flashcardsHref({ view: 'cards' })}>{t('flashcards.browse.link')}</a> ·
	<a href={flashcardsHref({ view: 'shared' })}>{t('flashcards.shared.link')}</a> ·
	<a href={flashcardsHref({ view: 'anki' })}>{t('flashcards.anki.link')}</a>
</p>

{#if store.status === 'loading'}
	<p role="status">{t('flashcards.list.loading')}</p>
{:else if store.status === 'no-workspace'}
	<p role="status">{t('flashcards.deck.noWorkspace')}</p>
{:else if store.status === 'error'}
	<p role="alert">{store.error}</p>
	<Button onclick={() => void store.load(workspaceId, true)}>{t('flashcards.deck.tryAgain')}</Button>
{:else if summary !== null}
	{#if store.stale}
		<p class="not-refreshed" role="status">
			{t('common.notRefreshed')}
			<Button variant="plain" onclick={() => void store.load(workspaceId, true)}>{t('flashcards.deck.tryAgain')}</Button>
		</p>
	{/if}
	<DeckStatsPanel numbers={summary.overall} />

	<Section title={t('flashcards.list.yourDecks')}>
	<div class="study-all">
		<Button
			href="/study"
			variant="primary"
			onclick={(e: MouseEvent) => {
				e.preventDefault();
				session.studyModal.show();
			}}>{t('flashcards.deck.study')}</Button
		>
		<Button href={NOTEBOOK_HREF} variant="plain">{t('study.notebook.link')}</Button>
	</div>
	{#if summary.decks.length === 0}
		<p class="hint">{t('flashcards.list.empty')}</p>
	{/if}
	<ul class="decks">
		{#each summary.decks as deck (deck.id)}
			{@const shares = progressShares(deck.numbers)}
			<li>
				<div class="head">
					<a class="name" href={flashcardsHref({ view: 'deck', deckId: deck.id })}>{deck.name}</a>
					<span class="meta">
						{t('flashcards.list.meta', {
							words: t('flashcards.deck.words', { count: deck.numbers.words }),
							cards: t('flashcards.deck.cards', { count: deck.numbers.cards })
						})}
					</span>
				</div>
				<div class="counts">
					{#if store.data?.ctx.vacationToday}
						<span>{t('flashcards.list.onVacation')}</span>
					{:else}
						<span>{t('flashcards.list.due', { count: deck.numbers.due })}</span>
						<span>{t('flashcards.list.new', { count: deck.numbers.fresh })}</span>
						{#if deck.numbers.suspended > 0}
							<span>{t('flashcards.deck.suspendedCount', { count: deck.numbers.suspended })}</span>
						{/if}
						{#if store.data !== null && limitsLeftToday !== null}
							{@const left = deckLeftText(limitsLeftToday(deck.id, store.data, deck.kinds))}
							{#if left !== null}<span class="left">{left}</span>{/if}
						{/if}
					{/if}
				</div>
				<div class="bar" role="img" aria-label={progressSummary(deck.numbers)}>
					<span class="mastered" style:width={`${shares.mastered}%`}></span>
					<span class="studied" style:width={`${shares.studied}%`}></span>
				</div>
				{#if deck.extras}
					<p class="note">{t('flashcards.list.extras')}</p>
				{/if}
				{#if renamingId === deck.id}
					<form class="rename" onsubmit={(event) => submitRename(event, deck.id)}>
						<Field label={t('study.decks.newName', { deck: deck.name })} hideLabel bind:value={renameName} maxlength={80} />
						<Button type="submit">{t('common.action.save')}</Button>
						<Button onclick={() => (renamingId = null)}>{t('common.action.cancel')}</Button>
					</form>
				{:else}
					<div class="actions">
						<Button
							aria-label={t('flashcards.list.studyNamed', { name: deck.name })}
							onclick={() => void study(deck.id, deck.kinds)}>{t('flashcards.deck.study')}</Button
						>
						<Button
							href={flashcardsHref({ view: 'settings', deckId: deck.id })}
							aria-label={t('flashcards.list.settingsNamed', { name: deck.name })}>{t('flashcards.deck.settings')}</Button
						>
						{#if deck.id !== GENERAL_DECK_ID}
							<Button
								variant="plain"
								aria-label={t('flashcards.list.renameNamed', { name: deck.name })}
								onclick={() => beginRename(deck.id, deck.name)}>{t('study.decks.rename')}</Button
							>
							<Button
								variant="plain"
								tone="danger"
								disabled={deletingId === deck.id}
								aria-label={t('flashcards.list.deleteNamed', { name: deck.name })}
								onclick={() => void removeDeck(deck.id, deck.name)}
								>{deletingId === deck.id ? t('study.decks.deleting') : t('common.action.delete')}</Button
							>
						{/if}
					</div>
				{/if}
				{#if deckError && deckErrorId === deck.id}
					<p class="error" role="alert">{deckError}</p>
				{/if}
			</li>
		{/each}
	</ul>

	<form class="new" onsubmit={create}>
		<Field label={t('flashcards.list.newName')} bind:value={newName} maxlength={80} autocomplete="off" />
		<Button type="submit" disabled={creating}>{t('flashcards.list.create')}</Button>
		{#if formError}
			<p class="error" role="alert">{formError}</p>
		{/if}
	</form>
	</Section>

	<StarterDecks
		language={session.workspaces.current?.language ?? ''}
		{ownedEntryIds}
		{workspaceId}
		{deckIds}
		{knownIds}
		onchanged={reload}
	/>
	<SystemDecks
		language={session.workspaces.current?.language ?? ''}
		{ownedEntryIds}
		{workspaceId}
		{deckIds}
		onchanged={reload}
	/>
{/if}

<style>
	.not-refreshed {
		margin: 0 0 var(--space-3);
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.decks {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.decks li {
		padding-block: var(--space-3);
	}

	.decks li + li {
		border-top: 1px solid var(--hair);
	}

	.study-all {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		margin-bottom: var(--space-3);
	}

	.head {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-3);
		align-items: baseline;
	}

	.name {
		font-weight: var(--weight-strong);
		font-size: var(--font-size-l);
	}

	.meta,
	.counts {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.counts {
		display: flex;
		gap: var(--space-3);
		margin-top: var(--space-1);
	}

	.bar {
		display: flex;
		height: 0.35rem;
		margin-top: var(--space-2);
		border-radius: var(--radius);
		overflow: hidden;
		background: var(--raised);
	}

	.mastered {
		background: var(--good);
	}

	.studied {
		background: var(--accent);
	}

	.note {
		margin: var(--space-1) 0 0;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.actions {
		display: flex;
		/* A long label (German) at the largest reading settings (#234) moves the next button to a new line. */
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		margin-top: var(--space-2);
	}

	.rename {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: end;
		margin-top: var(--space-2);
	}

	.rename :global(.field) {
		flex: 1 1 14rem;
	}

	.new {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: end;
		margin-block: var(--space-4);
		max-width: 28rem;
	}

	.new :global(.field) {
		flex: 1 1 14rem;
	}

	.error {
		flex-basis: 100%;
		margin: 0;
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}

	.hint {
		color: var(--readable-muted);
	}
</style>
