<script lang="ts">
	// Settings → Your themes (#311): the theme editor (lib/settings/themeEditor/ThemeEditor.svelte).
	import { t } from '$lib/i18n';
	import { pageTitle } from '$lib/routing/pageTitle';
	import ThemeEditor from '$lib/settings/themeEditor/ThemeEditor.svelte';
</script>

<svelte:head>
	<title>{pageTitle(t('settings.themeEditor.title'), t('nav.settings'))}</title>
</svelte:head>

<ThemeEditor />
