<script lang="ts">
	// Ready-made decks (#360, LevelDecks board): the level decks of the installed packs, the starter decks of the
	// most common words and the theme decks of the deck packs (#726), each a section of rows with how much of it is already in the learner's decks; a row opens
	// the deck, which adds it or studies it.
	import { t } from '#lib/i18n/index.ts';
	import { createDecksData } from './decksData.svelte';
	import { PageHead, Skeleton, StateNote } from '#lib/ui/index.ts';
	import SystemDecks from './SystemDecks.svelte';
	import StarterDecks from './StarterDecks.svelte';
	import ThemeDecks from './ThemeDecks.svelte';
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
		return new Set(
			data.cards
				.filter((card) => card.kind === 'vocab' && card.deckIds.some((id) => ids.has(id)))
				.map((card) => card.entryId)
		);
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
	<p class="intro">{t('flashcards.ready.intro')}</p>
	<SystemDecks {language} {ownedEntryIds} />
	<div class="starter"><StarterDecks {language} {ownedEntryIds} /></div>
	<ThemeDecks {language} {ownedEntryIds} />
{/if}

<style>
	.intro {
		margin: 0 0 var(--space-3);
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	.starter {
		margin-top: var(--space-4);
	}
</style>
