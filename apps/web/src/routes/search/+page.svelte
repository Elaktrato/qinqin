<script lang="ts">
	// The Dictionary place (#361; Dictionary, DictionaryMany and SearchAll boards; design §12): the search field with
	// draw, underline tabs All / Words / Characters / My notes, then the sections the search rules give
	// (lib/search/dictionaryView): a pinyin word shows words only; a syllable groups by tone with the character strip
	// (yours first); a character that is a part of others adds the characters built with it. Rows carry the mastery
	// ring and the tags. On a wide screen the chosen entry opens beside the list (master–detail); on a phone it opens
	// in place and Back returns to the list.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { searchOrOffline } from '#lib/offline/fallback.ts';
	import type { Scheme, SearchHit } from '#lib/api/types.ts';
	import { recordLookup } from '#lib/lookups/sink.ts';
	import { getSchemes } from '#lib/api/schemes.ts';
	import { getEntryRanks } from '#lib/api/frequency.ts';
	import { fetchComponents } from '#lib/api/components.ts';
	import { fetchCharacters } from '#lib/api/characters.ts';
	import {
		clearFilters,
		filtersFromParams,
		hasFilters,
		kindOfTab,
		reconcileFilters,
		schemesForLanguage,
		searchHref,
		selectedFromParams,
		serverKind,
		setLevel,
		setScheme,
		submitHref,
		tabOf,
		toneFromParams,
		type SearchFilters
	} from '#lib/search/searchFilters.ts';
	import { builtWith, dictionaryView, hitTags, queryShape, type BuiltWithChar, type DictionaryTab } from '#lib/search/dictionaryView.ts';
	import { firstGloss } from '#lib/search/rowText.ts';
	import { onMount, tick } from 'svelte';
	import { listLanguages } from '#lib/api/languages.ts';
	import { dictionaryHint } from '#lib/languages/coverage.ts';
	import { hiddenDictionaries } from '#lib/workspace/dictionaryVisibility.ts';
	import { languageLabel, usesHan } from '#lib/languages/index.ts';
	import { FRAME_PHONE_BREAKPOINT, PHONE_MEDIA_QUERY } from '#lib/frame/breakpoint.ts';
	import { readingLang, studyLang } from '#lib/i18n/lang.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { markedSyllable, type Tone } from '#lib/exercises/tones.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { partsHref } from '#lib/radicals/url.ts';
	import { loadStudyHistory } from '#lib/studycore/data.ts';
	import { activeWeights } from '#lib/studycore/readModel.ts';
	import { contextForData } from '#lib/studycore/currentContext.ts';
	import { masteryForChars } from '#lib/studycore/mastery.ts';
	import { decksContaining } from '#lib/entry/decks.ts';
	import { masteryIndex, NOT_STUDIED, type RingValue } from '#lib/entry/entryMastery.ts';
	import { loadNotes } from '#lib/notes/store.ts';
	import { charStage } from '#lib/stages/stages.ts';
	import Button from '#lib/ui/Button.svelte';
	import CharTile from '#lib/ui/CharTile.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import InlineChoice from '#lib/ui/InlineChoice.svelte';
	import Menu from '#lib/ui/Menu.svelte';
	import MenuItem from '#lib/ui/MenuItem.svelte';
	import SearchField from '#lib/ui/SearchField.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import Skeleton from '#lib/ui/Skeleton.svelte';
	import StageMark from '#lib/ui/StageMark.svelte';
	import Notice from '#lib/ui/Notice.svelte';
	import StateNote from '#lib/ui/StateNote.svelte';
	import Tabs from '#lib/ui/Tabs.svelte';
	import WordRow from '#lib/ui/WordRow.svelte';
	import OwnResults from '#lib/search/own/OwnResults.svelte';
	import EntryView from '#lib/entry/EntryView.svelte';
	import { useApp, useSession } from '#lib/context/context.ts';
	const session = useSession();
	const app = useApp();
	const roman = useRomanisation();

	// The server's default result cap (lexicon.defaultSearchLimit).
	const RESULT_CAP = 50;
	// The character strip and the built-with marks show at most this many.
	const STRIP_MAX = 8;
	const TAB_LABEL: Record<DictionaryTab, MessageKey> = {
		all: 'search.tabs.all',
		words: 'search.tabs.words',
		characters: 'search.tabs.characters',
		notes: 'search.tabs.notes'
	};
	const BUILT_MAX = 24;

	let query = $state('');
	let hits = $state<SearchHit[]>([]);
	let loading = $state(false);
	let error = $state('');
	// The hits came from the dictionaries kept on this device (#455): the server could not be reached.
	let offlineHits = $state(false);
	let searched = $state(false);
	// The query whose results are shown, so the retry button and the empty state refer to it after the input changes.
	let activeQuery = $state('');

	const lang = $derived(session.workspaces.language);
	const workspaceId = $derived(session.workspaces.current?.id ?? null);
	const hidden = $derived(hiddenDictionaries(session.workspaces.current));
	const urlQuery = $derived(page.url.searchParams.get('q') ?? '');
	const selected = $derived(selectedFromParams(page.url.searchParams));
	const filters = $derived(filtersFromParams(page.url.searchParams));
	const tab = $derived(tabOf(filters));
	const urlTone = $derived(toneFromParams(page.url.searchParams));
	// The URL's e is the detail's entry even when the visible hits do not contain it; a preview fills in otherwise.
	const detailId = $derived(selected ?? (tab === 'notes' ? null : (hits[0]?.id ?? null)));
	let titledEntry = $state<{ id: number; written: string } | null>(null);
	const titleWord = $derived(selected !== null && titledEntry?.id === selected ? titledEntry.written : '');

	function titled(written: string): void {
		if (selected === null || detailId !== selected) return;
		titledEntry = { id: detailId, written };
	}

	// What the person studies, for the rings, the strip order and the own tags (signed in with a workspace only).
	let rings = $state.raw<Map<number, RingValue>>(new Map());
	let ranks = $state.raw<Map<number, number>>(new Map());
	let decks = $state.raw<Map<number, number>>(new Map());
	let notes = $state.raw<Set<number>>(new Set());
	let built = $state.raw<{ part: string; chars: (BuiltWithChar & { stage: ReturnType<typeof charStage> })[]; total: number } | null>(null);

	const shape = $derived(queryShape(activeQuery, lang ?? ''));
	const view = $derived(
		dictionaryView(hits, shape, { tab, tone: urlTone, mastery: (h) => rings.get(h.id)?.value ?? 0 })
	);
	// The rows in the order they are shown: the list's roving tab stop and arrow keys follow it.
	const rows = $derived([
		...(view.showWords ? view.words : []),
		...(view.showCharacters && view.mode !== 'syllable' ? view.characters : [])
	]);

	let requestSeq = 0;

	let activeId = $state<number | null>(null);
	let focusDetail = $state(false);
	let lastSelected: number | null = null;

	$effect(() => {
		const ids = rows.map((h) => h.id);
		if (activeId === null || !ids.includes(activeId)) activeId = ids[0] ?? null;
	});

	// Leaving a selection (Back to results) remembers its row; focus waits until the list is back.
	let returnFocusId = $state<number | null>(null);
	$effect(() => {
		const id = selected;
		if (id !== null) {
			lastSelected = id;
			returnFocusId = null;
			return;
		}
		if (lastSelected === null) return;
		returnFocusId = lastSelected;
		lastSelected = null;
		focusDetail = false;
	});
	$effect(() => {
		const id = returnFocusId;
		const busy = loading;
		const present = rows.some((h) => h.id === id);
		if (id === null || busy || selected !== null || !present) return;
		void tick().then(() => {
			if (returnFocusId !== id || loading || selected !== null) return;
			const row = document.getElementById(`hit-row-${id}`);
			if (row === null) return;
			returnFocusId = null;
			activeId = id;
			row.focus();
		});
	});

	function rowKeys(event: KeyboardEvent): void {
		const key = event.key;
		if (key !== 'ArrowDown' && key !== 'ArrowUp' && key !== 'Home' && key !== 'End') return;
		const target = event.target instanceof Element ? event.target.closest('[data-row-id]') : null;
		const current = Number(target?.getAttribute('data-row-id') ?? activeId);
		const index = rows.findIndex((h) => h.id === current);
		if (index < 0) return;
		event.preventDefault();
		const next =
			key === 'Home'
				? 0
				: key === 'End'
					? rows.length - 1
					: key === 'ArrowDown'
						? Math.min(index + 1, rows.length - 1)
						: Math.max(index - 1, 0);
		const id = rows[next]?.id;
		if (id === undefined) return;
		activeId = id;
		document.getElementById(`hit-row-${id}`)?.focus();
	}

	let allSchemes = $state<Scheme[]>([]);
	let schemesFailed = $state(false);
	const schemes = $derived(schemesForLanguage(allSchemes, lang));
	let schemesLoaded = $state(false);
	let wide = $state(true);
	const levelText = $derived(t('search.filters.levelMenu', { level: filters.level || t('search.filters.anyLevel') }));

	let installedCodes = $state<Set<string> | null>(null);
	const noDictionary = $derived(lang !== null && installedCodes !== null && !installedCodes.has(lang.toLowerCase()));

	onMount(() => {
		let media: MediaQueryList | null = null;
		const change = (e: MediaQueryListEvent): void => {
			wide = e.matches;
		};
		if (typeof window.matchMedia === 'function') {
			media = window.matchMedia(`(min-width: ${FRAME_PHONE_BREAKPOINT}px)`);
			wide = media.matches;
			media.addEventListener('change', change);
		}
		listLanguages().then(
			(list) => (installedCodes = new Set(list.filter((l) => l.installed).map((l) => l.code.toLowerCase()))),
			() => {}
		);
		getSchemes().then(
			(list) => {
				allSchemes = list;
				schemesLoaded = true;
			},
			() => (schemesFailed = true)
		);
		return () => media?.removeEventListener('change', change);
	});

	// Tabs and the level act on the committed search (the URL query), never on text still being typed.
	function filterHrefOf(next: SearchFilters, tone: number | null = null): string {
		return searchHref(urlQuery.trim(), next, selected, tone);
	}
	function applyFilters(next: SearchFilters): void {
		goto(filterHrefOf(next, urlTone), { reset: false }).catch(() => {});
	}

	const tabs = $derived(
		(['all', 'words', 'characters', 'notes'] as DictionaryTab[]).map((id) => ({
			id,
			label: t(TAB_LABEL[id]),
			href: filterHrefOf({ ...filters, kind: kindOfTab(id) }, id === 'all' || id === 'words' ? urlTone : null)
		}))
	);

	// The tone choice of a syllable: All, then each tone the results have, written with its mark (gū, gú, …).
	const toneOptions = $derived(
		view.mode === 'syllable'
			? [
					{ value: '0', label: t('search.tone.all') },
					...view.tones.map((tone) => ({
						value: String(tone),
						label: tone === 5 ? t('search.tone.neutral') : markedSyllable(shape.kind === 'syllable' ? shape.syllables[0].plain : '', tone)
					}))
				]
			: []
	);
	let toneValue = $state('0');
	$effect(() => {
		toneValue = String(view.tone ?? 0);
	});
	function chooseTone(value: string): void {
		goto(searchHref(urlQuery.trim(), filters, selected, Number(value)), { reset: false }).catch(() => {});
	}

	// After a workspace/language switch, a scheme or level of another language must not stay as a hidden filter.
	$effect(() => {
		if (!schemesLoaded || lang === null) return;
		const next = reconcileFilters(filters, schemes);
		if (next !== filters) {
			goto(filterHrefOf(next, urlTone), { replace: true, reset: false }).catch(() => {});
		}
	});

	// Opening a result is the look-up (#72): it goes to the lookup history of the current workspace.
	function openedHit(entryId: number): void {
		recordLookup(session.lookups.recorder, session.workspaces.current?.id, { entryId, source: 'search' });
	}

	/** Choosing a result: desktop replaces the entry in place; a phone pushes, so Back returns to the list. */
	function choose(event: MouseEvent, entryId: number): void {
		if (event.type === 'auxclick' || event.button === 1 || event.metaKey || event.ctrlKey || event.shiftKey) {
			openedHit(entryId);
			return;
		}
		event.preventDefault();
		openedHit(entryId);
		activeId = entryId;
		const isWide = typeof window.matchMedia !== 'function' || !window.matchMedia(PHONE_MEDIA_QUERY).matches;
		focusDetail = !isWide;
		void goto(searchHref(activeQuery, filters, entryId, urlTone), { replace: isWide, reset: !isWide });
	}

	const announcement = $derived.by(() => {
		if (loading || error || !searched || tab === 'notes') return '';
		if (hits.length === 0) return t('search.noResults', { query: activeQuery });
		return t('search.resultsAnnounce', { count: hits.length, query: activeQuery });
	});

	async function runSearch(q: string, language: string, f: SearchFilters): Promise<void> {
		const seq = ++requestSeq;
		activeQuery = q;
		searched = true;
		loading = true;
		error = '';
		try {
			const answer = await searchOrOffline(
				language,
				q,
				{
					kind: serverKind(f) || undefined,
					scheme: f.scheme || undefined,
					level: f.level || undefined
				},
				(l, text, opts) => session.offlineDictionaries.search(l, text, opts)
			);
			if (seq !== requestSeq) return;
			hits = answer.hits;
			offlineHits = answer.offline;
		} catch (err) {
			if (seq !== requestSeq) return;
			hits = [];
			offlineHits = false;
			error = errorText(err, t('search.failed'));
		} finally {
			if (seq === requestSeq) loading = false;
		}
	}

	function submit(event: SubmitEvent): void {
		event.preventDefault();
		const q = query.trim();
		query = q;
		const href = submitHref(q, filters);
		// The same search again does not change the URL: treat it as a refresh instead of a silent no-op.
		if (q && lang && href === page.url.pathname + page.url.search) {
			void runSearch(q, lang, filters);
			return;
		}
		goto(href).catch(() => {});
	}

	function retry(): void {
		if (lang && activeQuery) void runSearch(activeQuery, lang, filters);
	}

	// The URL is the source of truth for the query: the input mirrors it.
	$effect(() => {
		query = urlQuery;
	});

	// Search whenever the URL query, the server filters or the workspace language change (not the tone or My notes).
	const searchKey = $derived(`${urlQuery.trim()}\n${serverKind(filters)}\n${filters.scheme}\n${filters.level}\n${lang ?? ''}`);
	$effect(() => {
		void searchKey;
		const q = urlQuery.trim();
		const language = lang;
		const f = filtersFromParams(page.url.searchParams);
		if (!q || !language) {
			requestSeq++;
			hits = [];
			offlineHits = false;
			activeQuery = q;
			loading = false;
			error = '';
			searched = false;
			return;
		}
		void runSearch(q, language, f);
	});

	// The person's study state for the shown hits: rings (stage module), frequency ranks, decks and notes. Each part
	// is optional: a failure leaves it out.
	$effect(() => {
		const list = hits;
		const ws = workspaceId;
		const language = lang;
		rings = new Map();
		ranks = new Map();
		decks = new Map();
		if (list.length === 0 || ws === null || !app.auth.token) return;
		let live = true;
		void loadStudyHistory(session.study, ws).then(
			(history) => {
				if (!live) return;
				const ctx = contextForData(session.zone, history, ws);
				rings = masteryIndex(history, new Date(), activeWeights(history), ctx.clock, list);
				decks = new Map(list.map((h) => [h.id, decksContaining(history, h.id)]));
			},
			() => {}
		);
		if (language) {
			void getEntryRanks(language, list.map((h) => h.id)).then(
				(r) => {
					if (live) ranks = new Map(r.ranks.filter((x) => x.rank !== null).map((x) => [x.id, x.rank as number]));
				},
				() => {}
			);
		}
		return () => {
			live = false;
		};
	});
	$effect(() => {
		const ws = workspaceId;
		notes = new Set();
		if (ws === null || !app.auth.token) return;
		let live = true;
		void loadNotes(ws).then(
			(m) => {
				if (live) notes = new Set(m.keys());
			},
			() => {}
		);
		return () => {
			live = false;
		};
	});

	// A character that is a part of others: the characters built with it, with their stage marks.
	$effect(() => {
		const part = view.showCharacters ? view.partOf : null;
		const language = lang;
		const ws = workspaceId;
		built = null;
		if (part === null || !language) return;
		let live = true;
		void Promise.all([
			fetchComponents(session.caches.components, language),
			fetchCharacters(session.caches.characters, language),
			ws !== null && app.auth.token ? loadStudyHistory(session.study, ws).catch(() => null) : Promise.resolve(null)
		]).then(
			([components, universe, history]) => {
				if (!live) return;
				const found = builtWith(part, components.chars, universe.chars, BUILT_MAX);
				const scores =
					history === null || ws === null
						? new Map()
						: masteryForChars(
								found.chars.map((c) => c.glyph),
								history.cards,
								history.reviews,
								new Date(),
								activeWeights(history),
								contextForData(session.zone, history, ws).clock
							);
				built = {
					part,
					total: found.total,
					chars: found.chars.map((c) => ({ ...c, stage: scores.get(c.glyph)?.stage ?? 'none' }))
				};
			},
			() => {}
		);
		return () => {
			live = false;
		};
	});

	function readingOf(hit: SearchHit): { value: string; lang?: string } | null {
		const r = roman.shown(hit.readings)[0];
		return r ? { value: r.value, lang: readingLang(r.type, hit.language) } : null;
	}
	function tagsOf(hit: SearchHit) {
		return hitTags(hit, { rank: ranks.get(hit.id) ?? null, decks: decks.get(hit.id) ?? 0, note: notes.has(hit.id) });
	}
	function ringOf(hit: SearchHit): RingValue | undefined {
		if (!app.auth.token || workspaceId === null) return undefined;
		return rings.get(hit.id) ?? NOT_STUDIED;
	}
	const stripShown = $derived(view.strip.slice(0, STRIP_MAX));
	const showList = $derived(tab !== 'notes');
