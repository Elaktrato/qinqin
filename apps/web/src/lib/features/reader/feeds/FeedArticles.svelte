<script lang="ts">
	// One feed's articles (/reader/feeds?feed=): the feed as the server read it (kept there half an hour; Refresh
	// asks again), each article with its date, its summary and "Full text" when the feed carries the whole article,
	// and Read (into the library, then open it) or Open for one read before. Add keeps the feed in Your feeds.
	import { untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { ApiError } from '#lib/api/client.ts';
	import { importFeedItem, listBooks, readFeed } from '#lib/api/library.ts';
	import type { Book, FeedAnswer, FeedItem, Workspace } from '#lib/api/types.ts';
	import { useSession } from '#lib/context/context.ts';
	import { Button, IconButton, PageHead, StateNote, Tag } from '#lib/ui/index.ts';
	import { apiErrorMessage } from '../errors';
	import { FEEDS_HREF, bookHref, safeHttpUrl } from '../route';
	import { MAX_FEEDS, feedsPatch, readFeeds, withFeed } from './feedList';
	import { feedBooks, feedName } from './feeds';

	let { workspace, url }: { workspace: Workspace; url: string } = $props();
	const session = useSession();

	let feed = $state<FeedAnswer | null>(null);
	let loading = $state(true);
	let loadError = $state('');
	let books = $state<Record<string, Book>>({});
	let reading = $state<string | null>(null);
	let actionError = $state('');
	let status = $state('');
	let saving = $state(false);

	const feeds = $derived(readFeeds(workspace.settings));
	const saved = $derived(feeds.some((f) => f.url === url || (feed !== null && f.url === feed.url)));
	const title = $derived(feed ? feedName(feed.title, feed.url) : feedName('', url));
	const site = $derived(feed ? safeHttpUrl(feed.siteUrl) : '');

	// The latest load wins: an earlier answer never overwrites a later Refresh.
	let loadSeq = 0;

	async function load(refresh: boolean): Promise<void> {
		const seq = ++loadSeq;
		loading = true;
		loadError = '';
		try {
			const answer = await readFeed(url, refresh);
			if (seq === loadSeq) feed = answer;
		} catch (err) {
			if (seq === loadSeq) loadError = apiErrorMessage(err, 'feed');
		} finally {
			if (seq === loadSeq) loading = false;
		}
	}

	// Once per feed and workspace (the parent keys this view on both): saving the feed list replaces the workspace
	// object, which must not load the feed again.
	$effect(() => {
		const id = untrack(() => workspace.id);
		void untrack(() => load(false));
		let stale = false;
		listBooks(id).then(
			(list) => {
				if (!stale) books = feedBooks(list);
			},
			() => {
				// Only a hint: reading again answers 409 and opens the book.
			}
		);
		return () => {
			stale = true;
		};
	});

	async function read(item: FeedItem): Promise<void> {
		if (reading !== null || feed === null) return;
		reading = item.key;
		actionError = '';
		try {
			let book: Book | undefined;
			try {
				book = await importFeedItem(workspace.id, feed.url, item.key);
			} catch (err) {
				if (!(err instanceof ApiError && err.status === 409)) throw err;
				book = feedBooks(await listBooks(workspace.id))[item.key];
			}
			if (book) {
				books[item.key] = book;
				await goto(bookHref(book.id, 0));
			}
		} catch (err) {
			actionError = apiErrorMessage(err, 'feedImport');
		} finally {
			reading = null;
		}
	}

	async function keep(): Promise<void> {
		if (feed === null) return;
		const next = withFeed(feeds, { url: feed.url, title: feed.title });
		if (next === null) {
			actionError = t('reader.feeds.full', { max: MAX_FEEDS });
			return;
		}
		saving = true;
		actionError = '';
		try {
			await session.workspaces.setSettings(workspace.id, feedsPatch(next));
			status = t('reader.feeds.addedStatus', { name: title });
		} catch {
			actionError = t('reader.feeds.error.save');
		} finally {
			saving = false;
		}
	}

	function published(item: FeedItem): string {
		const when = Date.parse(item.published);
		return Number.isNaN(when) ? '' : formatDate(when, { dateStyle: 'medium' });
	}
</script>

<div class="page-body feed">
	<PageHead {title} back={FEEDS_HREF} backLabel={t('reader.feeds.close')}>
		{#snippet actions()}
			<IconButton
				icon="refresh"
				label={t('reader.feeds.refresh')}
				disabled={loading}
				onclick={() => load(true)}
			/>
		{/snippet}
	</PageHead>

	<p class="visually-hidden" role="status" aria-live="polite">{status}</p>
	{#if (feed && !saved) || site}
		<p class="keep">
			{#if feed && !saved}
				<Button variant="plain" disabled={saving} onclick={keep}>{t('reader.feeds.addThis')}</Button>
			{/if}
			{#if site}<a href={site} target="_blank" rel="noopener noreferrer">{t('reader.feeds.site')}</a>{/if}
		</p>
	{/if}
	{#if actionError}<p class="error" role="alert">{actionError}</p>{/if}

	{#if loading && feed === null}
		<p role="status" aria-live="polite">{t('reader.feeds.loading')}</p>
	{:else if loadError}
		<StateNote
			kind="error"
			layout="inline"
			text={loadError}
			action={{ label: t('reader.sources.retry'), onclick: () => load(false) }}
		/>
	{:else if feed && feed.items.length === 0}
		<p class="hint">{t('reader.feeds.empty')}</p>
	{:else if feed}
		<ul class="items" data-testid="feed-items">
			{#each feed.items as item (item.key)}
				{@const book = books[item.key]}
				{@const when = published(item)}
				<li>
					<div class="info">
						<strong class="title" lang={workspace.language}>
							{item.title || t('reader.feeds.untitled')}
						</strong>
						{#if when || item.full}
							<span class="meta">
								{#if when}<span>{when}</span>{/if}
								{#if item.full}<Tag>{t('reader.feeds.fullText')}</Tag>{/if}
							</span>
						{/if}
						{#if item.summary}<span class="summary" lang={workspace.language}>{item.summary}</span>{/if}
					</div>
					{#if book}
						<a class="open" href={bookHref(book.id, 0)}>{t('reader.sources.open')}</a>
					{:else}
						<Button variant="plain" disabled={reading !== null} onclick={() => read(item)}>
							{reading === item.key ? t('reader.feeds.adding') : t('reader.feeds.read')}
						</Button>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</div>

<style>
	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}

	.hint,
	.meta,
	.summary {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}

	.keep {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-4);
		margin: 0 0 var(--space-2);
	}

	.keep a {
		color: var(--reading-accent);
	}

	.items {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.items li {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: var(--space-3);
		min-height: var(--row-min);
		padding-block: var(--space-2);
		border-bottom: 1px solid var(--hair);
	}

	.info {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		min-width: 0;
	}

	.title {
		font-size: var(--font-size-m);
		overflow-wrap: anywhere;
	}

	.meta {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
	}

	.summary {
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}

	.open {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
		flex: none;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
