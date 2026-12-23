<script lang="ts">
	// The list part of News and feeds: Your feeds (open, remove, add one by its address or a site's) and the
	// suggested feeds of the workspace language with a level filter (open one, or add it to Your feeds). The list is
	// the workspace-settings key readerFeeds (./feedList.ts); an address is checked by reading it before it is kept.
	import { t } from '#lib/i18n/index.ts';
	import { listSources, readFeed, suggestedFeeds } from '#lib/api/library.ts';
	import type { SuggestedFeed, Workspace } from '#lib/api/types.ts';
	import { useSession } from '#lib/context/context.ts';
	import { Button, Field, IconButton, InlineChoice, SectionHeading, StateNote, Tag } from '#lib/ui/index.ts';
	import { apiErrorMessage } from '../errors';
	import { sourceTabHref } from '../route';
	import { GRADED_SOURCE, gradedServes } from '../graded/catalogue';
	import {
		MAX_FEEDS,
		feedsPatch,
		isFeedLevel,
		isHttpUrl,
		readFeeds,
		withFeed,
		withoutFeed,
		type FeedEntry
	} from './feedList';
	import { feedHref, feedName, levelsOf, suggestionsAt } from './feeds';
	import { LEVEL_KEYS } from './levels';

	let { workspace, language }: { workspace: Workspace; language: string } = $props();
	const session = useSession();

	const feeds = $derived(readFeeds(workspace.settings));

	let suggested = $state<SuggestedFeed[]>([]);
	let loading = $state(true);
	let loadError = $state('');
	let attempt = $state(0);
	let level = $state('all');

	let address = $state('');
	let addressError = $state('');
	let busy = $state(false);
	let actionError = $state('');
	let status = $state('');

	// The "Just starting?" link only where the graded readers have texts in this language; null (not known yet,
	// offline) keeps it, as the Read place keeps its Graded tile.
	let graded = $state<boolean | null>(null);
	$effect(() => {
		const lang = language;
		graded = null;
		let stale = false;
		listSources().then(
			(sources) => {
				if (!stale) graded = gradedServes(sources, lang);
			},
			() => {}
		);
		return () => {
			stale = true;
		};
	});

	$effect(() => {
		const lang = language;
		void attempt;
		loading = true;
		loadError = '';
		let stale = false;
		suggestedFeeds(lang).then(
			(list) => {
				if (stale) return;
				suggested = list;
				loading = false;
			},
			(err) => {
				if (stale) return;
				loadError = apiErrorMessage(err, 'list');
				loading = false;
			}
		);
		return () => {
			stale = true;
		};
	});

	const levels = $derived(levelsOf(suggested));
	const shown = $derived(suggestionsAt(suggested, level));

	async function save(next: FeedEntry[], done: string): Promise<boolean> {
		busy = true;
		actionError = '';
		try {
			await session.workspaces.setSettings(workspace.id, feedsPatch(next));
			status = done;
			return true;
		} catch {
			actionError = t('reader.feeds.error.save');
			return false;
		} finally {
			busy = false;
		}
	}

	async function add(entry: FeedEntry): Promise<void> {
		const next = withFeed(feeds, entry);
		if (next === null) {
			actionError = t('reader.feeds.full', { max: MAX_FEEDS });
			return;
		}
		await save(next, t('reader.feeds.addedStatus', { name: feedName(entry.title, entry.url) }));
	}

	async function addAddress(event: Event): Promise<void> {
		event.preventDefault();
		const url = address.trim();
		addressError = '';
		if (!isHttpUrl(url)) {
			addressError = t('reader.feeds.badAddress');
			return;
		}
		if (feeds.length >= MAX_FEEDS) {
			addressError = t('reader.feeds.full', { max: MAX_FEEDS });
			return;
		}
		busy = true;
		status = t('reader.feeds.checking');
		try {
			const feed = await readFeed(url);
			busy = false;
			if (
				await save(
					withFeed(feeds, { url: feed.url, title: feed.title }) ?? feeds,
					t('reader.feeds.addedStatus', { name: feedName(feed.title, feed.url) })
				)
			) {
				address = '';
			}
		} catch (err) {
			busy = false;
			status = '';
			addressError = apiErrorMessage(err, 'feed');
		}
	}

	function inFeeds(url: string): boolean {
		return feeds.some((f) => f.url === url);
	}
