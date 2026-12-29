<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { onMount } from 'svelte';
	import { ApiError } from '#lib/api/client.ts';
	import {
		SOURCE_SEARCH_LIMIT,
		browseSource,
		importFromSource,
		listBooks,
		listSources,
		searchSource
	} from '#lib/api/library.ts';
	import type { Book, SourceInfo, SourceResult } from '#lib/api/types.ts';
	import { goto } from '$app/navigation';
	import GradedPanel from './graded/GradedPanel.svelte';
	import { GRADED_SOURCE } from './graded/catalogue';
	import AudiobooksPanel from './audiobooks/AudiobooksPanel.svelte';
	import { AUDIOBOOK_SOURCE } from './audiobooks/bookRecording.svelte';
	import WorkspaceLabel from '#lib/workspace/WorkspaceLabel.svelte';
	import { languageLabel } from '#lib/languages/index.ts';
	import { browseSeed, shuffleSeed } from './browse';
	import { apiErrorMessage } from './errors';
	import { libraryKey } from './libraryKey';
	import { BOOKS_SOURCE, LIBRARY_HREF, bookHref } from './route';
	import { resultCountText, sourceListNote, sourceNote } from './sourceResults';
	import { Button, PageHead, SearchField, SectionHeading, StateNote, SwitchRow, Tabs } from '#lib/ui/index.ts';
	import { useSession } from '#lib/context/context.ts';

	// initial: the source tab a link asked for (?source=, #362), when the server lists it.
	let { initial = null }: { initial?: string | null } = $props();

	const session = useSession();

	// Imports go to the selected workspace's library, and only works in its
	// language can be imported there.
	const workspace = $derived(session.workspaces.current);
	const workspaceId = $derived(workspace?.id ?? null);
	const language = $derived(workspace?.language ?? '');

	let sources = $state<SourceInfo[]>([]);
	// Set once the user picks a tab: from then on their choice is kept.
	let userPicked = false;
	let active = $state('');
	let sourcesError = $state('');
	let loadingSources = $state(true);

	let query = $state('');
	let results = $state<SourceResult[]>([]);
	let searched = $state(false);
	let searching = $state(false);
	let searchError = $state('');
	let showAll = $state(false);
	let requestCounter = 0;

	// The browse assortment of the active source: today's, until Shuffle.
	let seed = $state(browseSeed(new Date(), session.zone.day()));
	let suggestions = $state<SourceResult[]>([]);
	let browsing = $state(false);
	let browseError = $state('');
	let browseCounter = 0;
	// Bumped by Retry: asks for the same assortment again.
	let browseAttempt = $state(0);

	// Works in a library, by libraryKey (workspace, source, id): the book,
	// or null when the server said it was already there (409).
	let inLibrary = $state<Record<string, Book | null>>({});
	let importing = $state<string | null>(null);
	let importError = $state('');
	let importStatus = $state('');

	// Only the sources that hold texts in the workspace language get a tab
	// (Aozora Bunko only for Japanese); a source the server lists without
	// languages stays, and so does every source until a workspace is known.
	const shown = $derived(
		language ? sources.filter((s) => s.languages.length === 0 || s.languages.includes(language)) : sources
	);
	const activeSource = $derived(shown.find((s) => s.id === active) ?? null);
	// The graded readers (#231) list their whole catalogue instead of search and suggestions.
	const graded = $derived(active === GRADED_SOURCE);
	// The audiobooks shelf lists its whole shelf the same way.
	const audiobooks = $derived(active === AUDIOBOOK_SOURCE);
	// The server names its sources in English; the others are proper names, the graded readers and the audiobooks
	// are ours to translate.
	const sourceName = (source: { id: string; name: string }): string =>
		source.id === GRADED_SOURCE
			? t('reader.graded.title')
			: source.id === AUDIOBOOK_SOURCE
				? t('reader.audiobooks.title')
				: source.name;
	// The books of the shown shelf (graded readers or audiobooks) in the workspace, by their id on the shelf.
	const gradedBooks = $derived.by(() => {
		const out: Record<string, Book | null> = {};
		if (workspaceId === null) return out;
		const prefix = libraryKey(workspaceId, active, '');
		for (const [key, book] of Object.entries(inLibrary)) {
			if (key.startsWith(prefix)) out[key.slice(prefix.length)] = book;
		}
		return out;
	});
	// The shelf text being added: the panel disables Read meanwhile.
	const gradedBusy = $derived.by(() => {
		if (importing === null || workspaceId === null) return null;
		const prefix = libraryKey(workspaceId, active, '');
		return importing.startsWith(prefix) ? importing.slice(prefix.length) : null;
	});
	const servesLanguage = $derived(!!activeSource && !!language && activeSource.languages.includes(language));
	// The older-spelling line above the list (Gutenberg's Portuguese books, #735).
	const listNote = $derived(servesLanguage ? sourceListNote(active, language) : '');
	const visible = $derived(showAll ? results : results.filter((r) => !r.language || r.language === language));
	const showingSearch = $derived(searched || searching);

	async function loadSources(): Promise<void> {
		loadingSources = true;
		sourcesError = '';
		try {
			sources = await listSources();
			if (!userPicked && initial !== null && shown.some((s) => s.id === initial)) {
				active = initial;
				userPicked = true;
			} else if (!userPicked && initial === BOOKS_SOURCE) {
				// The Reader's Libraries tile, beside its own Graded tile: the first library of books that is not them.
				const books = shown.find((s) => s.id !== GRADED_SOURCE && s.languages.includes(language));
				if (books) {
					active = books.id;
					userPicked = true;
				}
			}
			// A retry keeps the tab the user picked, if that source is still there.
			if (!userPicked || !shown.some((s) => s.id === active)) {
				const lang = language;
				active = (shown.find((s) => s.languages.includes(lang)) ?? shown[0])?.id ?? '';
			}
		} catch (err) {
			sourcesError = apiErrorMessage(err, 'list');
		} finally {
			loadingSources = false;
		}
	}

	onMount(loadSources);

	// Until the user picks a tab, the first source with texts in the
	// workspace language is shown (the workspace list may load after the
	// sources, and the header may switch the workspace). A picked tab that
	// the new workspace language hides gives way the same.
	$effect(() => {
		const lang = language;
		if (shown.length === 0) return;
		if (userPicked && shown.some((s) => s.id === active)) return;
		const match = shown.find((s) => s.languages.includes(lang)) ?? shown[0];
		if (match && match.id !== active) {
			active = match.id;
			seed = browseSeed(new Date(), session.zone.day());
			clearSearch();
		}
	});

	// The works already in this workspace's library show "In library".
	$effect(() => {
		const id = workspaceId;
		if (id === null) return;
		let stale = false;
		listBooks(id).then(
			(books) => {
				if (stale) return;
				for (const book of books) {
					const key = libraryKey(id, book.source, book.sourceId);
					if (!(key in inLibrary)) inLibrary[key] = book;
				}
			},
			() => {
				// Only a hint: importing still answers 409 for a duplicate.
			}
		);
		return () => {
			stale = true;
		};
	});

	// Suggestions of the active source in the workspace language.
	$effect(() => {
		const source = active;
		const lang = language;
		const s = seed;
		void browseAttempt;
		const ok = servesLanguage;
		const ticket = ++browseCounter;
		suggestions = [];
		browseError = '';
		if (!source || !ok || source === GRADED_SOURCE || source === AUDIOBOOK_SOURCE) {
			browsing = false;
			return;
		}
		browsing = true;
		browseSource(source, { language: lang, seed: s }).then(
			(found) => {
				if (ticket !== browseCounter) return;
				suggestions = found;
				browsing = false;
			},
			(err) => {
				if (ticket !== browseCounter) return;
				browseError = apiErrorMessage(err, 'browse');
				browsing = false;
			}
		);
	});

	function clearSearch(): void {
		results = [];
		searched = false;
		searchError = '';
		requestCounter++; // drop any in-flight search
		searching = false;
	}

	function pick(id: string): void {
		userPicked = true;
		if (id === active) return;
		active = id;
		seed = browseSeed(new Date(), session.zone.day());
		importError = '';
		clearSearch();
	}

	async function search(event: Event): Promise<void> {
		event.preventDefault();
		const q = query.trim();
		if (!q || !active) return;
		const ticket = ++requestCounter;
		searching = true;
		searchError = '';
		importError = '';
		try {
			const found = await searchSource(active, q);
			if (ticket !== requestCounter) return;
			results = found;
			searched = true;
		} catch (err) {
			if (ticket !== requestCounter) return;
			results = [];
			searched = true;
			searchError = apiErrorMessage(err, 'search');
		} finally {
			if (ticket === requestCounter) searching = false;
		}
	}

	async function doImport(result: SourceResult): Promise<void> {
		const id = workspaceId;
		if (importing !== null || id === null) return;
		const source = active;
		const key = libraryKey(id, source, result.sourceId);
		importing = key;
		importError = '';
		importStatus = '';
		try {
			inLibrary[key] = await importFromSource(source, result.sourceId, id);
			importStatus = t('reader.sources.imported', { title: result.title });
		} catch (err) {
			if (err instanceof ApiError && err.status === 409) {
				inLibrary[key] = null;
				importStatus = t('reader.sources.already', { title: result.title });
			} else {
				importError = apiErrorMessage(err, 'import');
			}
		} finally {
			importing = null;
		}
	}
	/**
	 * readGraded adds a graded text to the workspace's library and opens it; a text that is already there (409) is
	 * looked up in the library and opened.
	 */
	async function readGraded(text: { id: string; title: string }, source: string = GRADED_SOURCE): Promise<void> {
		const id = workspaceId;
		if (importing !== null || id === null) return;
		const key = libraryKey(id, source, text.id);
		importing = key;
		importError = '';
		importStatus = '';
		try {
			let book: Book | null;
			try {
				book = await importFromSource(source, text.id, id);
			} catch (err) {
				if (!(err instanceof ApiError && err.status === 409)) throw err;
				book = (await listBooks(id)).find((b) => b.source === source && b.sourceId === text.id) ?? null;
			}
			inLibrary[key] = book;
			if (book) await goto(bookHref(book.id, 0));
			else importStatus = t('reader.sources.already', { title: text.title });
		} catch (err) {
			importError = apiErrorMessage(err, 'import');
		} finally {
			importing = null;
		}
	}
	// Hidden romanisation (#284).
	const roman = useRomanisation();
