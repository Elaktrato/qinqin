<script lang="ts">
	// The print view of a set of cards (Export → Print or save as PDF): a full-screen page with a toolbar (the sheet,
	// its options, Print or save as PDF, Close) over a preview of the sheet as it prints. PrintPortal mounts it as a
	// child of <body>, so on paper everything else of the page is display:none and the sheet flows over as many pages
	// as it needs. Print goes through lib/native's printPage: the browser's dialog, or Android's print service in the
	// app; both offer "Save as PDF". A modal page: the rest is inert, Escape and the Android back button close it.
	import { onMount, untrack } from 'svelte';
	import { useSession } from '#lib/context/context.ts';
	import { APP_NAME } from '#lib/frame/app.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { primaryLanguage } from '#lib/languages/primary.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { canPrint, printPage } from '#lib/native/print.ts';
	import { Button, Select, Tabs } from '#lib/ui/index.ts';
	import { registerDismissable } from '#lib/ui/dismissStack.ts';
	import { inertAround, wrapTab } from '#lib/ui/modal.ts';
	import type { BrowseRow } from '../browse/browseRows';
	import { api } from '#lib/api/client.ts';
	import { getStrokePacks } from '#lib/api/packages.ts';
	import type { Dictionary } from '#lib/api/types.ts';
	import { dictionaryCredits, strokeCredits, type Credits } from './sheetCredits';
	import { loadSheetStrokes } from './sheetStrokes';
	import type { CharStrokes } from '#lib/writing/strokes.ts';
	import {
		ROW_CHOICES,
		TRACE_CHOICES,
		wordLines,
		writingChars,
		writingSheetFits,
		type BoxGuide,
		type SheetKind,
		type WordBlank
	} from './printSheet';
	import WordListSheet from './WordListSheet.svelte';
	import WritingSheet from './WritingSheet.svelte';

	let { rows, language, onclose }: { rows: readonly BrowseRow[]; language: string; onclose: () => void } = $props();

	const session = useSession();
	const roman = useRomanisation();
	const uid = $props.id();

	let root = $state<HTMLElement>();
	let kind = $state<SheetKind>('words');
	let blank = $state<WordBlank>('none');
	let guide = $state<BoxGuide>('cross');
	let practiceRows = $state('1');
	let trace = $state('3');
	let problem = $state('');

	const writingFits = $derived(writingSheetFits(language));
	const words = $derived(wordLines(rows));
	const lines = $derived(words.lines);
	// Rows whose reading and meaning have not arrived yet (the caller loads them in the background).
	const unbased = $derived(rows.filter((r) => !r.based).length);
	const writing = $derived(writingFits ? writingChars(rows) : { chars: [], truncated: false });
	const lang = $derived(studyLang(language));

	let strokes = $state<ReadonlyMap<string, CharStrokes | null>>(new Map());
	// Loads in flight; the characters already asked for (rows that fill in later bring new ones).
	let inFlight = $state(0);
	const loading = $derived(inFlight > 0);
	const asked = new Set<string>();
	// The credits of the sheet's sources; null until known (or when the server could not say: a general line).
	let wordCredits = $state<Credits | null>(null);
	let writingCredits = $state<Credits | null>(null);
	const creditLine = $derived.by(() => {
		const c = kind === 'words' ? wordCredits : writingCredits;
		if (c !== null && c.sources.length === 0) return c.local ? t('flashcards.print.creditsLocal') : '';
		if (c === null) {
			const general =
				kind === 'words'
					? t('flashcards.print.creditsWordsGeneral')
					: t('flashcards.print.creditsWritingGeneral');
			return general;
		}
		const sources = c.sources.join(' · ');
		const line =
			kind === 'words'
				? t('flashcards.print.creditsWords', { sources })
				: t('flashcards.print.creditsWriting', { sources });
		return c.local ? `${line} ${t('flashcards.print.creditsLocal')}` : line;
	});
	// Set when the view goes: the stroke loader stops asking for the rest.
	let closed = false;
	// Only the writing sheet waits for the stroke data.
	const strokesBusy = $derived(loading && kind === 'writing');

	const kinds = $derived([
		{ id: 'words', label: t('flashcards.print.words') },
		...(writingFits ? [{ id: 'writing', label: t('flashcards.print.writing') }] : [])
	]);
	const count = $derived(kind === 'words' ? lines.length : writing.chars.length);
	const heading = $derived(
		kind === 'words'
			? t('flashcards.print.wordsHead', { count: lines.length })
			: t('flashcards.print.charsHead', { count: writing.chars.length })
	);
	const sheetName = $derived(kind === 'words' ? t('flashcards.print.words') : t('flashcards.print.writing'));

	$effect(() => {
		if (kind !== 'writing') return;
		const chars = writing.chars.map((c) => c.char).filter((ch) => !asked.has(ch));
		if (chars.length === 0) return;
		for (const ch of chars) asked.add(ch);
		untrack(() => inFlight++);
		void loadSheetStrokes(
			session.caches.strokes,
			chars,
			primaryLanguage(language),
			(map) => (strokes = new Map([...strokes, ...map])),
			() => closed
		).finally(() => inFlight--);
	});

	async function print(): Promise<void> {
		problem = '';
		if (!canPrint()) {
			problem = t('flashcards.print.noPrint');
			return;
		}
		if (!(await printPage(`${APP_NAME} – ${sheetName}`))) problem = t('flashcards.print.failed');
	}

	function onkeydown(event: KeyboardEvent): void {
		if (root !== undefined) wrapTab(event, root);
		if (event.key !== 'Escape' || event.defaultPrevented) return;
		event.preventDefault();
		onclose();
	}

	onMount(() => {
		void api<Dictionary[], 'GET /api/dictionaries'>('/api/dictionaries').then(
			(list) => {
				if (!closed) wordCredits = dictionaryCredits(list, language);
			},
			() => undefined
		);
		if (writingFits)
			void getStrokePacks().then(
				(list) => {
					if (!closed) writingCredits = strokeCredits(list, language);
				},
				() => undefined
			);
		if (root === undefined) return;
		const undoInert = inertAround(root);
		const unregister = registerDismissable(onclose);
		root.querySelector<HTMLElement>('button')?.focus();
		return () => {
			closed = true;
			unregister();
			undoInert();
		};
	});
