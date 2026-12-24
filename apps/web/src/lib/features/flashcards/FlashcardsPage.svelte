<script lang="ts">
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import DeckDetail from './decks/DeckDetail.svelte';
	import DeckSettingsView from './decks/DeckSettingsView.svelte';
	import SystemDeckDetail from './decks/SystemDeckDetail.svelte';
	import StarterDeckDetail from './decks/StarterDeckDetail.svelte';
	import ThemeDeckDetail from './decks/ThemeDeckDetail.svelte';
	import DeckList from './decks/DeckList.svelte';
	import CardBrowser from './browse/CardBrowser.svelte';
	import SharedDecks from './shared/SharedDecks.svelte';
	import SharedDeckDetail from './shared/SharedDeckDetail.svelte';
	import AnkiImport from './anki/AnkiImport.svelte';
	import ReadyDecks from './decks/ReadyDecks.svelte';
	import WordCards from './decks/WordCards.svelte';
	import ListenView from './listen/ListenView.svelte';
	import { flashcardsTitle, parseDecodedFlashcardsRoute } from './route';

	let { rest }: { rest: string } = $props();

	const route = $derived(parseDecodedFlashcardsRoute(rest));
</script>

<svelte:head>
	<title>{pageTitle(...flashcardsTitle(route))}</title>
</svelte:head>

<!-- A new route is a fresh view: no state leaks between decks. -->
<!-- The card browser's table needs more room than a reading column (#305). -->
<div class="page-body" class:browse={route.view === 'cards'}>
	{#key rest}
		{#if route.view === 'cards'}
			<CardBrowser />
		{:else if route.view === 'deck'}
			<DeckDetail deckId={route.deckId} />
		{:else if route.view === 'word'}
			<WordCards deckId={route.deckId} entryId={route.entryId} />
		{:else if route.view === 'settings'}
			<DeckSettingsView deckId={route.deckId} />
		{:else if route.view === 'system-level'}
			<SystemDeckDetail {route} />
		{:else if route.view === 'system-frequency'}
			<StarterDeckDetail {route} />
		{:else if route.view === 'system-theme'}
			<ThemeDeckDetail {route} />
		{:else if route.view === 'shared'}
			<SharedDecks />
		{:else if route.view === 'shared-deck'}
			<SharedDeckDetail id={route.id} />
		{:else if route.view === 'anki'}
			<AnkiImport />
		{:else if route.view === 'ready'}
			<ReadyDecks />
		{:else if route.view === 'listen'}
			<ListenView />
		{:else}
			<DeckList />
		{/if}
	{/key}
</div>

<style>
	.page-body.browse {
		max-width: 80rem;
	}
</style>
