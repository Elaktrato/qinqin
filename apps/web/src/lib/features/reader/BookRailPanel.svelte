<script lang="ts">
	// The panel of the reader's open rail tab (#418, from BookView): contents, display, bookmarks, words or
	// highlights (with the group's highlights when the learner may share texts).
	import { t } from '#lib/i18n/index.ts';
	import BookmarksPanel from './BookmarksPanel.svelte';
	import DisplayPanel from './DisplayPanel.svelte';
	import WordsPanel from './WordsPanel.svelte';
	import HighlightsPanel from './HighlightsPanel.svelte';
	import GroupHighlights from './GroupHighlights.svelte';
	import ContentsPanel from './ContentsPanel.svelte';
	import type { RailTab } from './railState';
	import { formatPosition } from './position';
	import { verticalSupported } from './vertical';
	import { bookHref } from './route';
	import { hasInWordReadings } from '#lib/languages/profiles.ts';
	import type { BookReader } from './bookReader.svelte';

	let { reader, id, chapter, tab }: { reader: BookReader; id: number; chapter: number; tab: RailTab } = $props();
</script>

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
		stress={hasInWordReadings(reader.book?.language ?? '')}
		showAll={reader.showAll}
		onchange={reader.display.change}
		ontoggleAll={() => reader.reveal.toggleAll()}
		script={reader.book?.language === 'zh'
			? {
					value: reader.prefs.variant,
					onchange: (v) => (reader.prefs.variant = v),
					error: reader.variantError || undefined
				}
			: undefined}
		writing={verticalSupported(reader.book?.language ?? '')
			? {
					mode: reader.display.writingMode,
					declared: reader.display.declaredVertical,
					onchange: reader.display.changeWritingMode
				}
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
	{#if reader.session.permissions.can('shareTexts')}
		{#key id}<GroupHighlights
				bookId={id}
				lang={reader.textLang}
				titles={reader.chapterTitles}
				onjump={(h) => {
					reader.rail.closeSheet();
					if (!reader.jumpTo(formatPosition(h.chapter, h.paragraph)))
						reader.marks.list.error = t('reader.book.highlightMissing');
				}}
			/>{/key}
	{/if}
{/if}
