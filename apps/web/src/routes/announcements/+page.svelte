<script lang="ts">
	// The announcements the reader sees, current and past (#320).
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import AnnouncementsPage from '#lib/announcements/AnnouncementsPage.svelte';
</script>

<svelte:head>
	<title>{pageTitle(t('announcements.title'))}</title>
</svelte:head>

<div class="page-body"><AnnouncementsPage /></div>
