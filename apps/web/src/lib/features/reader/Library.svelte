<script lang="ts">
	// The Read place (#362, design §10 "Read"): the place tiles (Library: the free libraries; Graded; Journal, while
	// the journal is on; Add text: /reader/import), Continue (the books of this workspace as rows: a book face, the
	// chapter reached and the author, a menu with Share and Delete), Read next, Shared with you. No primary here: the
	// one big action of reading is a book row.
	import { t } from '#lib/i18n/index.ts';
	import { deleteBook, listAllBooks, listBooks, listSources } from '#lib/api/library.ts';
	import type { Book } from '#lib/api/types.ts';
	import WorkspaceLabel from '#lib/workspace/WorkspaceLabel.svelte';
	import { apiErrorMessage } from './errors';
	import { bookPhotoStore, deviceIndexedDB } from './bookPhotos';
	import { bookPdfStore } from './pdf/bookPdfs';
	import { secondSubtitleStore } from './video/secondSubtitle';
	import { lineClipStore } from './video/lineClips';
	import { workspacesWithBooks } from './libraryElsewhere';
	import { initialUploadLanguage } from './uploadLanguage';
	import { savedChapter } from './position';
	import {
		BOOKS_SOURCE,
		FEEDS_HREF,
		IMPORT_HREF,
		SOURCES_HREF,
		STORY_HREF,
		bookHref,
		sourceTabHref,
		videoHref
	} from './route';
	import {
		Button,
		ConfirmSheet,
		Face,
		IconTile,
		Menu,
		MenuItem,
		PageHead,
		Row,
		SectionHeading,
		Sheet
	} from '#lib/ui/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { aiReady } from '#lib/features/aiReady.svelte.ts';
	import { heldValue, holdValue } from '#lib/widgets/widgetLoad.svelte.ts';
	import ReadNextSection from './readNext/ReadNextSection.svelte';
	import { joinSentences } from '#lib/stats/forecast.ts';
	import { isLinkedCopy } from '#lib/api/libraryShare.ts';
	import { frameSections, membersOf, STUDY_ID } from '#lib/frame/sections.ts';
	import { GRADED_SOURCE, gradedServes } from './graded/catalogue';
	import BookSharePanel from './BookSharePanel.svelte';
	import SharedBooks from './SharedBooks.svelte';
	import { isAudioName } from './video/videoFile';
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
	// The book the delete sheet asks about, and whether its delete is under way.
	let confirming = $state<Book | null>(null);
	let confirmOpen = $state(false);
	let deleting = $state(false);
	// The book whose share sheet is open (#322).
	let sharingId = $state<number | null>(null);
	let shareOpen = $state(false);
	// The Journal tile shows while the journal is a visible member of Study (the frame's own rule).
	const journalOn = $derived(
		membersOf(STUDY_ID, frameSections(session.features, workspace?.language ?? null)).some(
			(s) => s.id === 'journal'
		)
	);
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

	// Whether the graded readers have texts in the workspace language: null until known (and offline), when the
	// tile shows; German, Russian and Portuguese have none, so no tile leads to an empty shelf.
	let graded = $state<boolean | null>(null);
	$effect(() => {
		const language = workspace?.language ?? null;
		graded = null;
		if (language === null) return;
		let stale = false;
		listSources().then(
			(sources) => {
				if (!stale) graded = gradedServes(sources, language);
			},
			() => {}
		);
		return () => {
			stale = true;
		};
	});

	$effect(() => {
		const id = workspaceId;
		const held = id === null ? undefined : heldValue<Book[]>(session, 'library', id);
		books = held ?? [];
		stale = '';
		elsewhere = [];
		actionError = '';
		status = '';
		confirmOpen = false;
		if (id === null) {
			loadSeq++;
			loading = true;
			return;
		}
		void load(id, held !== undefined);
	});

	function askDelete(book: Book): void {
		confirming = book;
		actionError = '';
		confirmOpen = true;
	}

	function share(book: Book): void {
		sharingId = book.id;
		shareOpen = true;
	}

	async function remove(book: Book): Promise<void> {
		deleting = true;
		actionError = '';
		status = '';
		try {
			await deleteBook(book.id);
			// A photo (#467), a PDF (#469), a second subtitle or line clips (#554) kept on this device for the book go with it.
			if (session.user !== null) {
				void bookPhotoStore({ indexedDB: deviceIndexedDB(), user: session.user }).delete(book.id);
				void bookPdfStore({ indexedDB: deviceIndexedDB(), user: session.user }).delete(book.id);
				void secondSubtitleStore({ indexedDB: deviceIndexedDB(), user: session.user }).delete(book.id);
				void lineClipStore({ indexedDB: deviceIndexedDB(), user: session.user }).deleteBook(book.id);
			}
			const left = books.filter((b) => b.id !== book.id);
			if (workspaceId === book.workspaceId) show(book.workspaceId, left);
			else books = left;
			status = t('reader.library.deleted', { title: book.title });
			confirmOpen = false;
		} catch (err) {
			actionError = apiErrorMessage(err, 'delete');
		} finally {
			deleting = false;
		}
	}

	/** "Chapter 2 of 3 · Lu Xun": the chapter a book row opens, of all, and the author; a video text names its video. */
	function bookSub(book: Book): string {
		if (book.video)
			return t(isAudioName(book.video.name) ? 'reader.library.audioSub' : 'reader.library.videoSub', {
				name: book.video.name
			});
		const chapter = savedChapter(book.position, book.chapterCount) + 1;
		// A pasted text has no author: its row names none rather than "Unknown author".
		if (!book.author) return t('reader.library.bookSubNoAuthor', { chapter, count: book.chapterCount });
		return t('reader.library.bookSub', { chapter, count: book.chapterCount, author: book.author });
	}
