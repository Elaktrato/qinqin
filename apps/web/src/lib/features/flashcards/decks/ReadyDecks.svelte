<script lang="ts">
	// Ready-made decks (#360, Decks board "Ready-made decks"): the starter decks of the most common words and the level
	// decks of the installed packs, which the deck list used to carry under its own decks. They keep their own
	// components; the page gives them a head and the learner's cards to compare with.
	import { t } from '#lib/i18n/index.ts';
	import { knownEntries } from '#lib/studycore/known.ts';
	import { createDecksData } from './decksData.svelte';
	import { PageHead, Skeleton, StateNote } from '#lib/ui/index.ts';
	import SystemDecks from './SystemDecks.svelte';
	import StarterDecks from './StarterDecks.svelte';
	import { flashcardsHref } from '../route';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	const store = createDecksData(session);
	const workspaceId = $derived(session.workspaces.current?.id ?? null);
	$effect(() => {
		void store.load(workspaceId);
	});
	const language = $derived(session.workspaces.current?.language ?? '');

	// Words that already have a card in one of the learner's decks.
	const ownedEntryIds = $derived.by(() => {
		const data = store.data;
		if (data === null) return new Set<number>();
		const ids = new Set(['general', ...data.decks.map((d) => d.id)]);
		return new Set(data.cards.filter((card) => card.kind === 'vocab' && card.deckIds.some((id) => ids.has(id))).map((card) => card.entryId));
	});
	const deckIds = $derived(new Set((store.data?.decks ?? []).map((deck) => deck.id)));
	const knownIds = $derived.by(() => {
		const data = store.data;
		if (data === null) return new Set<number>();
		return knownEntries(data.cards, (id) => data.index.get(id) ?? null, data.known ?? []);
	});
	const reload = () => void store.load(workspaceId, true);
</script>

<PageHead title={t('flashcards.list.ready')} back={flashcardsHref({ view: 'list' })} />

{#if store.status === 'loading'}
	<Skeleton count={5} />
{:else if store.status === 'no-workspace'}
	<StateNote kind="no-workspace" text={t('flashcards.deck.noWorkspace')} />
{:else if store.status === 'error'}
	<StateNote kind="error" text={store.error} action={{ label: t('flashcards.deck.tryAgain'), onclick: reload }} />
{:else}
	<StarterDecks {language} {ownedEntryIds} {workspaceId} {deckIds} {knownIds} onchanged={reload} />
	<SystemDecks {language} {ownedEntryIds} {workspaceId} {deckIds} onchanged={reload} />
{/if}