</script>

{#snippet work(result: SourceResult)}
	{@const key = workspaceId === null ? '' : libraryKey(workspaceId, active, result.sourceId)}
	{@const done = key !== '' && key in inLibrary}
	{@const other = !!result.language && result.language !== language}
	{@const spelling = sourceNote(active, result.language)}
	<li>
		<div class="info">
			<strong class="title" lang={result.language || undefined}>{result.title}</strong>
			<span class="meta">
				<span lang={result.language || undefined}>
					{result.author || t('reader.library.unknownAuthor')}
				</span>{result.language ? ` · ${languageLabel(result.language)}` : ''}{result.note
					? ` · ${result.note}`
					: ''}{spelling ? ` · ${spelling}` : ''}
			</span>
			{#if result.reading && roman.text(result.reading, result.language ?? '')}
				<span class="reading">
					<Msg key="reader.sources.matchedReading" args={{ reading: result.reading }}>
						{#snippet reading(text: string)}<span lang={result.language || undefined}>
								{text}
							</span>{/snippet}
					</Msg>
				</span>
			{/if}
		</div>
		{#if done}
			<span class="in-library">
				<span class="meta">{t('reader.sources.inLibrary')}</span>
				{#if inLibrary[key]}
					<a href={bookHref(inLibrary[key]!.id, 0)}>{t('reader.sources.open')}</a>
				{/if}
			</span>
		{:else if other}
			<span class="meta">{t('reader.sources.needs', { language: languageLabel(result.language) })}</span>
		{:else}
			<Button
				variant="plain"
				disabled={importing !== null || workspaceId === null}
				onclick={() => doImport(result)}
			>
				{importing === key ? t('reader.sources.importing') : t('reader.sources.import')}
			</Button>
		{/if}
	</li>
{/snippet}

<!-- #362 part 2 (SourcesSearch board): the head with the workspace, the libraries as underline tabs, a search
     field, the suggestions under their heading with Shuffle as a quiet action, each book a row with Add (or Open it)
     as accent text, the attribution at the foot. -->
<div class="page-body sources">
	<PageHead title={t('reader.sources.title')} back={LIBRARY_HREF} backLabel={t('reader.sources.back')}>
		{#snippet actions()}
			{#if workspace}<WorkspaceLabel {workspace} list={session.workspaces.list} size={18} />{/if}
		{/snippet}
	</PageHead>
	{#if workspace}
		<p class="hint">{t('reader.sources.importsGo', { language: languageLabel(language) })}</p>
	{/if}

	{#if loadingSources}
		<p>{t('reader.sources.loading')}</p>
	{:else if sourcesError}
		<StateNote
			kind="error"
			layout="inline"
			text={sourcesError}
			action={{ label: t('reader.sources.retry'), onclick: loadSources }}
		/>
	{:else if shown.length === 0}
		<p>{t('reader.sources.none')}</p>
	{:else}
		<Tabs
			label={t('reader.sources.tabs')}
			tabs={shown.map((source) => ({ id: source.id, label: sourceName(source) }))}
			selected={active}
			onselect={(id) => pick(id)}
			scroll
		>
			{#snippet panel()}
				<div class="panel">
					<p class="visually-hidden" role="status" aria-live="polite">{importStatus}</p>
					{#if importError}
						<p class="error" role="alert">{importError}</p>
					{/if}
					{#if graded}
						<GradedPanel {language} books={gradedBooks} busy={gradedBusy} onread={readGraded} />
					{:else if audiobooks}
						<AudiobooksPanel
							{language}
							books={gradedBooks}
							busy={gradedBusy}
							onread={(b) => readGraded(b, AUDIOBOOK_SOURCE)}
						/>
					{:else}
						<form onsubmit={search} role="search">
							<div class="query">
								<SearchField
									label={activeSource
										? t('reader.sources.searchNamed', { name: sourceName(activeSource) })
										: t('reader.sources.searchSource')}
									id="source-query"
									data-testid="source-search"
									placeholder={t('reader.sources.placeholder')}
									bind:value={query}
								/>
							</div>
							<Button variant="plain" type="submit" disabled={searching || !query.trim()}>
								{t('reader.sources.search')}
							</Button>
							{#if showingSearch}
								<Button variant="plain" onclick={clearSearch}>
									{t('reader.sources.backToSuggestions')}
								</Button>
							{/if}
						</form>
						{#if listNote}
							<p class="hint">{listNote}</p>
						{/if}

						{#if showingSearch}
							<section aria-labelledby="results-heading">
								<h2 id="results-heading" class="visually-hidden">{t('reader.sources.results')}</h2>
								<SwitchRow label={t('reader.sources.allLanguages')} bind:checked={showAll} />
								<p role="status" aria-live="polite">
									{#if searching}{t(
											'reader.sources.searching'
										)}{:else if searched && !searchError}{resultCountText(
											visible.length,
											results.length,
											SOURCE_SEARCH_LIMIT
										)}{/if}
								</p>
								{#if searchError}
									<p class="error" role="alert">{searchError}</p>
								{/if}
								<ul class="results">
									{#each visible as result (result.sourceId)}
										{@render work(result)}
									{/each}
								</ul>
							</section>
						{:else}
							<section aria-labelledby="browse-heading">
								<SectionHeading id="browse-heading" text={t('reader.sources.suggestions')}>
									{#snippet actions()}
										{#if servesLanguage}
											<Button
												variant="plain"
												onclick={() => (seed = shuffleSeed())}
												disabled={browsing}
											>
												{t('reader.sources.shuffle')}
											</Button>
										{/if}
									{/snippet}
								</SectionHeading>
								{#if !workspace}
									<p class="hint">{t('reader.sources.chooseWorkspace')}</p>
								{:else if !servesLanguage}
									<p class="hint">
										{t('reader.sources.noTexts', {
											source: activeSource === null ? '' : sourceName(activeSource),
											language: languageLabel(language)
										})}
									</p>
								{:else if browsing}
									<p role="status" aria-live="polite">
										{t('reader.sources.loadingSuggestions')}
									</p>
								{:else if browseError}
									<StateNote
										kind="error"
										layout="inline"
										text={browseError}
										action={{ label: t('reader.sources.retry'), onclick: () => browseAttempt++ }}
									/>
								{:else if suggestions.length === 0}
									<p class="hint">
										{t('reader.sources.noSuggestions')}
									</p>
								{:else}
									<ul class="results">
										{#each suggestions as result (result.sourceId)}
											{@render work(result)}
										{/each}
									</ul>
								{/if}
							</section>
						{/if}
					{/if}
				</div>
			{/snippet}
		</Tabs>
	{/if}

	<p class="attribution">
		{t('reader.sources.attribution')}
	</p>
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

	.hint {
		color: var(--readable-muted);
	}

	.panel {
		padding-top: var(--space-4);
	}

	form {
		display: flex;
		gap: var(--space-2);
		align-items: end;
		margin-bottom: var(--space-4);
	}

	.query {
		flex: 1 1 18rem;
	}

	.results {
		list-style: none;
		padding: 0;
	}

	.results {
		margin: 0;
	}

	.results li {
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

	.title {
		font-size: var(--font-size-m);
		overflow-wrap: anywhere;
	}

	.meta,
	.attribution,
	.reading {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.in-library {
		display: inline-flex;
		flex-direction: column;
		align-items: flex-end;
		gap: var(--space-1);
		flex: none;
	}

	.in-library a {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
	}

	.attribution {
		margin-top: var(--space-6);
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
