<script lang="ts">
	// /flashcards/shared/{id} (#142): one shared deck's preview, its import and its file. Loading, the load error and
	// a deck that is gone (404) are the States pattern (LoadState, #403); a new id loads again.
	import { goto } from '$app/navigation';
	import { loadErrorText } from '#lib/api/apiErrors.ts';
	import { getSharedDeck, type SharedPreview } from '#lib/api/sharedDecks.ts';
	import { t } from '#lib/i18n/index.ts';
	import { LoadState, resource } from '#lib/ui/index.ts';
	import { flashcardsHref } from '../route';
	import SharedDeckPreview from './SharedDeckPreview.svelte';

	let { id }: { id: number } = $props();

	const preview = resource<SharedPreview>(() => getSharedDeck(id), { key: () => id });
</script>

<p class="back"><a href={flashcardsHref({ view: 'shared' })}>{t('flashcards.shared.back')}</a></p>
<h1>{t('flashcards.title.sharedDeck')}</h1>
<LoadState resource={preview} shape="text" count={4} errorText={loadErrorText}>
	{#snippet children(deck)}
		<SharedDeckPreview preview={deck} source={{ kind: 'server', id }} onremoved={() => void goto(flashcardsHref({ view: 'shared' }))} />
	{/snippet}
</LoadState>
