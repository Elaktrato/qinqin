<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import BookView from './BookView.svelte';
	import ImportView from './ImportView.svelte';
	import FeedsView from './feeds/FeedsView.svelte';
	import StoryView from './story/StoryView.svelte';
	import Library from './Library.svelte';
	import SourceBrowser from './SourceBrowser.svelte';
	import VideoView from './video/VideoView.svelte';
	import { page } from '$app/state';
	import { parseAt, parseRoute, parseVideoAt } from './route';

	let { rest }: { rest: string } = $props();

	const route = $derived(parseRoute(rest));
	// A saved sentence's link (#280): the word's place in the chapter.
	const at = $derived(parseAt(page.url.searchParams.get('at')));
	// A video line's link (#554 stage 4): the line the video page opens at.
	const videoAt = $derived(parseVideoAt(page.url.searchParams.get('at')));
	// The part of the document title before "Reader".
	const viewTitle = $derived(
		route.view === 'book'
			? t('reader.docTitle.book')
			: route.view === 'sources'
				? t('reader.docTitle.sources')
				: route.view === 'import'
					? t('reader.docTitle.import')
					: route.view === 'feeds'
						? t('reader.docTitle.news')
						: route.view === 'story'
							? t('reader.docTitle.story')
							: route.view === 'video'
								? t('reader.docTitle.video')
								: ''
	);
</script>

<svelte:head>
	<title>{pageTitle(viewTitle, t('features.reader.title'))}</title>
</svelte:head>

{#if route.view === 'sources'}
	<SourceBrowser initial={page.url.searchParams.get('source')} />
{:else if route.view === 'import'}
	<ImportView />
{:else if route.view === 'feeds'}
	<FeedsView />
{:else if route.view === 'story'}
	<StoryView />
{:else if route.view === 'video'}
	<VideoView id={route.id} at={videoAt} />
{:else if route.view === 'book'}
	<BookView id={route.id} chapter={route.chapter} {at} />
{:else}
	<Library />
{/if}
