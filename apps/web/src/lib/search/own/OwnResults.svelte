<script lang="ts">
	// Search your own content (#308): under the dictionary's results, the learner's journal entries, books,
	// notes and own sentences that hold the query (docs/contracts/search/). Counts per source are the filter;
	// a result opens at its place. State is this component's own (record 0009); the rules live in ./own.ts.
	import { searchOwn, OWN_SOURCES, type OwnAnswer, type OwnResult, type OwnSource } from '#lib/api/ownSearch.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { formatList, formatNumber } from '#lib/i18n/format.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import Button from '#lib/ui/Button.svelte';
	import { groups, ownHref, segments } from './own';

	let { query, workspaceId, language }: { query: string; workspaceId: number | null; language: string | null } =
		$props();

	const roman = useRomanisation();
	const PAGE = 20;
	const SOURCE_KEY: Record<OwnSource, MessageKey> = {
		journal: 'search.own.source.journal',
		book: 'search.own.source.book',
		note: 'search.own.source.note',
		sentence: 'search.own.source.sentence'
	};

	let answer = $state<OwnAnswer | null>(null);
	let results = $state<OwnResult[]>([]);
	let filter = $state<OwnSource | ''>('');
	let loading = $state(false);
	let loadingMore = $state(false);
	let error = $state('');
	// A newer search wins over an answer still on its way.
	let seq = 0;

	async function load(q: string, ws: number, source: OwnSource | '', offset: number): Promise<void> {
		const mine = ++seq;
		if (offset === 0) loading = true;
		else loadingMore = true;
		error = '';
		try {
			const next = await searchOwn(ws, q, { source: source || undefined, limit: PAGE, offset });
			if (mine !== seq) return;
			answer = next;
			results = offset === 0 ? next.results : [...results, ...next.results];
		} catch (err) {
			if (mine !== seq) return;
			if (offset === 0) {
				answer = null;
				results = [];
			}
			error = errorText(err, t('search.own.failed'));
		} finally {
			if (mine === seq) {
				loading = false;
				loadingMore = false;
			}
		}
	}

	// A new query or workspace starts over with every source.
	$effect(() => {
		const q = query;
		const ws = workspaceId;
		seq++;
		filter = '';
		answer = null;
		results = [];
		error = '';
		loading = false;
		loadingMore = false;
		if (q && ws !== null) void load(q, ws, '', 0);
	});

	function choose(source: OwnSource | ''): void {
		if (source === filter || workspaceId === null) return;
		filter = source;
		results = [];
		void load(query, workspaceId, source, 0);
	}

	function more(): void {
		if (workspaceId !== null) void load(query, workspaceId, filter, results.length);
	}

	function retry(): void {
		if (workspaceId !== null) void load(query, workspaceId, filter, 0);
	}

	const counts = $derived(answer?.counts ?? { journal: 0, book: 0, note: 0, sentence: 0 });
	const all = $derived(OWN_SOURCES.reduce((n, s) => n + (counts[s] ?? 0), 0));
	const also = $derived(
		(answer?.expanded ?? [])
			.filter((x) => x.written !== query)
			.map((x) => {
				const reading = x.reading && roman.shows(x.reading.type) ? x.reading.value : '';
				return reading && reading !== x.written
					? t('search.own.alsoWord', { word: x.written, reading })
					: x.written;
			})
	);
	const announcement = $derived(
		loading || error || answer === null ? '' : t('search.own.announce', { count: all, query })
	);

	function title(r: OwnResult): string {
		if (r.title) return r.title;
		return r.source === 'journal' ? t('journal.untitled') : '';
	}

	function subtitle(r: OwnResult): string {
		if (r.source === 'book' && !r.subtitle && r.link.kind === 'book') {
			return t('search.own.chapter', { n: r.link.chapter + 1 });
		}
		return r.subtitle;
	}
</script>

