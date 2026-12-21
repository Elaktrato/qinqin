<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { getFrequencyPacks } from '#lib/api/frequency.ts';
	import type { StarterEntry } from '#lib/api/frequency.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { flashcardsHref, type FlashcardsRoute } from '../route';
	import { loadStarterEntries, starterCredit, starterDecks, starterTarget, type StarterDeck } from './starterDecks';
	import ReadyDeckBody from './ReadyDeckBody.svelte';
	import { PageHead, Skeleton, StateNote } from '#lib/ui/index.ts';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	// A starter deck (#75; v0.11.0 LevelDeck board, #360): the pack's top words as the server resolves them, drawn by
	// ReadyDeckBody with the learner's state. The copy studies by frequency.
	let { route }: { route: Extract<FlashcardsRoute, { view: 'system-frequency' }> } = $props();

	const workspace = $derived(session.workspaces.current);

	let deck = $state.raw<StarterDeck | null | undefined>(undefined); // undefined: still loading
	let entries = $state.raw<StarterEntry[] | null>(null);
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
		getFrequencyPacks()
			.then(async (packs) => {
				const found =
					starterDecks(Array.isArray(packs) ? packs : [], language).find(
						(d) => d.packId === wanted.packId && d.size === wanted.size
					) ?? null;
				deck = found;
				if (found !== null)
					entries = await loadStarterEntries(session.caches.starters, found.packNumId, found.size);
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
		target={starterTarget(deck)}
		credit={starterCredit(deck)}
		{entries}
		newOrder={{ by: 'frequency' }}
		idPrefix="starter"
	/>
{/if}
