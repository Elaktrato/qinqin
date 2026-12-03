<script lang="ts">
	// The shared journal (#59): notices, entries shared with the caller and the caller's shared entries.
	import { t } from '$lib/i18n';
	import { pageTitle } from '$lib/routing/pageTitle';
	import SharedJournalPage from '$lib/journalshare/SharedJournalPage.svelte';
</script>

<svelte:head>
	<title>{pageTitle(t('journalShare.title'))}</title>
</svelte:head>

<SharedJournalPage />
