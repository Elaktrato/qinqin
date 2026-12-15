<script lang="ts">
	// Look up from a photo (#467): the page of Search's camera button. The flow is lib/search/photo/PhotoLookup; this
	// page gives it the workspace and says when the workspace's language is not one it reads.
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import PhotoLookup from '#lib/search/photo/PhotoLookup.svelte';
	import { photoLookupLanguage } from '#lib/search/photo/photoLookup.ts';
	import { PageHead, StateNote } from '#lib/ui/index.ts';

	const session = useSession();
	const lang = $derived(session.workspaces.language);
	const workspaceId = $derived(session.workspaces.current?.id ?? null);
</script>

<svelte:head>
	<title>{pageTitle(t('search.photo.title'))}</title>
</svelte:head>

<div class="page-body photo-page">
	<PageHead title={t('search.photo.title')} back="/search" backLabel={t('search.backToDictionary')} />

	{#if lang === null || workspaceId === null}
		{#if session.workspaces.loaded}
			<StateNote kind="no-workspace" text={t('search.parts.noWorkspace')} />
		{/if}
	{:else if !photoLookupLanguage(lang)}
		<StateNote kind="empty" icon="camera" title={t('search.photo.title')} text={t('search.photo.unsupported')} />
	{:else}
		{#key workspaceId}
			<PhotoLookup {workspaceId} language={lang} />
		{/key}
	{/if}
</div>
