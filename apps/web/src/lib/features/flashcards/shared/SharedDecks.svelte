<script lang="ts">
	// /flashcards/shared (#142; v0.11.0 SharedDecks board, #360): a search, the order as underline tabs, the decks
	// others shared in this workspace's language as rows, SHARED BY YOU (with imports and approval state), and
	// importing a deck file from another server as a text action. A server administrator also sees the approval switch
	// and the decks waiting for it (until the admin's review screen takes them).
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
	import { Button, PageHead, Row, SearchField, SectionHeading, Skeleton, StateNote, SwitchRow, Tabs } from '#lib/ui/index.ts';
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
	const sortTabs = $derived(SORTS.map((s) => ({ id: s, label: t(SORT_LABELS[s]) })));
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

	// A new order loads again.
	function resort(next: string): void {
		sort = next;
		phase = 'loading';
		void load();
	}

	function sub(d: SharedDeck): string {
		return [
			d.author,
			t('flashcards.shared.wordCount', { count: d.wordCount }),
			d.level || '',
			d.rating && d.rating.count > 0 ? t('flashcards.shared.rating.short', { average: formatRating(d.rating.average), count: d.rating.count }) : '',
			d.mine ? (d.group?.name ?? t('flashcards.publish.everyone')) : (d.group?.name ?? ''),
			d.imports ? t('flashcards.shared.imports', { count: d.imports }) : '',
			d.mine && d.downloads !== undefined ? t('flashcards.shared.downloads', { count: d.downloads }) : ''
		]
			.filter(Boolean)
			.join(' · ');
	}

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

{#snippet deckRow(d: SharedDeck)}
	<li>
		<Row
			href={flashcardsHref({ view: 'shared-deck', id: d.id ?? 0 })}
			label={d.name}
			sub={sub(d)}
			value={d.status === 'pending' ? t('flashcards.shared.waitingShort') : d.hidden ? t('flashcards.shared.hiddenShort') : undefined}
			tone={d.status === 'pending' ? 'accent' : 'muted'}
		/>
	</li>
{/snippet}

<PageHead title={t('flashcards.title.shared')} back={flashcardsHref({ view: 'list' })} />

<form class="search" role="search" onsubmit={search}>
	<SearchField label={t('flashcards.shared.search')} placeholder={t('flashcards.shared.search')} bind:value={query} enterkeyhint="search" />
</form>
<Tabs label={t('flashcards.shared.sort.label')} tabs={sortTabs} selected={sort} onselect={resort} />

{#if phase === 'loading'}
	<Skeleton count={4} />
{:else if phase === 'error'}
	<StateNote kind="error" text={error} action={{ label: t('common.action.retry'), onclick: () => void load() }} />
{:else}
	{#if others.length === 0}
		<p class="hint">{t('flashcards.shared.none')}</p>
	{:else}
		<ul class="rows" aria-label={t('flashcards.shared.othersTitle')}>
			{#each others as d (d.id)}{@render deckRow(d)}{/each}
		</ul>
	{/if}
	<section aria-labelledby="shared-mine">
		<SectionHeading id="shared-mine" text={t('flashcards.shared.mineTitle')} />
		{#if mine.length === 0}
			<p class="hint">{t('flashcards.shared.noneMine')}</p>
		{:else}
			<ul class="rows">
				{#each mine as d (d.id)}{@render deckRow(d)}{/each}
			</ul>
		{/if}
	</section>
{/if}

<section class="file" aria-labelledby="shared-file">
	<label class="file-action">
		<span id="shared-file">{t('flashcards.shared.fileTitle')}</span>
		<input class="visually-hidden" type="file" accept=".json,application/json" disabled={fileBusy} onchange={(e) => void pickFile(e)} />
	</label>
	<p class="hint">{t('flashcards.shared.fileIntro')}</p>
	{#if fileBusy}<p role="status">{t('flashcards.shared.fileReading')}</p>{/if}
	{#if fileError}<p class="error" role="alert">{fileError}</p>{/if}
	{#if filePreview !== null}
		<SharedDeckPreview preview={filePreview} source={{ kind: 'file' }} />
	{/if}
</section>

{#if admin}
	<section aria-labelledby="shared-admin">
		<SectionHeading id="shared-admin" text={t('flashcards.shared.admin.title')} />
		{#if adminView !== null}
			<SwitchRow
				label={t('flashcards.shared.admin.requireApproval')}
				checked={adminView.requireApproval}
				disabled={adminBusy}
				onchange={(on) => void adminAct(() => setRequireApproval(on))}
			/>
			{#if adminView.pending.length === 0}
				<p class="hint">{t('flashcards.shared.admin.noneWaiting')}</p>
			{:else}
				<ul class="rows" aria-label={t('flashcards.shared.admin.waiting')}>
					{#each adminView.pending as d (d.id)}
						<li class="pending">
							<Row href={flashcardsHref({ view: 'shared-deck', id: d.id ?? 0 })} label={d.name} sub={t('flashcards.shared.byline', { author: d.author, version: d.version })} />
							<div class="pair">
								<Button variant="plain" tone="danger" disabled={adminBusy} onclick={() => void adminAct(() => takeDownSharedDeck(d.id ?? 0))}
									>{t('flashcards.shared.admin.remove')}</Button
								>
								<Button variant="plain" disabled={adminBusy} onclick={() => void adminAct(() => approveSharedDeck(d.id ?? 0))}
									>{t('flashcards.shared.admin.approve')}</Button
								>
							</div>
						</li>
					{/each}
				</ul>
			{/if}
		{/if}
		{#if adminError}<p class="error" role="alert">{adminError}</p>{/if}
	</section>
{/if}

<style>
	.search {
		margin-bottom: var(--space-1);
	}
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	section {
		margin-top: var(--space-4);
	}
	.hint {
		margin: var(--space-2) 0 0;
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	.file-action {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
		cursor: pointer;
	}
	.file-action:focus-within {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.pair {
		display: flex;
		justify-content: space-between;
	}
	.error {
		color: var(--readable-bad);
	}
</style>
