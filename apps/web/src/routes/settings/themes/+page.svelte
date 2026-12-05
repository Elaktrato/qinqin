<script lang="ts">
	// Settings → Your themes (#311): the theme editor (lib/settings/themeEditor/ThemeEditor.svelte).
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import ThemeEditor from '#lib/settings/themeEditor/ThemeEditor.svelte';
	import { useOptionalSession } from '#lib/context/context.ts';
	// #319: making and importing your own themes needs changeTheme (the server refuses them too).
	const session = useOptionalSession();
	const allowed = $derived(session?.permissions.can('changeTheme') ?? true);
</script>

<svelte:head>
	<title>{pageTitle(t('settings.themeEditor.title'), t('nav.settings'))}</title>
</svelte:head>

{#if allowed}
	<ThemeEditor />
{:else}
	<h1>{t('settings.themeEditor.title')}</h1>
	<p>{t('groups.permissions.off.changeTheme')}</p>
{/if}
