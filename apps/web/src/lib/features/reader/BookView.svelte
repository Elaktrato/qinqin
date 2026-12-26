<script lang="ts">
	import { untrack } from 'svelte';
	// The book reader (#418): the state, data and effects live in BookReader (bookReader.svelte.ts) and its parts;
	// this view keeps the context reads, the route's props, `$props.id()` and the markup.
	import { t } from '#lib/i18n/index.ts';
	import { useShortcuts } from '#lib/shortcuts/store.svelte.ts';
	import HighlightEditor from './HighlightEditor.svelte';
	import PopupStackView from './PopupStackView.svelte';
	import ReaderRail from './ReaderRail.svelte';
	import { ProgressLine } from '#lib/ui/index.ts';
	import type { RailTab } from './railState';
	import type { SourcePlace } from './route';
	import { useApp, useSession } from '#lib/context/context.ts';
	import ReadAloudBar from './ReadAloudBar.svelte';
	import { BookReader } from './bookReader.svelte';
	import { SentenceExplainer } from './sentenceExplainer.svelte';
	import BookTopRow from './BookTopRow.svelte';
	import BookChapter from './BookChapter.svelte';
	import BookCredits from './BookCredits.svelte';
	import BookRailPanel from './BookRailPanel.svelte';

	const session = useSession();
	const app = useApp();

	let { id, chapter, at = null }: { id: number; chapter: number; at?: SourcePlace | null } = $props();

	const chapterTitleId = $props.id();

	const reader = new BookReader({
		session,
		app,
		shortcuts: useShortcuts(),
		id: () => id,
		chapter: () => chapter,
		at: () => at
	});
	// Explain this sentence: the book's language, explained in its workspace's journal explanation language.
	const explainer = new SentenceExplainer({
		language: () => reader.book?.language ?? '',
		textLang: () => reader.textLang,
		workspaceId: () => reader.studyWorkspaceId
	});
	// Another book closes an open explanation: it belongs to the book it was asked in.
	$effect(() => {
		void id;
		untrack(() => explainer.close());
	});
</script>

<div class="page-body book" class:column={reader.book !== null && reader.rail.mode === 'column'}>
	<div class="reading">
		<!-- The reader's top row (Reader board, BookTopRow); under it the book's progress by chapter. -->
		<BookTopRow {reader} />
		{#if reader.book && reader.chapterCount > 1}
			<ProgressLine
				label={t('reader.book.progressLabel')}
				value={chapter + 1}
				max={reader.chapterCount}
				text={t('reader.book.progress', { n: chapter + 1, count: reader.chapterCount })}
			/>
		{/if}

		{#if reader.bookError}
			<p class="error" role="alert">{reader.bookError}</p>
			<button type="button" onclick={() => reader.loadBook(id)}>{t('reader.library.retry')}</button>
		{:else if !reader.book}
			<p aria-live="polite">{t('reader.book.loading')}</p>
		{:else}
			{#if reader.variantError}<p class="error" role="alert">{reader.variantError}</p>{/if}

			{#if reader.display.notice}<p class="error" role="alert">{reader.display.notice}</p>{/if}
			{#if reader.readings.failed > 0}
				<p role="status">
					{t('reader.book.readingsFailed')}
					<button type="button" onclick={() => reader.retryReadings(`${id}:${chapter}:${reader.variant}`)}>
						{t('reader.words.tryAgain')}
					</button>
				</p>
			{/if}

			{#if reader.chapterError}
				<p class="error" role="alert">{reader.chapterError}</p>
				<button type="button" onclick={() => reader.loadChapter(id, chapter)}>
					{t('reader.library.retry')}
				</button>
			{:else if !reader.content || reader.content.n !== chapter}
				<p aria-live="polite">{t('reader.book.loadingChapter')}</p>
			{:else}
				<BookChapter {reader} {id} {chapter} content={reader.content} {chapterTitleId} />
			{/if}
			{#if reader.aloud.player.open}
				<ReadAloudBar
					player={reader.aloud.player}
					language={reader.aloud.bookLanguage}
					onrate={(rate) => void reader.aloud.change({ rate })}
					onshadowing={(shadowing) => void reader.aloud.change({ shadowing })}
					hideText={reader.aloud.hideText}
					onhidetext={(on) => reader.aloud.setHideText(on)}
					bind:pauseButton={reader.aloud.pause}
					bind:element={reader.aloud.bar}
				/>
			{/if}

			<BookCredits book={reader.book} sourceUrl={reader.sourceUrl} />

			<PopupStackView
				lookup={reader.lookup}
				studyWorkspaceId={reader.studyWorkspaceId}
				highlighter={reader.marks.highlighter}
				stateLine={reader.words.wordStateLine}
				explainer={reader.book?.language ? explainer : null}
			/>
			<!-- An each over at most one item: a new key is a fresh editor, and
			     the closing one keeps its own values while it is torn down. -->
			{#each reader.marks.editor ? [reader.marks.editor] : [] as open (open.key)}
				<HighlightEditor
					list={reader.marks.list}
					id={open.id}
					anchor={open.anchor}
					lang={reader.textLang}
					focusNote={open.focusNote}
					notice={open.notice}
					initialNote={open.initialNote}
					pending={open.body !== undefined}
					failure={open.failure}
					oncolor={reader.marks.rememberColor}
					ondraft={(d) => (reader.marks.editorDraft = d)}
					onretry={(d) => void reader.marks.retryAdd(d)}
					onclose={(how) => void reader.marks.closeEditor(how)}
				/>
			{/each}
		{/if}
	</div>

	{#if reader.book}
		<ReaderRail
			tabs={reader.railTabs}
			active={reader.activeTab}
			onSelect={reader.rail.selectTab}
			open={reader.rail.railOpen}
			onToggle={reader.rail.toggleRail}
			mode={reader.rail.mode}
			opener={reader.rail.sheetOpener}
			bookmarkStatus={reader.bookmarks.announcement}
			highlightStatus={reader.marks.live}
		>
			{#snippet panel(tab: RailTab)}
				<BookRailPanel {reader} {id} {chapter} {tab} />
			{/snippet}
		</ReaderRail>
	{/if}

	<!-- Outside the rail, so they are heard while it is collapsed or closed. -->
	<p class="visually-hidden" role="status" aria-live="polite">{reader.bookmarks.announcement}</p>
	<p class="visually-hidden" role="alert">{reader.bookmarkAlert}</p>
	<p class="visually-hidden" role="status" aria-live="polite">{reader.marks.live}</p>
	<p class="visually-hidden" role="alert">{reader.marks.alert}</p>
	<!-- Read aloud: state changes only (readAloudText.ts), never each sentence. -->
	<p class="visually-hidden" role="status" aria-live="polite">{reader.aloud.live}</p>
</div>

<style>
	/* The reading page (design §9 "Reader"): the text column gets the width,
	   centred in the space left of the rail; the rail sits at the right edge. */
	.book {
		max-width: none;
		padding-block: var(--space-5) var(--space-6);
	}

	.book.column {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: start;
		padding-inline-end: 0;
		padding-block-start: 0;
	}

	.reading {
		min-width: 0;
		/* 40em of the reader text (1.25rem): the line length the design gives it. */
		max-width: 50rem;
		margin-inline: auto;
	}

	/* The padding sits outside the 50rem text width. */
	.book.column .reading {
		padding: var(--space-5) var(--space-6) 0;
		box-sizing: content-box;
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
