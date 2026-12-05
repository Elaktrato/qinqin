<script lang="ts">
	// /flashcards/shared (#142): the decks others shared in this workspace's language and the learner's own
	// (with their downloads and approval state), a search, and importing a deck file from another server. A server
	// administrator also sees the approval switch and the decks waiting for it.
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		approveSharedDeck,
		listSharedDecks,
		resolveDeckFile,
		setRequireApproval,
		sharedDecksAdmin,
		takeDownSharedDeck,
		type SharedDeck,
		type SharedDeckSort,
		type SharedDecksAdmin,
		type SharedPreview
	} from '#lib/api/sharedDecks.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { Button, Field, Section, Select } from '#lib/ui/index.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { flashcardsHref } from '../route';
	import { LIMITS, parseDeckFile } from './deckFile';
	import SharedDeckPreview from './SharedDeckPreview.svelte';
	import { licenceLabel } from './sharedView';
	import { formatRating, SORTS } from './feedback';

	const app = useApp();
	const session = useSession();
	const language = $derived(session.workspaces.current?.language ?? '');
	const admin = $derived(app.auth.user?.admin === true);

	let query = $state('');
	// The listing's order (#336); changing it reloads (load reads it).
	let sort = $state<string>('newest');
	const SORT_LABELS: Record<SharedDeckSort, MessageKey> = {
		newest: 'flashcards.shared.sort.newest',
		rating: 'flashcards.shared.sort.rating',
		imports: 'flashcards.shared.sort.imports'
	};
	const sortOptions = $derived(SORTS.map((s) => ({ value: s, label: t(SORT_LABELS[s]) })));
	let decks = $state.raw<SharedDeck[]>([]);
	let phase = $state<'loading' | 'ready' | 'error'>('loading');
	let error = $state('');

	async function load(): Promise<void> {
		try {
			decks = await listSharedDecks({ q: query.trim(), language, sort: sort as SharedDeckSort });
			phase = 'ready';
		} catch (err) {
			error = errorText(err, t('flashcards.shared.loadFailed'));
			phase = 'error';
		}
	}
	$effect(() => {
		void language;
		void load();
	});

	const mine = $derived(decks.filter((d) => d.mine));
	const others = $derived(decks.filter((d) => !d.mine));

	function search(event: SubmitEvent): void {
		event.preventDefault();
		phase = 'loading';
		void load();
	}

	// A deck file from another server: checked here, resolved by this server, nothing stored.
	let filePreview = $state.raw<SharedPreview | null>(null);
	let fileError = $state('');
	let fileBusy = $state(false);

	async function pickFile(event: Event): Promise<void> {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		filePreview = null;
		fileError = '';
		if (!file) return;
		if (file.size > LIMITS.fileBytes) {
			fileError = t('flashcards.shared.fileTooLarge');
			return;
		}
		fileBusy = true;
		try {
			let parsed: unknown = null;
			try {
				parsed = JSON.parse(await file.text());
			} catch {
				parsed = null;
			}
			if (parseDeckFile(parsed) === null) {
				fileError = t('flashcards.shared.fileInvalid');
				return;
			}
			filePreview = await resolveDeckFile(parsed);
		} catch (err) {
			fileError = errorText(err, t('flashcards.shared.fileInvalid'));
		} finally {
			fileBusy = false;
			input.value = '';
		}
	}

	// The server administrator's part.
	let adminView = $state.raw<SharedDecksAdmin | null>(null);
	let adminError = $state('');
	let adminBusy = $state(false);

	async function loadAdmin(): Promise<void> {
		try {
			adminView = await sharedDecksAdmin();
		} catch (err) {
			adminError = errorText(err, t('flashcards.shared.admin.loadFailed'));
		}
	}
	$effect(() => {
		if (admin) void loadAdmin();
	});

	async function adminAct(run: () => Promise<unknown>): Promise<void> {
		adminBusy = true;
		adminError = '';
		try {
			await run();
			await loadAdmin();
			await load();
		} catch (err) {
			adminError = errorText(err, t('flashcards.shared.admin.failed'));
		} finally {
			adminBusy = false;
		}
	}
</script>

