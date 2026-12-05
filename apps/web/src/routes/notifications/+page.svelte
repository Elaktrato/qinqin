<script lang="ts">
	// /notifications, the inbox behind the bell (#365).
	import { t } from '#lib/i18n/index.ts';
	import InboxPage from '#lib/notifications/InboxPage.svelte';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
</script>

<svelte:head>
	<title>{pageTitle(t('nav.bell'))}</title>
</svelte:head>

<div class="page-body">
	<InboxPage />
</div>
