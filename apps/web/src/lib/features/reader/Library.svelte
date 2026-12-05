<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { deleteBook, listAllBooks, listBooks } from '#lib/api/library.ts';
	import type { Book } from '#lib/api/types.ts';
	import WorkspaceLabel from '#lib/workspace/WorkspaceLabel.svelte';
	import { languageLabel } from '#lib/languages/index.ts';
	import { apiErrorMessage } from './errors';
	import { workspacesWithBooks } from './libraryElsewhere';
	import { initialUploadLanguage } from './uploadLanguage';
	import { savedChapter } from './position';
	import { SOURCES_HREF, bookHref } from './route';
	import { Button } from '#lib/ui/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { heldValue, holdValue } from '#lib/widgets/widgetLoad.svelte.ts';
	import ReadNextSection from './readNext/ReadNextSection.svelte';
	import ImportPanel from './ImportPanel.svelte';
	import { sourceLabel } from './textImport';
	import { joinSentences } from '#lib/stats/forecast.ts';
	import { isLinkedCopy } from '#lib/api/libraryShare.ts';
	import BookSharePanel from './BookSharePanel.svelte';
	import SharedBooks from './SharedBooks.svelte';
	const session = useSession();

	// The library of the selected workspace: switching the workspace in
	// the header shows that workspace's books, and imports go there.
	const workspace = $derived(session.workspaces.current);
	const workspaceId = $derived(workspace?.id ?? null);
	// The language books of this workspace must have; '' when the reader
	// does not support the workspace's language (no imports then).
	const bookLanguage = $derived(initialUploadLanguage(workspace?.language ?? null));

	let books = $state<Book[]>([]);
	let loading = $state(true);
	let loadError = $state('');
	// A refresh failed while the last books of this session are shown (#290).
	let stale = $state('');
	let actionError = $state('');
	let status = $state('');
	let confirmingId = $state<number | null>(null);
	let deletingId = $state<number | null>(null);
	// The book whose share panel is open (#322).
	let sharingId = $state<number | null>(null);
	const canShare = $derived(session.permissions.can('shareTexts'));
	// When this library is empty: the user's books in other workspaces
	// (after the upgrade they may sit in another workspace than this one).
	let elsewhere = $state<Book[]>([]);
	const others = $derived(workspacesWithBooks(elsewhere, session.workspaces.list, workspaceId ?? undefined));

	// A response for a workspace that is no longer selected is dropped.
	let loadSeq = 0;

	/** The books shown: held for the session, so the library opened again shows them at once (#290). */
	function show(id: number, list: Book[]): void {
		books = list;
		holdValue(session, 'library', id, list);
	}

	async function load(id: number, held = false): Promise<void> {
		const seq = ++loadSeq;
		loading = !held;
		loadError = '';
		try {
			const list = await listBooks(id);
			if (seq !== loadSeq) return;
			show(id, list);
			stale = '';
			if (list.length === 0) {
				// Only a hint: a failure here leaves the plain empty state.
				const all = await listAllBooks().catch(() => [] as Book[]);
				if (seq !== loadSeq) return;
				elsewhere = all;
			}
		} catch (err) {
			if (seq !== loadSeq) return;
			if (held) stale = apiErrorMessage(err, 'list');
			else {
				books = [];
				loadError = apiErrorMessage(err, 'list');
			}
		} finally {
			if (seq === loadSeq) loading = false;
		}
	}

	$effect(() => {
		const id = workspaceId;
		const held = id === null ? undefined : heldValue<Book[]>(session, 'library', id);
		books = held ?? [];
		stale = '';
		elsewhere = [];
		actionError = '';
		status = '';
		confirmingId = null;
		if (id === null) {
			loadSeq++;
			loading = true;
			return;
		}
		void load(id, held !== undefined);
	});

	/** A text imported in this workspace goes to the top of the list (the import panel says so and links it). */
	function imported(book: Book): void {
		actionError = '';
		status = '';
		if (book.workspaceId === workspaceId) show(book.workspaceId, [book, ...books.filter((b) => b.id !== book.id)]);
	}

	async function remove(book: Book): Promise<void> {
		deletingId = book.id;
		actionError = '';
		status = '';
		try {
			await deleteBook(book.id);
			const left = books.filter((b) => b.id !== book.id);
			if (workspaceId === book.workspaceId) show(book.workspaceId, left);
			else books = left;
			status = t('reader.library.deleted', { title: book.title });
			confirmingId = null;
		} catch (err) {
			actionError = apiErrorMessage(err, 'delete');
		} finally {
			deletingId = null;
		}
	}
</script>

