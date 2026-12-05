<script lang="ts">
	// Setup (#368): the four first-run steps; the screen is lib/starter/SetupScreen.svelte.
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t } from '#lib/i18n/index.ts';
	import SetupScreen from '#lib/starter/SetupScreen.svelte';
</script>

<svelte:head>
	<title>{pageTitle(t('app.setup.title'))}</title>
</svelte:head>

<SetupScreen />
