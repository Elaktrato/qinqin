<script lang="ts">
	// One shared journal entry (#59): its text with peer corrections, the comments and the forms.
	import { page } from '$app/state';
	import { t } from '$lib/i18n';
	import { pageTitle } from '$lib/routing/pageTitle';
	import SharedEntryPage from '$lib/journalshare/SharedEntryPage.svelte';
	import { setFrameTitle } from '$lib/frame/pageFrame.svelte';

	function parseId(raw: string | undefined): number | null {
		if (!raw || !/^\d+$/.test(raw)) return null;
		const id = Number(raw);
		return Number.isSafeInteger(id) && id > 0 ? id : null;
	}

	const id = $derived(parseId(page.params.id));
	let named = $state<{ id: number | null; title: string }>({ id: null, title: '' });
	const title = $derived(named.id === id && named.title ? named.title : t('journalShare.title'));
	setFrameTitle(() => (named.id === id ? named.title : ''));
</script>

<svelte:head>
	<title>{pageTitle(title)}</title>
</svelte:head>

{#if id === null}
	<h1>{t('journalShare.title')}</h1>
	<p><a href="/shared-journal">{t('journalShare.entry.back')}</a></p>
{:else}
	{#key id}
		<SharedEntryPage {id} ontitle={(title) => (named = { id, title })} />
	{/key}
{/if}
