<script lang="ts">
	// News and feeds (/reader/feeds): the learner's own feeds and the suggested ones, or, with ?feed=, one feed's
	// articles. Feeds are read by the server when they are opened (docs/contracts/library/feeds.json); an article
	// becomes a library text when it is read. Reading needs the upload permission (#319), as a web page import does.
	import { page } from '$app/state';
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { PageHead } from '#lib/ui/index.ts';
	import WorkspaceLabel from '#lib/workspace/WorkspaceLabel.svelte';
	import { LIBRARY_HREF } from '../route';
	import { initialUploadLanguage } from '../uploadLanguage';
	import FeedArticles from './FeedArticles.svelte';
	import FeedsHome from './FeedsHome.svelte';
	import { feedParam } from './feeds';

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const language = $derived(initialUploadLanguage(workspace?.language ?? null));
	const allowed = $derived(session.permissions.can('uploadTexts'));
	const feed = $derived(feedParam(page.url.searchParams.get('feed')));
</script>

{#if workspace && language && allowed && feed !== null}
	{#key `${workspace.id} ${feed}`}<FeedArticles {workspace} url={feed} />{/key}
{:else}
	<div class="page-body feeds">
		<PageHead title={t('reader.feeds.title')} back={LIBRARY_HREF} backLabel={t('reader.sources.back')}>
			{#snippet actions()}
				{#if workspace}<WorkspaceLabel {workspace} list={session.workspaces.list} size={18} />{/if}
			{/snippet}
		</PageHead>
		{#if !workspace}
			<p class="hint">{t('reader.sources.chooseWorkspace')}</p>
		{:else if !language}
			<p class="hint">{t('reader.library.unsupported')}</p>
		{:else if !allowed}
			<p class="hint">{t('groups.permissions.off.uploadTexts')}</p>
		{:else}
			<p class="hint">{t('reader.feeds.intro', { language: languageLabel(language) })}</p>
			{#key workspace.id}<FeedsHome {workspace} {language} />{/key}
		{/if}
	</div>
{/if}

<style>
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
</style>