<div class="page-body library">
	<h1 class="heading">
		{t('reader.library.title')}
		{#if workspace}<WorkspaceLabel {workspace} list={session.workspaces.list} size={18} />{/if}
	</h1>

	{#if workspace}
		{#key workspace.id}<ReadNextSection {workspace} />{/key}
		<section class="upload" aria-labelledby="upload-heading">
			<h2 id="upload-heading">{t('reader.import.heading')}</h2>
			{#if bookLanguage && workspaceId !== null}
				{#if session.permissions.can('uploadTexts')}
					<p class="hint">
						{t('reader.import.hint', { language: languageLabel(bookLanguage) })}
					</p>
					{#key workspaceId}<ImportPanel {workspaceId} language={bookLanguage} onimported={imported} />{/key}
				{:else}
					<!-- #319: the server refuses uploads and imports; the curated sources stay open. -->
					<p class="hint">{t('groups.permissions.off.uploadTexts')}</p>
				{/if}
				<p>
					<Msg key="reader.library.browse">{#snippet link(text: string)}<a href={SOURCES_HREF}>{text}</a>{/snippet}</Msg>
				</p>
			{:else}
				<p class="hint">
					{t('reader.library.unsupported')}
				</p>
			{/if}
		</section>
	{/if}

	<p class="status" role="status" aria-live="polite">
		{status}
	</p>
	{#if actionError}
		<p class="error" role="alert">{actionError}</p>
	{/if}

	{#if stale}
		<p class="not-refreshed" role="status" title={stale}>{t('common.notRefreshed')}</p>
	{/if}
	{#if loading}
		<p>{t('reader.library.loading')}</p>
	{:else if loadError}
		<p class="error" role="alert">{loadError}</p>
		<Button onclick={() => workspaceId !== null && load(workspaceId)}>{t('reader.library.retry')}</Button>
	{:else if books.length === 0}
		<p>
			{joinSentences([t('reader.library.empty'), bookLanguage ? t('reader.library.emptyHintImport') : ''])}
		</p>
		{#if others.length > 0}
			<section class="elsewhere" aria-labelledby="elsewhere-heading">
				<h2 id="elsewhere-heading">{t('reader.library.elsewhere')}</h2>
				<ul>
					{#each others as { workspace: other, count } (other.id)}
						<li>
							<span>
								{t('reader.library.booksIn', { count })}
								<WorkspaceLabel workspace={other} list={session.workspaces.list} withLanguage />
							</span>
							<Button onclick={() => session.workspaces.select(other.id)}>{t('reader.library.switch')}</Button>
						</li>
					{/each}
				</ul>
			</section>
		{/if}
	{:else}
		<ul class="books">
			{#each books as book (book.id)}
				<li>
					<div class="info">
						<a
							class="title"
							lang={book.language}
							href={bookHref(book.id, savedChapter(book.position, book.chapterCount))}>{book.title}</a
						>
						<span class="meta">
							<span lang={book.language}>{book.author || t('reader.library.unknownAuthor')}</span> · {languageLabel(
								book.language
							)} · {sourceLabel(book.source)} · {t('reader.library.chapters', { count: book.chapterCount })}
						</span>
					</div>
					{#if confirmingId === book.id}
						<span class="confirm" role="group" aria-label={t('reader.library.confirmDelete', { title: book.title })}>
							{t('reader.library.deleteQuestion')}
							<Button variant="primary" tone="danger" onclick={() => remove(book)} disabled={deletingId === book.id}>
								{t('reader.editor.yesDelete')}
							</Button>
							<Button onclick={() => (confirmingId = null)}>{t('common.action.cancel')}</Button>
						</span>
					{:else}
						{#if canShare && !isLinkedCopy(book)}
							<Button
								aria-label={t('reader.share.buttonNamed', { title: book.title })}
								aria-expanded={sharingId === book.id}
								onclick={() => (sharingId = sharingId === book.id ? null : book.id)}>{t('reader.share.button')}</Button
							>
						{/if}
						<Button
							tone="danger"
							aria-label={t('reader.library.deleteNamed', { title: book.title })}
							onclick={() => (confirmingId = book.id)}>{t('reader.editor.delete')}</Button
						>
					{/if}
					{#if sharingId === book.id}
						<BookSharePanel bookId={book.id} onclose={() => (sharingId = null)} />
					{/if}
				</li>
			{/each}
		</ul>
	{/if}

	{#if canShare && workspace && workspaceId !== null}
		{#key workspaceId}<SharedBooks {workspaceId} language={workspace.language} />{/key}
	{/if}
</div>

<style>
	.not-refreshed {
		margin: 0 0 var(--space-3);
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.upload,
	.books {
		margin-top: var(--space-6);
	}

	.heading {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}

	.hint {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.elsewhere ul {
		list-style: none;
		padding: 0;
	}

	.elsewhere li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2) var(--space-4);
		padding-block: var(--space-2);
		border-bottom: 1px solid var(--hair);
	}

	.books {
		list-style: none;
		padding: 0;
	}

	.books li {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: center;
		gap: var(--space-2);
		padding-block: var(--space-3);
		border-bottom: 1px solid var(--hair);
	}

	.info {
		display: flex;
		flex-direction: column;
	}

	.title {
		font-weight: var(--weight-strong);
	}

	.meta {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.confirm {
		display: inline-flex;
		gap: var(--space-1);
		align-items: center;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
