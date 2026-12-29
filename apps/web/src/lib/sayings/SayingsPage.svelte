<script lang="ts">
	// The Sayings page (docs/contracts/sayings/): the current workspace language's chengyu, yojijukugo, proverbs and
	// idioms from the installed saying packs, the most notable first. A search (in the sayings, their readings and
	// meanings) and a kind tab narrow the list; Show more loads the next page. Each saying is a SayingCard. The packs'
	// credits close the page. Nothing is kept in browser storage.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { getSayings } from '#lib/api/sayings.ts';
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, PageHead, SearchField, Skeleton, StateNote, Tabs } from '#lib/ui/index.ts';
	import SayingCard from './SayingCard.svelte';
	import { clipQuery, KIND_LABELS, MAX_QUERY, type Saying, type SayingKind, type SayingsPage } from './sayings';

	let { initialQuery = '' }: { initialQuery?: string } = $props();

	const session = useSession();
	const language = $derived(session.workspaces.current?.language ?? null);

	// The search as typed, and the one asked for (a short pause after typing stops).
	// svelte-ignore state_referenced_locally
	let typed = $state(initialQuery);
	// svelte-ignore state_referenced_locally
	let query = $state(clipQuery(initialQuery));
	let kind = $state<SayingKind | 'all'>('all');
	let page = $state<SayingsPage | null>(null);
	let loadError = $state('');
	let loadingMore = $state(false);
	// A failed next page: said under the list, whose Show more then tries again; the list stays.
	let moreError = $state('');
	// How many of each kind match the search (of any kind): the tabs. They stay while the next page loads.
	let kindsOf = $state<SayingsPage['kinds']>([]);
	// Which load a "Show more" answer belongs to: an answer from before the search, kind or language changed is dropped.
	let generation = 0;
	// The language the kind tab was chosen for: another workspace language starts on All again.
	let kindLanguage: string | null = null;

	$effect(() => {
		const q = clipQuery(typed);
		const timer = setTimeout(() => (query = q), 300);
		return () => clearTimeout(timer);
	});

	$effect(() => {
		const lang = language;
		if (lang === kindLanguage) return;
		kindLanguage = lang;
		kind = 'all';
		kindsOf = [];
	});

	$effect(() => {
		const lang = language;
		const q = query;
		const k = kind;
		generation++;
		page = null;
		loadError = '';
		loadingMore = false;
		moreError = '';
		if (lang === null) return;
		let live = true;
		getSayings({ language: lang, q, kind: k === 'all' ? null : k }).then(
			(p) => {
				if (!live) return;
				page = p;
				kindsOf = p.kinds;
			},
			(err) => {
				if (live) loadError = errorText(err, t('search.sayings.loadFailed'));
			}
		);
		return () => {
			live = false;
		};
	});

	async function more() {
		if (page === null || language === null) return;
		const asked = generation;
		loadingMore = true;
		moreError = '';
		try {
			const next = await getSayings({
				language,
				q: query,
				kind: kind === 'all' ? null : kind,
				offset: page.sayings.length
			});
			if (asked !== generation || page === null) return;
			const seen = new Set(page.sayings.map((s) => s.id));
			page = { ...next, sayings: [...page.sayings, ...next.sayings.filter((s: Saying) => !seen.has(s.id))] };
		} catch (err) {
			if (asked === generation) moreError = errorText(err, t('search.sayings.loadFailed'));
		} finally {
			if (asked === generation) loadingMore = false;
		}
	}

	// The chosen kind keeps its tab (with 0) when a search finds none of it, so the person can see it and leave it.
	const kindTabs = $derived(
		kind !== 'all' && !kindsOf.some((k) => k.kind === kind) ? [...kindsOf, { kind, count: 0 }] : kindsOf
	);
	const tabs = $derived([
		{ id: 'all', label: t('search.sayings.kind.all') },
		...(kindTabs.length > 1 || kind !== 'all'
			? kindTabs.map((k) => ({
					id: k.kind,
					label: t('search.sayings.kindCount', { kind: t(KIND_LABELS[k.kind]), count: k.count })
				}))
			: [])
	]);
	// What the always-present live region says once a list arrives: how many match, or that none do.
	const announced = $derived(
		page === null
			? ''
			: page.sayings.length > 0
				? t('search.sayings.count', { count: page.total })
				: query === '' && kind === 'all'
					? t('search.sayings.none')
					: t('search.sayings.noMatch')
	);
	const credits = $derived([
		...new Map((page?.sayings ?? []).filter((s) => s.source !== '').map((s) => [s.source, s.license])).entries()
	]);
</script>

<PageHead title={t('search.sayings.title')} back="/search" backLabel={t('search.sayings.back')} />

{#if language === null}
	<StateNote kind="no-workspace" />
{:else}
	<p class="intro">{t('search.sayings.intro')}</p>
	<div class="controls">
		<SearchField
			label={t('search.sayings.search')}
			placeholder={t('search.sayings.search')}
			bind:value={typed}
			maxlength={MAX_QUERY}
			data-testid="sayings-search"
		/>
		{#if tabs.length > 1}
			<Tabs
				label={t('search.sayings.kinds')}
				{tabs}
				scroll
				selected={kind}
				onselect={(id) => (kind = id as SayingKind | 'all')}
			/>
		{/if}
	</div>

	<p class="visually-hidden" aria-live="polite">{announced}</p>
	{#if loadError !== ''}
		<StateNote kind="error" text={loadError} />
	{:else if page === null}
		<Skeleton shape="rows" count={5} label={t('common.loading')} />
	{:else if page.sayings.length === 0}
		{#if query === '' && kind === 'all'}
			<StateNote kind="empty" title={t('search.sayings.none')} text={t('search.sayings.noneText')} />
		{:else}
			<StateNote kind="empty" title={t('search.sayings.noMatch')} text={t('search.sayings.noMatchText')} />
		{/if}
	{:else}
		<p class="count">{t('search.sayings.count', { count: page.total })}</p>
		<div class="list">
			{#each page.sayings as saying (saying.id)}
				<SayingCard {saying} {language} />
			{/each}
		</div>
		{#if page.sayings.length < page.total}
			<div class="more">
				{#if moreError !== ''}
					<p class="more-error" role="alert">{moreError}</p>
				{/if}
				<Button variant="secondary" onclick={more} disabled={loadingMore}>
					{t('search.sayings.more')}
				</Button>
			</div>
		{/if}
		{#each credits as [name, license] (name)}
			<p class="credit">{t('search.sayings.credit', { name, license })}</p>
		{/each}
	{/if}
{/if}

<style>
	.intro {
		margin: 0 0 var(--space-3);
		color: var(--readable-muted);
	}

	.controls {
		display: grid;
		/* One column no wider than the page: the kind tabs scroll inside it rather than widen it (WCAG 1.4.10 at 320 px). */
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
		margin-bottom: var(--space-3);
	}

	.count {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.more {
		margin-top: var(--space-3);
	}

	.more-error {
		margin: 0 0 var(--space-2);
		color: var(--readable-bad);
	}

	.credit {
		margin: var(--space-3) 0 0;
		color: var(--readable-muted);
		font-size: var(--font-size-xs);
	}
</style>
