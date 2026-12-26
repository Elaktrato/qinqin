<script lang="ts">
	// The phrasebook of the workspace's language (/courses/phrasebook, docs/contracts/phrasebooks/README.md): the
	// situations as a list with a search over every phrase, or one situation's phrases to say and to hear with its local
	// tip. Each phrase plays and shows full screen (ShowThis). The whole phrasebook is one request the service worker
	// keeps, so a phrasebook opened once opens offline; "Keep audio offline" keeps the server voice's clips of a
	// situation on the device (offlineAudio.ts), and offline a phrase without a kept clip speaks with the device voice.
	import { onDestroy, onMount, untrack } from 'svelte';
	import { clipBlobOf } from '#lib/audio/source.ts';
	import { readAudioSettings } from '#lib/audio/settings.ts';
	import { useSession } from '#lib/context/context.ts';
	import { webIndexedDB } from '#lib/context/deps.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { Button, PageHead, SearchField, SectionHeading, Skeleton, StateNote } from '#lib/ui/index.ts';
	import { courseHref } from '../route';
	import {
		getPhrasebook,
		isSituation,
		listPhrasebooks,
		sayAndHear,
		searchPhrases,
		textIn,
		type Phrase,
		type Phrasebook,
		type SituationId
	} from './data';
	import { SITUATION_TITLES } from './titles';
	import { keepClips, phraseClipStore } from './offlineAudio';
	import PhraseRow from './PhraseRow.svelte';
	import ShowThis from './ShowThis.svelte';

	let { situation }: { situation: string | null } = $props();

	const session = useSession();
	const workspace = session.workspaces.current;
	const language = workspace?.language ?? '';
	const ui = getLanguage();
	const deviceVoice = readAudioSettings(workspace?.settings as Record<string, unknown> | undefined).deviceVoice;
	const store = phraseClipStore(webIndexedDB());

	let status = $state<'loading' | 'ready' | 'none' | 'error'>('loading');
	let book = $state.raw<Phrasebook | null>(null);
	let query = $state('');
	// The phrases ShowThis steps through and the one it shows; null: closed.
	let showList = $state.raw<readonly Phrase[]>([]);
	let showAt = $state<number | null>(null);
	// The kept clips of the open situation: text → object URL (revoked when the view goes).
	let kept = $state.raw<ReadonlyMap<string, string>>(new Map());
	let keeping = $state(false);
	let keepCount = $state(0);
	let keepStopped = $state(false);
	let cancelKeep = false;
	// This view is gone (CoursesPage mounts a new one for each situation): nothing may answer into it any more.
	let gone = false;
	// Each kept-clip load counts; only the latest may answer.
	let loads = 0;
	const live = (): boolean => !gone && session.alive;

	const current = $derived(
		book !== null && situation !== null && isSituation(situation)
			? (book.situations.find((s) => s.id === situation) ?? null)
			: null
	);
	const parts = $derived(current === null ? null : sayAndHear(current));
	const results = $derived(book === null ? [] : searchPhrases(book, query, ui));
	const canKeep = $derived(session.naturalVoice.usable(language));
	const situationTitle = (id: SituationId): string => t(SITUATION_TITLES[id]);

	function show(list: readonly Phrase[], at: number): void {
		showList = list;
		showAt = at;
	}

	// setKept keeps the URL of a clip already kept (a play of it goes on) and revokes only those of clips now gone.
	function setKept(clips: Map<string, Blob>): void {
		const next = new Map<string, string>();
		for (const [text, blob] of clips) next.set(text, kept.get(text) ?? URL.createObjectURL(blob));
		for (const [text, url] of kept) if (!next.has(text)) URL.revokeObjectURL(url);
		kept = next;
	}

	// loadKept reads the kept clips of the phrases on show: the open situation's, else the search results.
	async function loadKept(): Promise<void> {
		const texts = current !== null ? current.phrases.map((p) => p.text) : results.map((r) => r.phrase.text);
		const load = ++loads;
		const clips = texts.length === 0 ? new Map<string, Blob>() : await store.getMany(language, texts);
		if (live() && load === loads) setKept(clips);
	}

	// The search results play their kept clips too.
	$effect(() => {
		if (book === null || current !== null) return;
		void results;
		untrack(() => void loadKept());
	});

	async function keepAudio(): Promise<void> {
		if (current === null || keeping) return;
		keeping = true;
		keepStopped = false;
		cancelKeep = false;
		const texts = current.phrases.map((p) => p.text);
		const result = await keepClips(
			store,
			language,
			texts,
			async (text) => {
				try {
					const url = await session.naturalVoice.speak({ lang: language, text });
					return url === null ? null : clipBlobOf(session.caches.clips, url);
				} catch {
					return null;
				}
			},
			(n) => {
				if (live()) keepCount = n;
			},
			() => cancelKeep || !live()
		);
		if (!live()) return;
		keeping = false;
		keepStopped = result.end === 'stopped';
		await loadKept();
	}

	async function removeAudio(): Promise<void> {
		if (current === null) return;
		await store.remove(
			language,
			current.phrases.map((p) => p.text)
		);
		if (!live()) return;
		keepCount = 0;
		await loadKept();
	}

	onMount(() => {
		if (workspace === null) return;
		void session.naturalVoice.getSpeechStatus().catch(() => null);
		listPhrasebooks(language)
			.then(async (list) => {
				const info = list.find((p) => p.packId === `${language}-phrasebook`) ?? list[0];
				if (info === undefined) {
					if (live()) status = 'none';
					return;
				}
				const full = await getPhrasebook(info.packId);
				if (!live()) return;
				book = full;
				// Listed but not readable (a stored file this app cannot read): a load failure, not a missing phrasebook.
				status = full === null ? 'error' : 'ready';
				if (full !== null) {
					await loadKept();
					if (live()) keepCount = kept.size;
				}
			})
			.catch(() => {
				if (live()) status = 'error';
			});
	});

	onDestroy(() => {
		gone = true;
		cancelKeep = true;
		for (const url of kept.values()) URL.revokeObjectURL(url);
	});
