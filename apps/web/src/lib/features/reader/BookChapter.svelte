<script lang="ts">
	// The open chapter (#418, from BookView): its heading, text and reading ruler in the <article>, the chapter
	// links under it, and the room under a vertical column for the phone sheet. Listen first hides the text (blurred,
	// inert) until the learner shows it; a graded text's own questions about the chapter follow the article.
	import { tick, untrack } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import type { Chapter } from '#lib/api/types.ts';
	import { Button, IconButton } from '#lib/ui/index.ts';
	import { gradedCatalogue } from '#lib/api/library.ts';
	import type { GradedText } from '#lib/api/types.ts';
	import GlossList from './graded/GlossList.svelte';
	import { chapterGlosses } from './graded/catalogue';
	import BookPhoto from './BookPhoto.svelte';
	import ComprehensionCheck from './ComprehensionCheck.svelte';
	import ChapterQuestions from './ChapterQuestions.svelte';
	import { passageOf } from './comprehension';
	import ChapterText from './ChapterText.svelte';
	import ReadingRuler from './ReadingRuler.svelte';
	import { wordCountsSupported } from './wordsPanel';
	import { chapterTitle } from './position';
	import { LIBRARY_HREF, bookHref } from './route';
	import { reducedMotion } from './readerDisplay.svelte';
	import type { BookReader } from './bookReader.svelte';

	let {
		reader,
		id,
		chapter,
		content,
		chapterTitleId
	}: {
		reader: BookReader;
		id: number;
		chapter: number;
		content: { n: number; data: Chapter };
		chapterTitleId: string;
	} = $props();

	// A graded reader (#231) lists the words above its level at the top of each chapter: the chapter's own, from the
	// catalogue's glosses of the text. Quiet on any failure: the text reads the same without it.
	let graded = $state.raw<GradedText | null>(null);
	$effect(() => {
		const book = reader.book;
		graded = null;
		if (book?.source !== 'graded' || !book.language) return;
		let stale = false;
		gradedCatalogue(book.language).then(
			(texts) => {
				if (!stale) graded = texts.find((x) => x.id === book.sourceId) ?? null;
			},
			() => {}
		);
		return () => {
			stale = true;
		};
	});
	const questions = $derived(graded?.questions?.[content.n] ?? []);
	const questionsLang = $derived(studyLang(graded?.language) ?? '');
	let questionsHeading = $state<HTMLElement>();
	let showTextButton = $state<HTMLElement>();
	// A listen-first reading reached the chapter's end: on to the questions (or to Show the text without any).
	let seenListened = untrack(() => reader.aloud.listened);
	$effect(() => {
		const n = reader.aloud.listened;
		if (n === seenListened) return;
		seenListened = n;
		void tick().then(() => {
			// Only when focus is lost (the bar went away with it): never out from under the rail or a panel.
			const active = document.activeElement;
			if (active !== null && active !== document.body && active.isConnected) return;
			const target = [questionsHeading, showTextButton, reader.aloud.button].find((el) => el?.isConnected);
			if (target !== reader.aloud.button && typeof target?.scrollIntoView === 'function')
				target.scrollIntoView({ block: 'center', behavior: reducedMotion() ? 'auto' : 'smooth' });
			target?.focus({ preventScroll: true });
		});
	});
	// Show the text: the button goes away with the note, so focus moves to the chapter's heading above the text.
	let chapterHeading = $state<HTMLElement>();
	async function showText(): Promise<void> {
		reader.aloud.setHideText(false);
		await tick();
		chapterHeading?.focus();
	}
	const glosses = $derived(
		graded === null
			? []
			: chapterGlosses(
					graded.glosses,
					content.data.paragraphs.map((p) => p.map((run) => run.text).join(''))
				)
	);
</script>

