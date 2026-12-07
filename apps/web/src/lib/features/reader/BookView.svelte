<script lang="ts">
	// The book reader (#418): the state, data and effects live in BookReader (bookReader.svelte.ts) and its parts;
	// this view keeps the context reads, the route's props, `$props.id()` and the markup.
	import { t } from '#lib/i18n/index.ts';
	import { useShortcuts } from '#lib/shortcuts/store.svelte.ts';
	import BookmarksPanel from './BookmarksPanel.svelte';
	import ChapterText from './ChapterText.svelte';
	import ReadingRuler from './ReadingRuler.svelte';
	import DisplayPanel from './DisplayPanel.svelte';
	import WordsPanel from './WordsPanel.svelte';
	import { wordCountsSupported } from './wordsPanel';
	import HighlightEditor from './HighlightEditor.svelte';
	import HighlightsPanel from './HighlightsPanel.svelte';
	import GroupHighlights from './GroupHighlights.svelte';
	import PopupStackView from './PopupStackView.svelte';
	import ReaderRail from './ReaderRail.svelte';
	import ContentsPanel from './ContentsPanel.svelte';
	import { IconButton, ProgressLine } from '#lib/ui/index.ts';
	import type { RailTab } from './railState';
	import { chapterTitle, formatPosition } from './position';
	import { verticalSupported } from './vertical';
	import { LIBRARY_HREF, bookHref, type SourcePlace } from './route';
	import { useApp, useSession } from '#lib/context/context.ts';
	import ReadAloudBar from './ReadAloudBar.svelte';
	import { BookReader } from './bookReader.svelte';

	const session = useSession();
	const app = useApp();

	let { id, chapter, at = null }: { id: number; chapter: number; at?: SourcePlace | null } = $props();

	const chapterTitleId = $props.id();

	const reader = new BookReader({ session, app, shortcuts: useShortcuts(), id: () => id, chapter: () => chapter, at: () => at });
</script>

