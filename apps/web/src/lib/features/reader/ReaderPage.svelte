<script lang="ts">
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import BookView from './BookView.svelte';
	import ImportView from './ImportView.svelte';
	import Library from './Library.svelte';
	import SourceBrowser from './SourceBrowser.svelte';
	import VideoView from './video/VideoView.svelte';
	import { page } from '$app/state';
	import { parseAt, parseRoute } from './route';

	let { rest }: { rest: string } = $props();

	const route = $derived(parseRoute(rest));
	// A saved sentence's link (#280): the word's place in the chapter.
	const at = $derived(parseAt(page.url.searchParams.get('at')));
	// The part of the document title before "Reader".
	const viewTitle = $derived(
		route.view === 'book'
			? 'Book'
			: route.view === 'sources'
				? 'Sources'
				: route.view === 'import'
					? 'Import'
					: route.view === 'video'
						? 'Video'
						: ''
	);
</script>

<svelte:head>
	<title>{pageTitle(viewTitle, 'Reader')}</title>
</svelte:head>

{#if route.view === 'sources'}
	<SourceBrowser initial={page.url.searchParams.get('source')} />
{:else if route.view === 'import'}
	<ImportView />
{:else if route.view === 'video'}
	<VideoView id={route.id} />
{:else if route.view === 'book'}
	<BookView id={route.id} chapter={route.chapter} {at} />
{:else}
	<Library />
{/if}
