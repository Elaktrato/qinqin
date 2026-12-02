<script lang="ts">
	// /flashcards/shared/{id} (#142): one shared deck's preview, its import and its file.
	import { goto } from '$app/navigation';
	import { errorText } from '$lib/api/apiErrors';
	import { getSharedDeck, type SharedPreview } from '$lib/api/sharedDecks';
	import { t } from '$lib/i18n';
	import { Button } from '$lib/ui';
	import { flashcardsHref } from '../route';
	import SharedDeckPreview from './SharedDeckPreview.svelte';

	let { id }: { id: number } = $props();

	let preview = $state.raw<SharedPreview | null>(null);
	let phase = $state<'loading' | 'ready' | 'error'>('loading');
	let error = $state('');

	async function load(): Promise<void> {
		phase = 'loading';
		try {
			preview = await getSharedDeck(id);
			phase = 'ready';
		} catch (err) {
			error = errorText(err, t('flashcards.shared.loadFailed'));
			phase = 'error';
		}
	}
	$effect(() => {
		void load();
	});
</script>

<p class="back"><a href={flashcardsHref({ view: 'shared' })}>{t('flashcards.shared.back')}</a></p>
<h1>{t('flashcards.title.sharedDeck')}</h1>
{#if phase === 'loading'}
	<p role="status">{t('flashcards.shared.loading')}</p>
{:else if phase === 'error' || preview === null}
	<p role="alert">{error}</p>
	<Button onclick={() => void load()}>{t('common.action.retry')}</Button>
{:else}
	<SharedDeckPreview {preview} source={{ kind: 'server', id }} onremoved={() => void goto(flashcardsHref({ view: 'shared' }))} />
{/if}