{#snippet deckItem(d: SharedDeck)}
	<li>
		<a href={flashcardsHref({ view: 'shared-deck', id: d.id ?? 0 })}>{d.name}</a>
		<span class="muted">
			{t('flashcards.shared.byline', { author: d.author, version: d.version })} · {t('flashcards.shared.wordCount', {
				count: d.wordCount
			})}{#if d.level} · {d.level}{/if} · {licenceLabel(d.licence)}{#if d.group} · {d.group.name}{/if}
		</span>
		{#if d.status === 'pending'}<span class="badge">{t('flashcards.shared.waitingShort')}</span>{/if}
		{#if d.hidden}<span class="badge">{t('flashcards.shared.hiddenShort')}</span>{/if}
		{#if d.rating && d.rating.count > 0}<span class="muted">{t('flashcards.shared.rating.short', { average: formatRating(d.rating.average), count: d.rating.count })}</span>{/if}
		{#if d.imports}<span class="muted">{t('flashcards.shared.imports', { count: d.imports })}</span>{/if}
		{#if d.downloads !== undefined && d.mine}<span class="muted">{t('flashcards.shared.downloads', { count: d.downloads })}</span>{/if}
	</li>
{/snippet}

<p class="back"><a href={flashcardsHref({ view: 'list' })}>{t('flashcards.deck.back')}</a></p>
<h1>{t('flashcards.title.shared')}</h1>
<p class="muted">{t('flashcards.shared.intro', { language: language ? languageLabel(language) : '' })}</p>

<form class="search" role="search" onsubmit={search}>
	<Field label={t('flashcards.shared.search')} type="search" bind:value={query} />
	<Button type="submit">{t('flashcards.shared.searchButton')}</Button>
</form>
<div class="sort">
	<Select
		label={t('flashcards.shared.sort.label')}
		options={sortOptions}
		bind:value={sort}
	/>
</div>

{#if phase === 'loading'}
	<p role="status">{t('flashcards.shared.loading')}</p>
{:else if phase === 'error'}
	<p role="alert">{error}</p>
	<Button onclick={() => void load()}>{t('common.action.retry')}</Button>
{:else}
	<Section title={t('flashcards.shared.othersTitle')} level={2}>
		{#if others.length === 0}
			<p>{t('flashcards.shared.none')}</p>
		{:else}
			<ul class="decks">
				{#each others as d (d.id)}{@render deckItem(d)}{/each}
			</ul>
		{/if}
	</Section>
	<Section title={t('flashcards.shared.mineTitle')} level={2}>
		{#if mine.length === 0}
			<p>{t('flashcards.shared.noneMine')}</p>
		{:else}
			<ul class="decks">
				{#each mine as d (d.id)}{@render deckItem(d)}{/each}
			</ul>
		{/if}
	</Section>
{/if}

<Section title={t('flashcards.shared.fileTitle')} level={2}>
	<p class="muted">{t('flashcards.shared.fileIntro')}</p>
	<label class="file">
		<span>{t('flashcards.shared.fileLabel')}</span>
		<input type="file" accept=".json,application/json" disabled={fileBusy} onchange={(e) => void pickFile(e)} />
	</label>
	{#if fileBusy}<p role="status">{t('flashcards.shared.fileReading')}</p>{/if}
	{#if fileError}<p class="error" role="alert">{fileError}</p>{/if}
	{#if filePreview !== null}
		<SharedDeckPreview preview={filePreview} source={{ kind: 'file' }} />
	{/if}
</Section>

{#if admin}
	<Section title={t('flashcards.shared.admin.title')} level={2}>
		{#if adminView !== null}
			<label class="check">
				<input
					type="checkbox"
					checked={adminView.requireApproval}
					disabled={adminBusy}
					onchange={(e) => {
						const on = (e.currentTarget as HTMLInputElement).checked;
						void adminAct(() => setRequireApproval(on));
					}}
				/>
				<span>{t('flashcards.shared.admin.requireApproval')}</span>
			</label>
			{#if adminView.pending.length === 0}
				<p>{t('flashcards.shared.admin.noneWaiting')}</p>
			{:else}
				<ul class="decks" aria-label={t('flashcards.shared.admin.waiting')}>
					{#each adminView.pending as d (d.id)}
						<li>
							<a href={flashcardsHref({ view: 'shared-deck', id: d.id ?? 0 })}>{d.name}</a>
							<span class="muted">{t('flashcards.shared.byline', { author: d.author, version: d.version })}</span>
							<Button disabled={adminBusy} onclick={() => void adminAct(() => approveSharedDeck(d.id ?? 0))}
								>{t('flashcards.shared.admin.approve')}</Button
							>
							<Button disabled={adminBusy} onclick={() => void adminAct(() => takeDownSharedDeck(d.id ?? 0))}
								>{t('flashcards.shared.admin.remove')}</Button
							>
						</li>
					{/each}
				</ul>
			{/if}
		{/if}
		{#if adminError}<p class="error" role="alert">{adminError}</p>{/if}
	</Section>
{/if}

<style>
	.sort {
		max-width: 20rem;
		margin-block-end: var(--space-3);
	}

	.search {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: end;
		margin-block: var(--space-3);
	}

	.decks {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-3);
	}

	.decks li {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-2);
		align-items: center;
		overflow-wrap: anywhere;
	}

	.muted {
		color: var(--readable-muted);
	}

	.badge {
		font-weight: var(--weight-strong);
	}

	.file,
	.check {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		min-height: 44px;
	}

	.file input {
		max-width: 100%;
	}

	.error {
		color: var(--readable-bad);
	}
</style>
