<script lang="ts">
	// The read text as tappable words (#467): one paragraph per line of the photo, cut into words by the server's
	// segmenter (POST /api/segment; lib/recognize/wordLines). A word is a button that opens the Reader's lookup
	// (LookupController.openAt): the popup on a desktop, the bottom sheet on a phone, with Add to deck and the lookup
	// history (a look-up from Search). A mouse also gets the Reader's hover lookup. Until the words are found, and
	// when finding them fails, the lines are plain text.
	import { segmentBatch } from '#lib/api/segment.ts';
	import { useSession } from '#lib/context/context.ts';
	import PopupStackView from '#lib/features/reader/PopupStackView.svelte';
	import { LookupController } from '#lib/features/reader/useLookup.svelte.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { recordLookup } from '#lib/lookups/sink.ts';
	import { wordLines, type LinePiece } from '#lib/recognize/wordLines.ts';
	import type { SegmentMatch } from '#lib/api/types.ts';

	let { text, language, workspaceId }: { text: string; language: string; workspaceId: number | null } = $props();

	const session = useSession();

	let matches = $state.raw<SegmentMatch[] | null>(null);
	let failed = $state(false);
	$effect(() => {
		const read = text;
		const lang = language;
		const abort = new AbortController();
		matches = null;
		failed = false;
		segmentBatch(lang, read, abort.signal).then(
			(found) => {
				if (!abort.signal.aborted) matches = found;
			},
			() => {
				if (abort.signal.aborted) return;
				matches = [];
				failed = true;
			}
		);
		return () => abort.abort();
	});

	const lines = $derived<LinePiece[][]>(wordLines(text, matches ?? []));

	let container = $state<HTMLElement | null>(null);
	const lookup = new LookupController({
		container: () => container,
		lang: () => language,
		textLang: () => studyLang(language) ?? '',
		runsOf: (p) => lines[p]?.map((piece) => ({ text: piece.text })),
		onLookup: (entryId) => recordLookup(session.lookups.recorder, workspaceId, { entryId, source: 'search' }),
		// The kept dictionaries answer when the server cannot be reached (#455).
		offline: session.offlineDictionaries.lookupFor(() => session.user)
	});
	$effect(() => lookup.attach());
	$effect(() => {
		const el = container;
		if (!el) return;
		return lookup.listen(el);
	});
	$effect(() => {
		void text;
		return () => lookup.close();
	});
</script>

{#if matches === null}
	<p class="hint" role="status">{t('search.photo.findingWords')}</p>
{:else if failed}
	<p class="hint" role="status">{t('search.photo.wordsFailed')}</p>
{:else}
	<p class="hint">{t('search.photo.tapWord')}</p>
{/if}
<div
	class="lines"
	bind:this={container}
	lang={studyLang(language)}
	aria-label={t('search.photo.wordsLabel')}
	role="group"
>
	{#each lines as line, p (p)}
		<p class="line" data-p={p}>
			{#each line as piece, r (piece.start)}
				{#if piece.word}<button type="button" class="word" onclick={() => void lookup.openAt(p, piece.start)}>
						<span data-r={r}>{piece.text}</span>
					</button>{:else}<span data-r={r}>{piece.text}</span>{/if}
			{/each}
		</p>
	{/each}
</div>
<PopupStackView {lookup} studyWorkspaceId={workspaceId} />

<style>
	.hint {
		margin: 0;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.lines {
		display: grid;
		gap: var(--space-2);
		font-family: var(--font-hanzi);
		font-size: var(--font-size-xl);
		line-height: 1.6;
	}

	.line {
		margin: 0;
		overflow-wrap: anywhere;
	}

	/* A word is plain text with a quiet underline, so the line still reads as the sign does; a tap opens it. */
	.word {
		display: inline;
		margin: 0;
		padding: 0;
		border: 0;
		border-bottom: 1px solid var(--line);
		background: none;
		color: inherit;
		font: inherit;
		cursor: pointer;
	}

	.word:hover {
		border-bottom-color: var(--accent);
	}

	.word:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
</style>