</script>

<svelte:head>
	<title
		>{pageTitle(
			current === null
				? t('courses.phrasebook.title')
				: `${situationTitle(current.id)} · ${t('courses.phrasebook.title')}`
		)}</title
	>
</svelte:head>

<div class="page-body phrasebook">
	{#if current === null}
		<PageHead title={t('courses.phrasebook.title')} back={courseHref({ view: 'overview' })} />
	{:else}
		<PageHead
			title={situationTitle(current.id)}
			back={courseHref({ view: 'phrasebook', situation: null })}
			backLabel={t('courses.phrasebook.title')}
		/>
	{/if}

	{#if workspace === null}
		<StateNote kind="no-workspace" text={t('courses.roadmap.noWorkspace')} />
	{:else if status === 'loading'}
		<Skeleton count={4} />
	{:else if status === 'error'}
		<StateNote kind="error" text={t('courses.phrasebook.loadFailed')} />
	{:else if status === 'none' || book === null}
		<StateNote kind="empty" title={t('courses.phrasebook.noneTitle')} text={t('courses.phrasebook.none')} />
	{:else if situation !== null && current === null}
		<StateNote
			kind="not-found"
			action={{ label: t('courses.phrasebook.all'), href: courseHref({ view: 'phrasebook', situation: null }) }}
		/>
	{:else if current === null}
		<p class="lead">{t('courses.phrasebook.lead')}</p>
		<SearchField
			label={t('courses.phrasebook.search')}
			placeholder={t('courses.phrasebook.search')}
			bind:value={query}
		/>
		{#if query.trim() !== ''}
			{#if results.length === 0}
				<p class="muted" role="status">{t('courses.phrasebook.noResults')}</p>
			{:else}
				<ul class="phrases" aria-label={t('courses.phrasebook.results')}>
					{#each results as r, i (`${r.situation}:${r.phrase.text}`)}
						<PhraseRow
							phrase={r.phrase}
							{language}
							{deviceVoice}
							keptClip={kept.get(r.phrase.text) ?? null}
							onshow={() =>
								show(
									results.map((x) => x.phrase),
									i
								)}
						/>
					{/each}
				</ul>
			{/if}
		{:else}
			<ul class="situations">
				{#each book.situations as s (s.id)}
					<li>
						<a
							class="situation"
							href={courseHref({ view: 'phrasebook', situation: s.id })}
							data-testid="situation"
						>
							<span class="name">{situationTitle(s.id)}</span>
							<span class="muted">{t('courses.phrasebook.phrases', { count: s.phrases.length })}</span>
						</a>
					</li>
				{/each}
			</ul>
		{/if}
	{:else if parts !== null}
		{#if current.tip}<p class="tip" data-testid="tip">{textIn(current.tip, ui)}</p>{/if}
		{#if canKeep || kept.size > 0}
			<div class="keep" data-testid="keep-audio">
				{#if keeping}
					<span role="status">
						{t('courses.phrasebook.keeping', { n: keepCount, of: current.phrases.length })}
					</span>
					<Button variant="plain" onclick={() => (cancelKeep = true)}>
						{t('courses.phrasebook.stopKeeping')}
					</Button>
				{:else if kept.size >= current.phrases.length}
					<span>{t('courses.phrasebook.kept')}</span>
					<Button variant="plain" tone="muted" onclick={removeAudio}>
						{t('courses.phrasebook.removeAudio')}
					</Button>
				{:else}
					{#if kept.size > 0}<span class="muted">
							{t('courses.phrasebook.keptSome', { n: kept.size, of: current.phrases.length })}
						</span>{/if}
					{#if canKeep}<Button variant="secondary" icon="download" onclick={keepAudio}>
							{t('courses.phrasebook.keepAudio')}
						</Button>{/if}
					{#if kept.size > 0}<Button variant="plain" tone="muted" onclick={removeAudio}>
							{t('courses.phrasebook.removeAudio')}
						</Button>{/if}
				{/if}
				{#if keepStopped}<p class="muted" role="status">{t('courses.phrasebook.keepStopped')}</p>{/if}
			</div>
		{/if}
		<section aria-labelledby="phrasebook-say">
			<SectionHeading id="phrasebook-say" text={t('courses.phrasebook.say')} />
			<ul class="phrases">
				{#each parts.say as p, i (p.text)}
					<PhraseRow
						phrase={p}
						{language}
						{deviceVoice}
						keptClip={kept.get(p.text) ?? null}
						onshow={() => show(parts.say, i)}
					/>
				{/each}
			</ul>
		</section>
		{#if parts.hear.length > 0}
			<section aria-labelledby="phrasebook-hear">
				<SectionHeading id="phrasebook-hear" text={t('courses.phrasebook.hear')} />
				<ul class="phrases">
					{#each parts.hear as p, i (p.text)}
						<PhraseRow
							phrase={p}
							{language}
							{deviceVoice}
							keptClip={kept.get(p.text) ?? null}
							onshow={() => show(parts.hear, i)}
						/>
					{/each}
				</ul>
			</section>
		{/if}
		<p class="credit">{book.attribution}</p>
	{/if}
</div>

{#if showAt !== null}
	<ShowThis phrases={showList} bind:at={showAt} {language} onclose={() => (showAt = null)} />
{/if}

<style>
	.lead,
	.muted,
	.credit {
		color: var(--readable-muted);
	}
	.lead {
		margin: 0 0 var(--space-3);
	}
	.credit {
		margin-top: var(--space-5);
		font-size: var(--font-size-s);
	}
	.situations,
	.phrases {
		list-style: none;
		margin: 0 0 var(--space-4);
		padding: 0;
	}
	.situation {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: var(--space-2);
		padding: var(--space-3) 0;
		border-bottom: 1px solid var(--hair);
		color: var(--text);
		text-decoration: none;
	}
	.situation:hover .name {
		color: var(--accent);
	}
	.situation:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.name {
		font-weight: var(--weight-bold);
	}
	.tip {
		margin: 0 0 var(--space-3);
		padding: var(--space-3);
		border-radius: var(--radius-large);
		background: color-mix(in srgb, var(--accent) 8%, var(--panel));
	}
	.keep {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		margin: 0 0 var(--space-3);
	}
	.keep p {
		flex-basis: 100%;
		margin: 0;
	}
</style>
