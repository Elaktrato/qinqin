<script lang="ts">
	// The deck list (#360, Decks board): a search over every card (it opens the card browser), YOUR DECKS as rows with
	// what is due and their stage bar, New deck in a sheet, then the ways to more cards (words you looked up, ready-made
	// decks, shared decks, the Anki import). With no deck and no card, the empty state (DecksEmpty) offers the same
	// ways in. Studying, renaming, settings and deleting live on the deck's own page.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { goto } from '$app/navigation';
	import { createDeck } from '../commands/decks';
	import { summarizeDecks } from './deckSummaries';
	import { createDecksData } from './decksData.svelte';
	import {
		Button,
		DeckRow,
		Field,
		Icon,
		PageHead,
		Row,
		SearchField,
		SectionHeading,
		Sheet,
		Skeleton,
		StateNote
	} from '#lib/ui/index.ts';
	import { sessionKinds } from './studyStart';
	import { onContextStale } from '#lib/studycore/currentContext.ts';
	import { onStudyChange, touches } from '#lib/studycore/data.ts';
	import { flashcardsHref } from '../route';
	import { useSession } from '#lib/context/context.ts';
	import type { DeckNumbers } from './deckStats';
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
	const empty = $derived(summary !== null && summary.overall.cards === 0 && (store.data?.decks.length ?? 0) === 0);
	const vacation = $derived(store.data?.ctx.vacationToday ?? false);

	function dueValue(n: DeckNumbers): string {
		if (vacation) return t('flashcards.list.onVacation');
		return n.due > 0 ? t('flashcards.list.due', { count: n.due }) : t('flashcards.list.nothingDue');
	}

	// The search opens the card browser with the words typed (#305's query).
	let search = $state('');
	function openSearch(event: KeyboardEvent): void {
		if (event.key !== 'Enter') return;
		event.preventDefault();
		const q = search.trim();
		void goto(
			q === ''
				? flashcardsHref({ view: 'cards' })
				: `${flashcardsHref({ view: 'cards' })}?${new URLSearchParams({ q })}`
		);
	}

	// New deck (DeckNew board): a sheet with the name and Create; the deck is made in the listed workspace.
	let creatingOpen = $state(false);
	let newName = $state('');
	let creating = $state(false);
	let formError = $state('');

	function openNew(): void {
		newName = '';
		formError = '';
		creatingOpen = true;
	}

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
			creatingOpen = false;
			// Reload the workspace written; after a switch the view already loads the new one.
			if (workspaceId === ws) await store.load(ws, true);
		} catch (err) {
			formError = errorText(err, t('flashcards.list.createFailed'));
		} finally {
			creating = false;
		}
	}
</script>

<!-- No Import in the bar: "Bring cards from Anki" below is the same door. -->
<PageHead title={t('flashcards.list.title')} back="/study" />

{#if store.status === 'loading'}
	<Skeleton count={5} />
{:else if store.status === 'no-workspace'}
	<StateNote kind="no-workspace" text={t('flashcards.deck.noWorkspace')} />
{:else if store.status === 'error'}
	<StateNote
		kind="error"
		text={store.error}
		action={{ label: t('flashcards.deck.tryAgain'), onclick: () => void store.load(workspaceId, true) }}
	/>
{:else if summary !== null && empty}
	<StateNote kind="empty" icon="copy" title={t('flashcards.list.emptyTitle')} text={t('flashcards.list.emptyText')} />
	<div class="dock">
		<Button variant="primary" wide href={flashcardsHref({ view: 'ready' })}>
			{t('flashcards.list.readyAction')}
		</Button>
		<Button wide href={flashcardsHref({ view: 'shared' })}>{t('flashcards.list.shared')}</Button>
		<Button variant="plain" href={flashcardsHref({ view: 'anki' })}>{t('flashcards.anki.title')}</Button>
	</div>
{:else if summary !== null}
	{#if store.stale}
		<p class="not-refreshed" role="status">
			{t('common.notRefreshed')}
			<Button variant="plain" onclick={() => void store.load(workspaceId, true)}>
				{t('flashcards.deck.tryAgain')}
			</Button>
		</p>
	{/if}
	<SearchField
		label={t('flashcards.list.search')}
		placeholder={t('flashcards.list.searchAll', {
			count: summary.overall.cards,
			n: formatNumber(summary.overall.cards)
		})}
		bind:value={search}
		onkeydown={openSearch}
	/>

	<section class="decks" aria-labelledby="decks-yours">
		<SectionHeading id="decks-yours" text={t('flashcards.list.yourDecks')} />
		<ul>
			{#each summary.decks as deck (deck.id)}
				<li>
					<DeckRow
						name={deck.name}
						href={flashcardsHref({ view: 'deck', deckId: deck.id })}
						value={dueValue(deck.numbers)}
						due={!vacation && deck.numbers.due > 0}
						counts={deck.numbers.states}
						total={deck.numbers.words}
						sub={deck.numbers.cards === deck.numbers.words
							? t('flashcards.deck.words', { count: deck.numbers.words })
							: t('flashcards.list.meta', {
									words: t('flashcards.deck.words', { count: deck.numbers.words }),
									cards: t('flashcards.deck.cards', { count: deck.numbers.cards })
								})}
					/>
				</li>
			{/each}
		</ul>
		<Row label={t('flashcards.list.newDeck')} onclick={openNew}>
			{#snippet lead()}<span class="plus"><Icon name="add" size={20} /></span>{/snippet}
		</Row>
	</section>

	<Row
		href={flashcardsHref({ view: 'listen' })}
		label={t('flashcards.list.listen')}
		sub={t('flashcards.list.listenSub')}
	>
		{#snippet lead()}<span class="plus"><Icon name="sound" size={20} /></span>{/snippet}
	</Row>

	<section class="more" aria-label={t('flashcards.list.moreCards')}>
		<Row href="/lookups" label={t('flashcards.list.lookups')} sub={t('flashcards.list.lookupsSub')} />
		<Row
			href={flashcardsHref({ view: 'ready' })}
			label={t('flashcards.list.ready')}
			sub={t('flashcards.list.readySub')}
		/>
		<Row
			href={flashcardsHref({ view: 'shared' })}
			label={t('flashcards.list.shared')}
			sub={t('flashcards.list.sharedSub')}
		/>
		<Row
			href={flashcardsHref({ view: 'anki' })}
			label={t('flashcards.anki.title')}
			sub={t('flashcards.list.ankiSub')}
		/>
	</section>
{/if}

<Sheet bind:open={creatingOpen} label={t('flashcards.list.newDeck')} title={t('flashcards.list.newDeck')}>
	<form class="new" onsubmit={create}>
		<Field label={t('flashcards.list.newName')} bind:value={newName} maxlength={80} autocomplete="off" />
		{#if formError}<p class="error" role="alert">{formError}</p>{/if}
		<Button type="submit" variant="primary" wide busy={creating} disabled={creating}>
			{t('flashcards.list.create')}
		</Button>
	</form>
</Sheet>

<style>
	.not-refreshed {
		margin: 0 0 var(--space-3);
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.decks {
		margin-top: var(--space-4);
	}
	.decks ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.plus {
		display: inline-flex;
		color: var(--reading-accent);
	}
	.more {
		margin-top: var(--space-2);
	}
	.new {
		display: grid;
		gap: var(--space-3);
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
	}
	.dock {
		display: grid;
		justify-items: center;
		gap: var(--space-2);
		margin-top: var(--space-5);
	}
</style>