<!-- The one button for the rail below 1000px: in the row above the text. -->
{#snippet railButton(bind: (el: HTMLElement | undefined) => void)}
	{#if reader.book && reader.rail.mode === 'sheet'}
		<span class="rail-button">
			<IconButton
				label={reader.railAlert ? `${t('reader.rail.marks')} ${t('reader.rail.attention')}` : t('reader.rail.marks')}
				icon="contents"
				placement="below-end"
				aria-haspopup="dialog"
				aria-expanded={reader.rail.drawerOpen}
				aria-controls="reader-rail-sheet"
				bind:element={() => undefined, bind}
				onclick={() => {
					if (reader.activeTab === 'display') reader.rail.selectTab('contents');
					reader.rail.drawerOpen = true;
				}}
			/>
			{#if reader.railAlert}<span class="dot" aria-hidden="true"></span>{/if}
		</span>
	{/if}
{/snippet}

{#snippet chapterNav()}
	{#if reader.chapterCount > 1}
		<nav class="chapters" aria-label={t('reader.book.chaptersEnd')}>
			{#if chapter > 0}
				<IconButton href={bookHref(id, chapter - 1)} label={t('reader.book.previousChapter')} icon="back" placement="above" />
			{/if}
			{#if chapter < reader.chapterCount - 1}
				<span class="next"
					><IconButton href={bookHref(id, chapter + 1)} label={t('reader.book.nextChapter')} icon="forward" placement="above" /></span
				>
			{/if}
		</nav>
	{/if}
	{#if chapter === reader.chapterCount - 1 && wordCountsSupported(reader.book?.language ?? '')}
		<!-- The end of the book (#183): what to read next, on the library page. -->
		<p class="read-next-link"><a href={`${LIBRARY_HREF}#read-next`}>{t('reader.readNext.endLink')}</a></p>
	{/if}
{/snippet}

<div class="page-body book" class:column={reader.book !== null && reader.rail.mode === 'column'}>
	<div class="reading">
		<!-- The reader's top row (Reader board): back to Read, the book's title, then the bookmark of the place at the
		     top of the screen, read aloud, and on a phone the contents (bookmarks, highlights, words) and display
		     sheets; under it the book's progress by chapter. -->
		<div class="top-row">
			<IconButton href={LIBRARY_HREF} label={t('reader.sources.back')} icon="back" />
			{#if reader.book}<h1 class="book-title" lang={reader.book.language}>{reader.book.title}</h1>{:else}<span class="book-title"></span>{/if}
			<span class="top-actions">
				{#if reader.book && reader.content}
					<IconButton
						label={reader.hereBookmark ? t('reader.bookmarks.remove') : t('reader.bookmarks.addHere')}
						icon="bookmark"
						pressed={reader.hereBookmark !== null}
						disabled={!reader.canToggle && !reader.bookmarksFailed}
						placement="below-end"
						onclick={reader.toggleBookmark}
					/>
				{/if}
				{#if reader.aloud.canReadAloud && !reader.aloud.player.open}
					<IconButton
						label={t('reader.aloud.start')}
						icon="sound"
						placement="below-end"
						bind:element={reader.aloud.button}
						onclick={() => reader.aloud.start(reader.aloud.selectionNow())}
					/>
				{/if}
				<span class="page-rail-button">{@render railButton((el) => (reader.rail.pageButton = el))}</span>
				{#if reader.book && reader.rail.mode === 'sheet' && reader.hasDisplay}
					<IconButton
						label={t('reader.rail.display')}
						icon="display"
						placement="below-end"
						aria-haspopup="dialog"
						onclick={() => {
							reader.rail.selectTab('display');
							reader.rail.drawerOpen = true;
						}}
					/>
				{/if}
			</span>
		</div>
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
					<button type="button" onclick={() => reader.retryReadings(`${id}:${chapter}:${reader.variant}`)}>{t('reader.words.tryAgain')}</button>
				</p>
			{/if}

			{#if reader.chapterError}
				<p class="error" role="alert">{reader.chapterError}</p>
				<button type="button" onclick={() => reader.loadChapter(id, chapter)}>{t('reader.library.retry')}</button>
			{:else if !reader.content || reader.content.n !== chapter}
				<p aria-live="polite">{t('reader.book.loadingChapter')}</p>
			{:else}
				<!-- Vertical text (#150): the article is the one column, scrolling sideways; a labelled, focusable region
				     so the keyboard can scroll it (the page itself never scrolls sideways). -->
				<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
				<article
					class:vertical={reader.display.vertical}
					bind:this={reader.display.column}
					tabindex={reader.display.vertical ? 0 : undefined}
					role={reader.display.vertical ? 'region' : undefined}
					aria-labelledby={reader.display.vertical ? chapterTitleId : undefined}
				>
					<h2 id={chapterTitleId} class="chapter-title" lang={reader.content.data.title.trim() ? reader.textLang : undefined}>
						{chapterTitle(reader.content.data.title, reader.content.n)}
					</h2>
					<ChapterText
						paragraphs={reader.paragraphs}
						display={reader.display.settings}
						pieces={reader.readings.pieces}
						words={reader.readings.words}
						reveal={reader.reveal}
						showAll={reader.showAll}
						lang={reader.textLang}
						lookup={reader.lookup}
						marked={reader.marked}
						highlights={reader.marks.visible.drawn}
						onhighlight={reader.marks.editFromText}
						vertical={reader.display.vertical}
						bind:container={reader.container}
					/>
					<ReadingRuler column={reader.container} enabled={(app.theme.preview ?? app.theme.appearance).readingRuler} />
				</article>
				{@render chapterNav()}
				{#if reader.display.vertical && reader.lookup.info !== null}
					<!-- Room under the column, so the phone sheet can lift a word at its foot (keepWordAbove). -->
					<div class="sheet-room" aria-hidden="true"></div>
				{/if}
			{/if}
			{#if reader.aloud.player.open}
				<ReadAloudBar
					player={reader.aloud.player}
					language={reader.aloud.bookLanguage}
					onrate={(rate) => void reader.aloud.change({ rate })}
					onshadowing={(shadowing) => void reader.aloud.change({ shadowing })}
					bind:pauseButton={reader.aloud.pause}
					bind:element={reader.aloud.bar}
				/>
			{/if}

			<footer class="credits">
				{#if reader.book.attribution}<p class="attribution">{reader.book.attribution}</p>{/if}
				{#if reader.book.licenseNote}<p>{reader.book.licenseNote}</p>{/if}
				{#if reader.sourceUrl}
					<p>
						{t('reader.book.source')}
						<a href={reader.sourceUrl} target="_blank" rel="noopener noreferrer">{reader.book.source || reader.sourceUrl}</a>
					</p>
				{:else if reader.book.source}
					<p>{t('reader.book.sourceNamed', { source: reader.book.source })}</p>
				{/if}
			</footer>

			<PopupStackView lookup={reader.lookup} studyWorkspaceId={reader.studyWorkspaceId} highlighter={reader.marks.highlighter} stateLine={reader.words.wordStateLine} />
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
				{#if tab === 'contents'}
					<ContentsPanel
						titles={reader.contentsTitles}
						current={chapter}
						hrefOf={(n) => bookHref(id, n)}
						lang={reader.textLang}
						onjump={reader.rail.closeSheet}
					/>
				{:else if tab === 'display'}
					<DisplayPanel
						display={reader.display.settings}
						hasBookRuby={reader.hasRuby}
						showAll={reader.showAll}
						onchange={reader.display.change}
						ontoggleAll={() => reader.reveal.toggleAll()}
						script={reader.book?.language === 'zh'
							? { value: reader.prefs.variant, onchange: (v) => (reader.prefs.variant = v), error: reader.variantError || undefined }
							: undefined}
						writing={verticalSupported(reader.book?.language ?? '')
							? { mode: reader.display.writingMode, declared: reader.display.declaredVertical, onchange: reader.display.changeWritingMode }
							: undefined}
						error={reader.display.notice}
						notice={reader.readings.failed > 0 ? t('reader.book.readingsFailed') : ''}
					/>
				{:else if tab === 'bookmarks'}
					<BookmarksPanel
						list={reader.bookmarks}
						lang={reader.textLang}
						titles={reader.chapterTitles}
						onjump={reader.jumpFromRail}
						here={reader.hereBookmark}
						canToggle={reader.canToggle}
						failed={reader.bookmarksFailed}
						ontoggle={reader.toggleBookmark}
					/>
				{:else if tab === 'words'}
					<WordsPanel
						resetKey={`${reader.words.chapterKey}:${reader.studyWorkspaceId ?? ''}`}
						cards={reader.indexState}
						oncardsretry={reader.retryIndex}
						lang={reader.book?.language ?? ''}
						chapter={reader.words.chapterCounted}
						progress={reader.readings.progress}
						failed={reader.readings.failed}
						onretry={() => reader.retryReadings(reader.words.chapterKey)}
						book={reader.words.bookCounted}
						bookProgress={reader.words.bookProgress}
						bookFailed={reader.words.bookFailed}
						oncountbook={() => void reader.words.countBook()}
						oncancelbook={reader.words.cancelBook}
						decks={reader.studyDecks}
						onadd={reader.words.addFromPanel}
						onmark={reader.words.markFromPanel}
					/>
				{:else}
					<HighlightsPanel
						list={reader.marks.list}
						lang={reader.textLang}
						titles={reader.chapterTitles}
						changed={reader.marks.changedIds}
						onjump={reader.marks.jumpToHighlight}
						onedit={reader.marks.editFromPanel}
						onretry={() => void reader.marks.list.load(id)}
					/>
					{#if session.permissions.can('shareTexts')}
						{#key id}<GroupHighlights
								bookId={id}
								lang={reader.textLang}
								titles={reader.chapterTitles}
								onjump={(h) => {
									reader.rail.closeSheet();
									if (!reader.jumpTo(formatPosition(h.chapter, h.paragraph))) reader.marks.list.error = t('reader.book.highlightMissing');
								}}
							/>{/key}
					{/if}
				{/if}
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
	/* The reading ruler (#234) is drawn behind the text: the article is its positioned, isolated host. */
	article {
		position: relative;
		isolation: isolate;
	}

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

	/* The top row (Reader board): 44px icon buttons around the title, which takes the room left and is cut with an
	   ellipsis; on a narrow phone at a large interface size the actions wrap to a line of their own. */
	.top-row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1);
		margin-bottom: var(--space-2);
	}

	.book-title {
		/* One line with the icons on a phone (back, a short title, four icons); a large interface wraps the icons. */
		flex: 1 1 5rem;
		min-width: 0;
		margin: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-family: var(--font-hanzi);
		font-size: var(--font-size-m);
		font-weight: var(--weight-bold);
	}

	.top-actions {
		display: inline-flex;
		flex: none;
		justify-content: flex-end;
		align-items: center;
		margin-inline-start: auto;
		color: var(--readable-muted);
	}

	.chapter-title {
		margin: var(--space-4) 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-medium);
		color: var(--readable-muted);
	}

	/* Vertical text (#150): one column of the window's height less the reader's chrome (between 16em and 40em of
	   the reader text), its lines right to left, scrolling sideways inside the page. */
	article.vertical {
		writing-mode: vertical-rl;
		/* An orthogonal flow sizes its block axis (the width) to its content: hold it to the reading column. */
		width: 100%;
		max-width: 100%;
		inline-size: clamp(20rem, calc(100svh - 11rem - var(--bottom-bar-space, 0px)), 50rem);
		max-inline-size: none;
		overflow-x: auto;
		overflow-y: hidden;
		overscroll-behavior-x: contain;
	}

	article.vertical:focus-visible {
		outline: 2px solid var(--focus-colour);
		outline-offset: 2px;
	}

	article.vertical .chapter-title {
		margin: 0 0 0 var(--space-4);
	}

	.sheet-room {
		display: none;
	}

	@media (max-width: 719.98px) {
		.sheet-room {
			display: block;
			block-size: 70svh;
		}
	}

	.chapters {
		display: flex;
		justify-content: space-between;
		gap: var(--space-3);
		margin: var(--space-4) 0;
	}

	.read-next-link {
		margin: var(--space-2) 0 var(--space-4);
		text-align: end;
	}

	.chapters .next {
		margin-inline-start: auto;
	}

	.rail-button {
		position: relative;
		display: inline-flex;
	}

	.dot {
		position: absolute;
		top: 0.2rem;
		inset-inline-end: 0.2rem;
		width: 0.5rem;
		height: 0.5rem;
		border-radius: 50%;
		background: var(--bad);
		/* A --panel ring keeps the dot apart from the icon under it. */
		outline: 2px solid var(--panel);
		pointer-events: none;
	}

	.credits {
		margin-top: var(--space-6);
		padding-top: var(--space-3);
		border-top: 1px solid var(--hair);
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}

	.credits p {
		margin: var(--space-1) 0;
	}

	/* Aozora attributions are several lines (底本, 入力, 校正...). */
	.attribution {
		white-space: pre-line;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}

	@media (forced-colors: active) {
		.dot {
			background: Highlight;
		}
	}
</style>