</script>

<p class="visually-hidden" role="status" aria-live="polite">{status}</p>
{#if actionError}<p class="error" role="alert">{actionError}</p>{/if}

<section aria-labelledby="your-feeds">
	<SectionHeading id="your-feeds" text={t('reader.feeds.yours')} />
	{#if feeds.length === 0}
		<p class="hint">{t('reader.feeds.noFeeds')}</p>
	{:else}
		<ul class="rows" data-testid="your-feeds">
			{#each feeds as feed (feed.url)}
				{@const name = feedName(feed.title, feed.url)}
				<li>
					<a class="name" href={feedHref(feed.url)} lang={feed.title ? language : undefined}>{name}</a>
					<IconButton
						icon="delete"
						label={t('reader.feeds.removeNamed', { name })}
						disabled={busy}
						onclick={() => save(withoutFeed(feeds, feed.url), t('reader.feeds.removedStatus', { name }))}
					/>
				</li>
			{/each}
		</ul>
	{/if}
	<form class="add" onsubmit={addAddress}>
		<div class="field">
			<Field
				label={t('reader.feeds.addressLabel')}
				hint={t('reader.feeds.addressHint')}
				type="url"
				inputmode="url"
				autocomplete="off"
				bind:value={address}
				error={addressError}
			/>
		</div>
		<Button variant="plain" type="submit" disabled={busy || !address.trim()}>{t('reader.feeds.addAddress')}</Button>
	</form>
</section>

<section aria-labelledby="suggested-feeds">
	<SectionHeading id="suggested-feeds" text={t('reader.feeds.suggested')} />
	{#if loading}
		<p role="status" aria-live="polite">{t('reader.feeds.loadingSuggested')}</p>
	{:else if loadError}
		<StateNote
			kind="error"
			layout="inline"
			text={loadError}
			action={{ label: t('reader.sources.retry'), onclick: () => attempt++ }}
		/>
	{:else if suggested.length === 0}
		<p class="hint">{t('reader.feeds.noSuggested')}</p>
	{:else}
		{#if levels.length > 1}
			<InlineChoice
				label={t('reader.feeds.level')}
				bind:value={level}
				options={[
					{ value: 'all', label: t('reader.feeds.allLevels') },
					...levels.map((l) => ({ value: l, label: t(LEVEL_KEYS[l]) }))
				]}
			/>
		{/if}
		<ul class="rows" data-testid="suggested-feeds">
			{#each shown as s (s.id)}
				<li>
					<div class="info">
						<a class="name" href={feedHref(s.url)} lang={s.language}>{s.name}</a>
						<span class="meta">
							{#if isFeedLevel(s.level)}<Tag>{t(LEVEL_KEYS[s.level])}</Tag>{/if}
							{#if s.levelHint}<span>{s.levelHint}</span>{/if}
						</span>
					</div>
					{#if inFeeds(s.url)}
						<span class="meta">{t('reader.feeds.inYourFeeds')}</span>
					{:else}
						<Button variant="plain" disabled={busy} onclick={() => add({ url: s.url, title: s.name })}>
							{t('reader.feeds.add')}
						</Button>
					{/if}
				</li>
			{/each}
		</ul>
		{#if graded !== false && (level === 'beginner' || !levels.includes('beginner'))}
			<p class="hint">
				{t('reader.feeds.gradedHint')} <a href={sourceTabHref(GRADED_SOURCE)}>{t('reader.feeds.gradedLink')}</a>
			</p>
		{/if}
	{/if}
	<p class="hint">{t('reader.feeds.suggestedNote')}</p>
</section>

<style>
	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}

	section {
		margin-top: var(--space-6);
	}

	.hint,
	.meta {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}

	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.rows li {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: var(--space-3);
		min-height: var(--row-min);
		padding-block: var(--space-2);
		border-bottom: 1px solid var(--hair);
	}

	.info {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		min-width: 0;
	}

	.meta {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
	}

	.name {
		font-size: var(--font-size-m);
		font-weight: var(--weight-bold);
		color: var(--reading-accent);
		overflow-wrap: anywhere;
	}

	.add {
		display: flex;
		gap: var(--space-2);
		align-items: end;
		margin-top: var(--space-3);
	}

	.field {
		flex: 1 1 18rem;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