</script>

<svelte:head>
	<title>{pageTitle(titleWord, t('search.title'))}</title>
</svelte:head>

{#snippet row(hit: SearchHit)}
	{@const reading = readingOf(hit)}
	<li>
		<WordRow
			word={hit.written}
			lang={studyLang(hit.language)}
			href={searchHref(activeQuery, filters, hit.id, urlTone)}
			reading={reading?.value}
			readingLang={reading?.lang}
			gloss={firstGloss(hit, hidden)}
			tags={tagsOf(hit)}
			ring={ringOf(hit)}
			selected={selected === hit.id}
			id={`hit-row-${hit.id}`}
			data-row-id={hit.id}
			tabindex={hit.id === activeId ? 0 : -1}
			onclick={(event: MouseEvent) => choose(event, hit.id)}
			onkeydown={rowKeys}
		/>
	</li>
{/snippet}

<div class="page-body search-page">
	<h1 class="visually-hidden">{t('search.title')}</h1>

	<div class="split" class:has-selection={selected !== null}>
		<div class="list-pane">
			<form class="search" role="search" onsubmit={submit}>
				<SearchField
					label={t('search.input.label')}
					name="q"
					data-testid="search-input"
					bind:value={query}
					placeholder={lang !== null
						? t('search.input.placeholder')
						: session.workspaces.loaded
							? t('search.input.selectWorkspace')
							: t('search.input.loadingWorkspaces')}
					disabled={lang === null}
				>
					{#snippet trail()}
						{#if lang !== null && usesHan(lang)}
							<IconButton label={t('search.byDrawing')} icon="draw" href="/search/draw" />
						{/if}
					{/snippet}
				</SearchField>
			</form>

			{#if lang !== null}
				<Tabs label={t('search.tabs.label')} {tabs} selected={tab} fill />
				{#if showList && schemes.length > 0}
					<div class="filters">
						<Menu label={t('search.filters.level')} text={levelText} menuLabel={t('search.filters.level')} align="start">
							<MenuItem checked={filters.scheme === '' && filters.level === ''} onselect={() => applyFilters({ ...filters, scheme: '', level: '' })}>
								{t('search.filters.anyLevelItem')}
							</MenuItem>
							{#each schemes as scheme (scheme.id)}
								{#each scheme.levels as level (`${scheme.id}:${level.id}`)}
									<MenuItem
										checked={filters.scheme === scheme.packId && filters.level === level.name}
										onselect={() => applyFilters(setLevel(setScheme(filters, scheme.packId ?? ''), level.name))}
									>
										{t('search.filters.schemeLevel', { scheme: scheme.name, level: level.name })}
									</MenuItem>
								{/each}
							{/each}
						</Menu>
						{#if hasFilters({ ...filters, kind: '' })}
							<Button variant="plain" onclick={() => applyFilters({ ...clearFilters(), kind: filters.kind })}>{t('search.filters.clear')}</Button>
						{/if}
					</div>
				{:else if showList && schemesFailed}
					<p class="note">{t('search.filters.levelsUnavailable')}</p>
				{/if}
			{/if}

			<!-- Always mounted so assistive tech announces changes to its text. -->
			<p class="visually-hidden" role="status" aria-live="polite">{announcement}</p>

			{#if noDictionary && lang !== null}
				<p class="hint" role="status">{dictionaryHint(languageLabel(lang), app.auth.user?.admin === true)}</p>
			{/if}

			{#if offlineHits && showList && !loading && !error}
				<Notice title={t('search.offline.title')} text={t('search.offline.text')} />
			{/if}

			{#if lang === null && session.workspaces.loaded}
				<StateNote kind="no-workspace" layout="inline" text={t('search.noWorkspace')} action={{ label: t('search.openSettings'), href: '/settings' }} />
			{:else if !showList}
				<OwnResults query={searched ? activeQuery : ''} workspaceId={workspaceId} language={lang} />
				{#if !searched}<p class="hint">{t('search.own.enterQuery')}</p>{/if}
			{:else if loading}
				<Skeleton count={4} label={t('search.searching')} />
			{:else if error}
				<StateNote kind="error" layout="inline" text={error} action={{ label: t('common.action.retry'), onclick: retry }} />
			{:else if searched && hits.length === 0}
				<StateNote
					kind="empty"
					layout="inline"
					title={t('search.empty.title')}
					text={hasFilters(filters) ? t('search.noResultsFiltered', { query: activeQuery }) : t('search.noResults', { query: activeQuery })}
				/>
			{:else if hits.length > 0}
				{#if view.mode === 'syllable' && toneOptions.length > 2}
					<InlineChoice label={t('search.tone.label')} options={toneOptions} bind:value={toneValue} onchange={chooseTone} />
				{/if}
				{#if view.mode === 'syllable' && view.showCharacters && view.strip.length > 0}
					<section class="section" aria-labelledby="strip-heading">
						<SectionHeading id="strip-heading" text={t('search.section.characters', { count: view.strip.length })}>
							{#snippet actions()}<span class="aside">{t('search.strip.yoursFirst')}</span>{/snippet}
						</SectionHeading>
						<div class="strip">
							{#each stripShown as hit (hit.id)}
								{@const reading = readingOf(hit)}
								<CharTile
									glyph={hit.written}
									lang={studyLang(hit.language)}
									reading={reading?.value}
									readingLang={reading?.lang}
									stage={rings.get(hit.id)?.stage ?? 'none'}
									href={`/entry/${hit.id}`}
								/>
							{/each}
							{#if view.strip.length > STRIP_MAX && tab === 'all'}
								<a class="more-tile" href={filterHrefOf({ ...filters, kind: 'character' }, urlTone)}
									>{t('search.strip.more', { count: view.strip.length - STRIP_MAX })}</a
								>
							{/if}
						</div>
					</section>
				{/if}
				{#if view.showWords && view.words.length > 0}
					<section class="section" aria-labelledby="words-heading">
						<SectionHeading id="words-heading" text={t('search.section.words', { count: view.words.length })} />
						<ul class="results" aria-label={t('search.section.wordsList')}>
							{#each view.words as hit (hit.id)}{@render row(hit)}{/each}
						</ul>
					</section>
				{/if}
				{#if view.showCharacters && view.mode !== 'syllable' && (view.characters.length > 0 || (built && built.chars.length > 0))}
					<section class="section" aria-labelledby="chars-heading">
						<SectionHeading id="chars-heading" text={t('search.section.characters', { count: view.characters.length + (built?.total ?? 0) })} />
						{#if view.characters.length > 0}
							<ul class="results" aria-label={t('search.section.charactersList')}>
								{#each view.characters as hit (hit.id)}{@render row(hit)}{/each}
							</ul>
						{/if}
						{#if built && built.chars.length > 0}
							<p class="aside built-title">{t('search.builtWith', { part: built.part })}</p>
							<div class="marks">
								{#each built.chars as c (c.id)}
									<StageMark glyph={c.glyph} stage={c.stage} lang={studyLang(lang ?? undefined)} href={`/entry/${c.id}`} size={24} />
								{/each}
								{#if built.total > built.chars.length}
									<a class="more-link" href={partsHref({ p: [built.part] })}>{t('search.builtWithAll', { count: formatNumber(built.total) })}</a>
								{/if}
							</div>
						{/if}
					</section>
				{/if}
				{#if hits.length >= RESULT_CAP}
					<p class="note">{t('search.capped', { count: RESULT_CAP })}</p>
				{/if}
			{:else}
				<p class="hint">{hasFilters(filters) ? t('search.enterQueryFiltered') : t('search.enterQuery')}</p>
			{/if}

			{#if lang !== null}
				<nav class="more-ways" aria-label={t('search.moreWays')}>
					{#if usesHan(lang)}<a href="/search/parts">{t('search.byParts')}</a>{/if}
					<a href="/lookups">{t('search.lookupsLink')}</a>
					<a href={filterHrefOf({ ...filters, kind: 'notes' })}>{t('search.ownLink')}</a>
				</nav>
			{/if}
		</div>

		<div class="detail-pane">
			{#if selected !== null}
				<div class="back-to-results">
					<Button variant="secondary" href={searchHref(activeQuery, filters, null, urlTone)}>{t('search.backToResults')}</Button>
				</div>
			{/if}
			{#if detailId !== null && (wide || selected !== null)}
				<EntryView
					entryId={detailId}
					headingLevel={2}
					recordView={selected !== null && detailId === selected}
					focusOnLoad={focusDetail && selected !== null && detailId === selected}
					backHref={searchHref(activeQuery, filters)}
					ontitle={titled}
				/>
			{:else}
				<p class="hint">{t('search.detail')}</p>
			{/if}
		</div>
	</div>
</div>

<style>
	.split {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-5);
		align-items: start;
	}
	.list-pane,
	.detail-pane {
		min-width: 0;
		display: grid;
		gap: var(--space-4);
		align-content: start;
	}
	.filters {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1) var(--space-4);
		margin-top: calc(var(--space-2) * -1);
	}
	.section {
		display: grid;
		gap: 0;
		min-width: 0;
	}
	.aside {
		font-size: var(--font-size-xs);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	.built-title {
		margin: var(--space-3) 0 var(--space-1);
	}
	.strip {
		display: flex;
		gap: var(--space-2);
		overflow-x: auto;
		padding: var(--space-3) 0 var(--space-1);
		scrollbar-width: thin;
	}
	.more-tile {
		display: grid;
		place-items: center;
		flex: 0 0 auto;
		width: 3.625rem;
		height: 3.625rem;
		border-radius: var(--radius-large);
		border: 1px solid var(--line);
		color: var(--accent);
		font-size: var(--font-size-s);
		font-weight: var(--weight-heavy);
		text-decoration: none;
	}
	.marks {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1);
	}
	.more-link,
	.more-ways a {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
		color: var(--accent);
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		text-decoration: none;
	}
	.more-tile:focus-visible,
	.more-link:focus-visible,
	.more-ways a:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.more-ways {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: 0 var(--space-4);
		padding-top: var(--space-2);
		border-top: 1px solid var(--hair);
	}
	.note {
		margin: 0;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}
	.results {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
	}
	.back-to-results {
		justify-self: start;
	}
	@media (max-width: 719.98px) {
		.split.has-selection .list-pane,
		.split:not(.has-selection) .detail-pane {
			display: none;
		}
	}
	@media (min-width: 720px) {
		.split {
			grid-template-columns: minmax(18rem, 26rem) minmax(0, 1fr);
		}
		.back-to-results {
			display: none;
		}
	}
</style>
