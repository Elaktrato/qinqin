<script lang="ts">
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { getDeckPacks, type DeckPackEntry } from '#lib/api/deckPacks.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { flashcardsHref, type FlashcardsRoute } from '../route';
	import { starterCredit } from './starterDecks';
	import { loadThemeWords, themeDecks, themeTarget, themeText, type ThemeDeck } from './themeDecks';
	import ReadyDeckBody from './ReadyDeckBody.svelte';
	import { PageHead, Skeleton, StateNote } from '#lib/ui/index.ts';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	// A theme deck (#726): a deck of an installed deck pack, its words as the server resolves them, drawn by
	// ReadyDeckBody with the learner's state and the deck's note. The copy studies in the deck's order.
	let { route }: { route: Extract<FlashcardsRoute, { view: 'system-theme' }> } = $props();

	const workspace = $derived(session.workspaces.current);
	const ui = getLanguage();

	let deck = $state.raw<ThemeDeck | null | undefined>(undefined); // undefined: still loading
	let entries = $state.raw<DeckPackEntry[] | null>(null);
	let loadError = $state('');

	$effect(() => {
		const language = workspace?.language;
		const wanted = route;
		deck = undefined;
		entries = null;
		loadError = '';
		if (language === undefined) {
			deck = null;
			return;
		}
		getDeckPacks(language)
			.then(async (body) => {
				const found =
					themeDecks(Array.isArray(body?.packs) ? body.packs : [], language).find(
						(d) => d.packId === wanted.packId && d.deckId === wanted.deckId
					) ?? null;
				deck = found;
				if (found !== null)
					entries = (await loadThemeWords(session.caches.themeDecks, found.packId)).get(found.deckId) ?? [];
			})
			.catch((err) => {
				loadError = errorText(err, t('flashcards.system.loadDeckFailed'));
			});
	});
</script>

{#if loadError}
	<StateNote kind="error" level={1} text={loadError} />
{:else if deck === undefined}
	<PageHead title={t('flashcards.list.ready')} back={flashcardsHref({ view: 'ready' })} />
	<Skeleton count={6} />
{:else if deck === null}
	<StateNote
		kind="not-found"
		level={1}
		text={t('flashcards.deck.notFound')}
		action={{ label: t('flashcards.deck.backToDecks'), href: flashcardsHref({ view: 'list' }) }}
	/>
{:else}
	<ReadyDeckBody
		target={themeTarget(deck, ui)}
		credit={starterCredit({ packName: deck.packName, license: deck.license })}
		note={themeText(deck.note, ui)}
		{entries}
		newOrder={{ by: 'added' }}
		idPrefix="theme"
	/>
{/if}