{#if query && workspaceId !== null}
	<section class="own" aria-labelledby="own-heading" data-testid="own-results">
		<h2 id="own-heading">{t('search.own.heading')}</h2>
		<!-- Always mounted so its changes are announced; aria-live without role=status, as the page's own
		     status line is the search's one status. -->
		<p class="visually-hidden" aria-live="polite">{announcement}</p>
		{#if loading}
			<p class="hint">{t('search.own.searching')}</p>
		{:else if error}
			<p class="error" role="alert">{error}</p>
			<button type="button" class="retry" onclick={retry}>{t('common.action.retry')}</button>
		{:else if answer !== null}
			{#if also.length > 0}
				<p class="note" lang={language ?? undefined}>{t('search.own.also', { words: formatList(also) })}</p>
			{/if}
			{#if all === 0}
				<p class="hint">{t('search.own.none', { query })}</p>
			{:else}
				<div class="chips" role="group" aria-label={t('search.own.filter')}>
					<button type="button" class="chip" aria-pressed={filter === ''} onclick={() => choose('')}>
						{t('search.own.all')} <span class="n">{formatNumber(all)}</span>
					</button>
					{#each OWN_SOURCES as source (source)}
						{#if counts[source] > 0}
							<button
								type="button"
								class="chip"
								aria-pressed={filter === source}
								onclick={() => choose(source)}
							>
								{t(SOURCE_KEY[source])} <span class="n">{formatNumber(counts[source])}</span>
							</button>
						{/if}
					{/each}
				</div>
				{#each groups(results) as group, gi (`${group.source}-${gi}`)}
					<h3 class="group">{t(SOURCE_KEY[group.source])}</h3>
					<ul class="results" aria-label={t(SOURCE_KEY[group.source])}>
						{#each group.results as r (`${r.source}:${r.ref}:${r.link.kind === 'book' ? r.link.chapter : 0}`)}
							<li>
								<a class="result" href={ownHref(r.link)}>
									<span class="head">
										{#if title(r)}<span class="title" lang={language ?? undefined}>
												{title(r)}
											</span>{/if}
										{#if subtitle(r)}<span class="sub" lang={language ?? undefined}>
												{subtitle(r)}
											</span>{/if}
									</span>
									<span class="snippet" lang={language ?? undefined}>
										{#each segments(r.snippet, r.highlights) as seg, si (si)}{#if seg.mark}<mark>
													{seg.text}
												</mark>{:else}{seg.text}{/if}{/each}
									</span>
									{#if r.hits > 1}<span class="hits">
											{t('search.own.hits', { count: r.hits })}
										</span>{/if}
								</a>
							</li>
						{/each}
					</ul>
				{/each}
				{#if results.length < (answer?.total ?? 0)}
					<div class="more"><Button busy={loadingMore} onclick={more}>{t('search.own.more')}</Button></div>
				{/if}
			{/if}
		{/if}
	</section>
{/if}

<style>
	.own {
		display: grid;
		gap: var(--space-3);
		min-width: 0;
		margin-top: var(--space-4);
		padding-top: var(--space-4);
		border-top: 1px solid var(--hair);
	}
	h2 {
		margin: 0;
		font-size: var(--font-size-l);
	}
	.group {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
		font-weight: 600;
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-3);
	}
	.chip {
		font: inherit;
		font-size: var(--font-size-label);
		min-height: 44px;
		padding: var(--space-1) 0;
		border: 0;
		background: transparent;
		color: var(--readable-muted);
		cursor: pointer;
		box-shadow: inset 0 -1.5px 0 transparent;
	}
	.chip[aria-pressed='true'] {
		color: var(--text);
		box-shadow: inset 0 -1.5px 0 var(--accent);
	}
	.chip:focus-visible,
	.result:focus-visible,
	.retry:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.n {
		font-variant-numeric: tabular-nums;
	}
	.results {
		margin: 0;
		padding: 0;
		list-style: none;
		display: grid;
		gap: var(--space-2);
	}
	.result {
		display: grid;
		gap: var(--space-1);
		min-height: 44px;
		padding: var(--space-2) 0;
		color: inherit;
		text-decoration: none;
		min-width: 0;
	}
	.head {
		display: flex;
		flex-wrap: wrap;
		gap: 0 var(--space-2);
		align-items: baseline;
		min-width: 0;
	}
	.title {
		color: var(--reading-accent);
		text-decoration: underline;
		text-underline-offset: 0.15em;
		overflow-wrap: anywhere;
	}
	.sub,
	.hits,
	.note,
	.hint {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.note,
	.hint {
		margin: 0;
	}
	.snippet {
		overflow-wrap: anywhere;
		white-space: normal;
	}
	mark {
		background: var(--highlight-wash);
		color: inherit;
		border-radius: 2px;
	}
	.error {
		color: var(--readable-bad);
		margin: 0;
	}
	.retry {
		justify-self: start;
		font: inherit;
		min-height: 44px;
	}
	.more {
		justify-self: start;
	}
</style>