{#snippet chapterNav()}
	{#if reader.chapterCount > 1}
		<nav class="chapters" aria-label={t('reader.book.chaptersEnd')}>
			{#if chapter > 0}
				<IconButton
					href={bookHref(id, chapter - 1)}
					label={t('reader.book.previousChapter')}
					icon="back"
					placement="above"
				/>
			{/if}
			{#if chapter < reader.chapterCount - 1}
				<span class="next">
					<Button href={bookHref(id, chapter + 1)}>
						{t('reader.book.nextChapterOf', { n: chapter + 2, count: reader.chapterCount })}
					</Button>
				</span>
			{/if}
		</nav>
	{/if}
	{#if chapter === reader.chapterCount - 1 && wordCountsSupported(reader.book?.language ?? '')}
		<!-- The end of the book (#183): what to read next, on the library page. -->
		<p class="read-next-link"><a href={`${LIBRARY_HREF}#read-next`}>{t('reader.readNext.endLink')}</a></p>
	{/if}
{/snippet}

<!-- A PDF's page (#469), above the article so it shows beside horizontal and vertical text alike. -->
{#if reader.book?.source === 'pdf' && content.data.page}
	{#await import('./pdf/PdfPage.svelte') then { default: PdfPage }}
		<PdfPage bookId={id} page={content.data.page} />
	{/await}
{/if}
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
	<h2
		id={chapterTitleId}
		class="chapter-title"
		tabindex="-1"
		bind:this={chapterHeading}
		lang={content.data.title.trim() ? reader.textLang : undefined}
	>
		{chapterTitle(content.data.title, content.n)}
	</h2>
	{#if content.n === 0 && !reader.display.vertical}<BookPhoto bookId={id} />{/if}
	{#if glosses.length > 0 && graded !== null}
		<details class="graded-words">
			<summary>{t('reader.graded.newWords', { count: glosses.length })}</summary>
			<GlossList {glosses} language={graded.language} />
		</details>
	{/if}
	{#if reader.aloud.hideText}
		<div class="listen-note">
			<p>{t('reader.listen.hidden')}</p>
			<Button bind:element={showTextButton} onclick={showText}>
				{t('reader.listen.showText')}
			</Button>
		</div>
	{/if}
	<div class="listen-cover" class:hidden-text={reader.aloud.hideText} inert={reader.aloud.hideText}>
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
	</div>
	<ReadingRuler
		column={reader.container}
		enabled={(reader.app.theme.preview ?? reader.app.theme.appearance).readingRuler}
	/>
</article>
{#if questions.length > 0}
	{#key `${reader.book?.id}:${content.n}`}
		<!-- The questions are written in the file's script (simplified Chinese), whatever script the chapter shows. -->
		<ChapterQuestions {questions} textLang={questionsLang} bind:heading={questionsHeading} />
	{/key}
{/if}
{#if reader.book?.language && !reader.display.vertical}
	<!-- #235: comprehension questions about this chapter, with the learner's own AI key. -->
	{#key content.n}
		<ComprehensionCheck
			language={reader.book.language}
			text={passageOf(content.data.paragraphs)}
			textLang={reader.textLang}
			workspaceId={reader.studyWorkspaceId}
		/>
	{/key}
{/if}
{@render chapterNav()}
{#if reader.display.vertical && reader.lookup.info !== null}
	<!-- Room under the column, so the phone sheet can lift a word at its foot (keepWordAbove). -->
	<div class="sheet-room" aria-hidden="true"></div>
{/if}

<style>
	/* The reading ruler (#234) is drawn behind the text: the article is its positioned, isolated host. */
	article {
		position: relative;
		isolation: isolate;
	}

	/* Listen first: the text stays in place (the sentence being read still shows where it is) but cannot be read;
	   the blur grows with the reading text size (ChapterText's font size). */
	.hidden-text :global(.chapter-text) {
		filter: blur(0.45em);
		user-select: none;
	}

	.listen-note {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2) var(--space-3);
		margin-block: var(--space-3);
	}

	.listen-note p {
		margin: 0;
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

	.graded-words {
		margin: 0 0 var(--space-4);
		color: var(--readable-muted);
	}

	.read-next-link {
		margin: var(--space-2) 0 var(--space-4);
		text-align: end;
	}

	.chapters .next {
		margin-inline-start: auto;
	}
</style>