</script>

<div class="page-body library">
	<PageHead title={t('nav.read')} />

	{#if workspace}
		<nav class="places" aria-label={t('reader.places.label')}>
			<!-- Beside the Graded tile, Libraries opens the books (Gutenberg, Aozora...), so the two never lead to one tab. -->
			<IconTile
				icon="library"
				label={t('reader.places.library')}
				href={graded !== false ? sourceTabHref(BOOKS_SOURCE) : SOURCES_HREF}
			/>
			{#if graded !== false}
				<IconTile icon="graded" label={t('reader.places.graded')} href={sourceTabHref(GRADED_SOURCE)} />
			{/if}
			{#if bookLanguage}<IconTile icon="news" label={t('reader.places.feeds')} href={FEEDS_HREF} />{/if}
			{#if bookLanguage && aiReady(session)}<IconTile
					icon="ai"
					label={t('reader.places.story')}
					href={STORY_HREF}
				/>{/if}
			{#if journalOn}<IconTile icon="journal" label={t('reader.places.journal')} href="/journal" />{/if}
			{#if bookLanguage}<IconTile icon="add" label={t('reader.places.addText')} href={IMPORT_HREF} />{/if}
		</nav>
	{/if}

	<p class="status" role="status" aria-live="polite">
		{status}
	</p>

	<section class="continue" aria-labelledby="continue-heading">
		<SectionHeading id="continue-heading" text={t('reader.library.continue')}>
			{#snippet actions()}
				{#if workspace}<WorkspaceLabel {workspace} list={session.workspaces.list} size={18} />{/if}
			{/snippet}
		</SectionHeading>
		{#if actionError}
			<p class="error" role="alert">{actionError}</p>
		{/if}
		{#if stale}
			<p class="not-refreshed" role="status" title={stale}>{t('common.notRefreshed')}</p>
		{/if}
		{#if loading}
			<p class="hint">{t('reader.library.loading')}</p>
		{:else if loadError}
			<p class="error" role="alert">{loadError}</p>
			<Button onclick={() => workspaceId !== null && load(workspaceId)}>{t('reader.library.retry')}</Button>
		{:else if books.length === 0}
			<p class="hint">
				{#if workspace && !bookLanguage}{t('reader.library.unsupported')}{:else}{joinSentences([
						t('reader.library.empty'),
						bookLanguage ? t('reader.library.emptyHintAdd') : ''
					])}{/if}
			</p>
		{:else}
			<ul class="books">
				{#each books as book (book.id)}
					<li>
						<Row
							label={book.title}
							lang={book.language}
							sub={bookSub(book)}
							href={book.video
								? videoHref(book.id)
								: bookHref(book.id, savedChapter(book.position, book.chapterCount))}
						>
							{#snippet lead()}<Face name={book.title} shape="book" lang={book.language} />{/snippet}
						</Row>
						<Menu icon="more" label={t('reader.library.moreNamed', { title: book.title })}>
							{#if canShare && !isLinkedCopy(book)}
								<MenuItem icon="share" onselect={() => share(book)}>
									{t('reader.share.button')}
								</MenuItem>
							{/if}
							<MenuItem icon="delete" tone="bad" onselect={() => askDelete(book)}>
								{t('reader.editor.delete')}
							</MenuItem>
						</Menu>
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	{#if workspace}
		{#key workspace.id}<ReadNextSection {workspace} />{/key}
	{/if}

	{#if !loading && !loadError && books.length === 0 && others.length > 0}
		<section class="elsewhere" aria-labelledby="elsewhere-heading">
			<SectionHeading id="elsewhere-heading" text={t('reader.library.elsewhere')} />
			<ul>
				{#each others as { workspace: other, count } (other.id)}
					<li>
						<span>
							{t('reader.library.booksIn', { count })}
							<WorkspaceLabel workspace={other} list={session.workspaces.list} withLanguage />
						</span>
						<Button onclick={() => session.workspaces.select(other.id)}>
							{t('reader.library.switch')}
						</Button>
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	{#if canShare && workspace && workspaceId !== null}
		{#key workspaceId}<SharedBooks {workspaceId} language={workspace.language} />{/key}
	{/if}
</div>

{#if confirming}
	{@const book = confirming}
	<ConfirmSheet
		bind:open={confirmOpen}
		title={t('reader.library.deleteQuestion')}
		text={t('reader.library.deleteText', { title: book.title })}
		confirmLabel={t('reader.editor.yesDelete')}
		busy={deleting}
		error={actionError}
		onconfirm={() => void remove(book)}
	/>
{/if}

{#if sharingId !== null}
	{@const id = sharingId}
	<Sheet
		bind:open={shareOpen}
		title={t('reader.share.title')}
		label={t('reader.share.title')}
		onclose={() => (sharingId = null)}
	>
		<BookSharePanel bookId={id} />
	</Sheet>
{/if}

<style>
	.places {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: var(--space-2);
		margin-top: var(--space-2);
	}

	.status:empty {
		margin: 0;
	}

	.continue {
		margin-top: var(--space-4);
	}

	.not-refreshed {
		margin: 0 0 var(--space-3);
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.hint {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.books,
	.elsewhere ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.books li {
		display: flex;
		align-items: center;
		gap: var(--space-1);
	}

	.books li > :global(.row) {
		flex: 1;
		min-width: 0;
	}

	.elsewhere li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2) var(--space-4);
		padding-block: var(--space-2);
		border-bottom: 1px solid var(--hair);
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