</script>

<div
	bind:this={root}
	class="print-view"
	role="dialog"
	aria-modal="true"
	aria-labelledby="{uid}-title"
	tabindex="-1"
	{onkeydown}
>
	<div class="tools">
		<div class="top">
			<h1 id="{uid}-title">{t('flashcards.print.title')}</h1>
			<Button onclick={onclose}>{t('flashcards.print.close')}</Button>
		</div>
		{#if kinds.length > 1}
			<Tabs label={t('flashcards.print.kind')} tabs={kinds} bind:selected={kind} fill />
		{/if}
		<div class="options">
			{#if kind === 'words'}
				<Select
					label={t('flashcards.print.blank')}
					bind:value={blank}
					options={[
						{ value: 'none', label: t('flashcards.print.blankNone') },
						{ value: 'meaning', label: t('flashcards.print.blankMeaning') },
						{ value: 'word', label: t('flashcards.print.blankWord') }
					]}
				/>
			{:else}
				<Select
					label={t('flashcards.print.trace')}
					bind:value={trace}
					options={TRACE_CHOICES.map((n) => ({ value: String(n), label: String(n) }))}
				/>
				<Select
					label={t('flashcards.print.rows')}
					bind:value={practiceRows}
					options={ROW_CHOICES.map((n) => ({ value: String(n), label: String(n) }))}
				/>
				<Select
					label={t('flashcards.print.guide')}
					bind:value={guide}
					options={[
						{ value: 'cross', label: t('flashcards.print.guideCross') },
						{ value: 'star', label: t('flashcards.print.guideStar') },
						{ value: 'none', label: t('flashcards.print.guideNone') }
					]}
				/>
			{/if}
		</div>
		<div class="act">
			<Button
				variant="primary"
				icon="download"
				disabled={count === 0 || strokesBusy}
				onclick={() => void print()}
			>
				{t('flashcards.print.print')}
			</Button>
			<p class="hint">{t('flashcards.print.hint')}</p>
		</div>
		<p class="hint" role="status">
			{strokesBusy ? t('flashcards.print.loading', { done: strokes.size, total: writing.chars.length }) : ''}
		</p>
		{#if unbased > 0}
			<p class="hint">{t('flashcards.print.basesWaiting', { count: unbased })}</p>
		{/if}
		{#if kind === 'words' && words.truncated}
			<p class="hint">{t('flashcards.print.wordsTruncated', { count: lines.length })}</p>
		{/if}
		{#if kind === 'writing' && writing.truncated}
			<p class="hint">{t('flashcards.print.truncated', { count: writing.chars.length })}</p>
		{/if}
		{#if problem}<p class="problem" role="alert">{problem}</p>{/if}
	</div>

	<div class="sheet">
		<div class="head">
			<span class="brand">{APP_NAME}</span>
			<span class="what">{sheetName} · {heading}</span>
		</div>
		{#if count === 0}
			<p class="empty">{kind === 'words' ? t('flashcards.print.empty') : t('flashcards.print.noChars')}</p>
		{:else if kind === 'words'}
			<WordListSheet {lines} {blank} {language} {roman} />
		{:else}
			<WritingSheet
				chars={writing.chars}
				{strokes}
				{guide}
				rows={Number(practiceRows)}
				trace={Number(trace)}
				{lang}
			/>
		{/if}
		{#if count > 0 && creditLine !== ''}
			<p class="credits">
				{creditLine}
			</p>
		{/if}
	</div>
</div>

<style>
	.print-view {
		position: fixed;
		inset: 0;
		z-index: var(--layer-modal);
		overflow: auto;
		background: var(--panel);
		color: var(--text);
		overscroll-behavior: contain;
	}
	.print-view:focus {
		outline: none;
	}
	.tools {
		display: grid;
		gap: var(--space-3);
		max-width: 46rem;
		margin: 0 auto;
		padding: var(--space-4) var(--space-4) var(--space-3);
	}
	.top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
	}
	h1 {
		margin: 0;
		font-size: var(--font-size-l);
	}
	.options {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(12rem, 1fr));
		gap: var(--space-3);
	}
	.act {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2) var(--space-3);
	}
	.hint,
	.empty {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.problem {
		margin: 0;
		color: var(--readable-bad);
		font-weight: var(--weight-strong);
	}
	.sheet {
		box-sizing: border-box;
		width: min(210mm, calc(100% - 2rem));
		margin: 0 auto var(--space-6);
		padding: var(--space-5);
		background: var(--raised);
		border: 1px solid var(--hair);
		border-radius: var(--radius-large);
	}
	.head {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		flex-wrap: wrap;
		gap: var(--space-2);
		padding-bottom: var(--space-2);
		margin-bottom: var(--space-4);
		border-bottom: 1px solid var(--line);
	}
	.credits {
		margin: var(--space-4) 0 0;
		padding-top: var(--space-2);
		border-top: 1px solid var(--hair);
		color: var(--readable-muted);
		font-size: var(--font-size-xs);
	}
	.brand {
		font-weight: var(--weight-heavy);
		color: var(--accent);
	}
	.what {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	@media (max-width: 719.98px) {
		.sheet {
			width: calc(100% - 1rem);
			padding: var(--space-3);
		}
	}
	@media print {
		/* Only while the view is open (PrintPortal sets the class): the stylesheet stays loaded after it closes. */
		/* #qq-root by name too: its own display: contents (app.css) is an id rule, which would win. */
		:global(html.qq-print-sheet #qq-root),
		:global(html.qq-print-sheet body > :not(.print-root)) {
			display: none;
		}
		/* The theme sets color-scheme inline on <html>, which only !important outranks: Canvas must be the paper's. */
		:global(html.qq-print-sheet),
		:global(html.qq-print-sheet body) {
			background: Canvas;
			color-scheme: light !important;
		}
		.print-view {
			position: static;
			overflow: visible;
			background: Canvas;
			color: CanvasText;
			color-scheme: light;
		}
		.tools {
			display: none;
		}
		.sheet {
			width: auto;
			margin: 0;
			padding: 0;
			border: 0;
			background: transparent;
		}
		.brand,
		.what,
		.credits {
			color: inherit;
		}
		.head,
		.credits {
			border-color: GrayText;
		}
	}
</style>
