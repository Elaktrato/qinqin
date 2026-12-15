<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { readingLang, studyLang } from '#lib/i18n/lang.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { segmentWithReadings } from '#lib/api/segment.ts';
	import type { Entry, Sentence } from '#lib/api/types.ts';
	import type { KnownIndex } from '#lib/studycore/known.ts';
	import AiTag from '#lib/components/AiTag.svelte';
	import SentenceSource from '#lib/entry/SentenceSource.svelte';
	import TranslationEditor from '#lib/entry/TranslationEditor.svelte';
	import PopupStackView from '#lib/features/reader/PopupStackView.svelte';
	import { LookupController } from '#lib/features/reader/useLookup.svelte.ts';
	import { existingApp } from '#lib/context/context.ts';
	import type { CardResult, FlowItem } from '../session/cardFlow';
	import FaceAnswer from '../face/FaceAnswer.svelte';
	import FacePrompt from '../face/FacePrompt.svelte';
	import { usePrimary } from '../face/cardFace.svelte';
	import { unknownWords, type ReadWord } from './readSentence';

	// Read the sentence (#184, docs/contracts/cards/read-sentence.json): the
	// learner's own sentence on the front; after Show meaning its translation
	// (typed or by AI, editable here), the readings of the words not known yet
	// and where it was read. Self-graded like a vocab card. Once the meaning is
	// shown a word of the sentence opens the normal look-up popup.
	interface Props {
		item: FlowItem;
		entry: Entry;
		sentence: Sentence;
		/** The runner owns the reveal so Space/Enter can trigger it too. */
		revealed: boolean;
		language: string;
		/** The known words at the session's start (word states, threshold 80). */
		known: KnownIndex;
		/** The workspace the popup adds words to; null: the popup offers no study actions. */
		studyWorkspaceId?: number | null;
		onDone: (result: CardResult) => void;
		/** The sentence after its translation changed here. */
		onTranslated?: (sentence: Sentence) => void;
	}

	let { entry, sentence, revealed, language, known, studyWorkspaceId = null, onDone, onTranslated }: Props = $props();
	const roman = useRomanisation();

	// The translation as edited on this card (the session's entry copy is not refetched).
	let shown = $state<Sentence | null>(null);
	const current = $derived(shown !== null && shown.id === sentence.id ? shown : sentence);

	// The words: segmented with readings once per card; a failure (offline) shows none.
	let words = $state<ReadWord[] | null>(null);
	$effect(() => {
		const text = sentence.hanzi;
		const lang = language;
		const index = known;
		const abort = new AbortController();
		words = null;
		segmentWithReadings(lang, text, abort.signal).then(
			(matches) => {
				if (!abort.signal.aborted) words = unknownWords(matches, index);
			},
			() => {
				if (!abort.signal.aborted) words = [];
			}
		);
		return () => abort.abort();
	});

	let container = $state<HTMLElement | null>(null);
	// The session when the card runs in the app (a component test renders it without one).
	const session = existingApp()?.session ?? null;
	const lookup = new LookupController({
		container: () => container,
		lang: () => language,
		textLang: () => studyLang(language) ?? '',
		runsOf: () => [{ text: current.hanzi }],
		// The kept dictionaries answer when the server cannot be reached (#455).
		offline: session?.offlineDictionaries.lookupFor(() => session.user)
	});
	$effect(() => lookup.attach());
	$effect(() => {
		const el = container;
		if (!el || !revealed) return;
		return lookup.listen(el);
	});
	$effect(() => {
		if (!revealed) lookup.close();
	});

	function reveal(): void {
		onDone({ suggested: null, meta: {} });
	}

	usePrimary(() => (revealed ? null : { label: t('flashcards.read.showMeaning'), run: reveal }));

	function translated(next: Sentence): void {
		shown = next;
		onTranslated?.(next);
	}

	const sentenceReading = $derived(roman.text(current.pinyin, language));
</script>

<FacePrompt>
	<div class="sentence-box" bind:this={container}>
		<p class="fp-sentence" data-p="0" lang={studyLang(language)}><span data-r="0">{current.hanzi}</span></p>
	</div>
	<AiTag ai={current.ai} />
</FacePrompt>

{#if revealed}
	<FaceAnswer>
		{#if sentenceReading}<p class="reading" lang={readingLang('pinyin', language)}>{sentenceReading}</p>{/if}
		<section class="meaning" aria-label={t('flashcards.read.meaning')}>
			<TranslationEditor entryId={entry.id} sentence={current} onsaved={translated} />
		</section>
		{#if words === null}
			<p class="muted" role="status">{t('flashcards.read.wordsLoading')}</p>
		{:else if words.length > 0}
			<section class="words" aria-label={t('flashcards.read.newWords')}>
				<h2 class="words-title">{t('flashcards.read.newWords')}</h2>
				<ul>
					{#each words as word (word.entryId)}
						{@const reading = roman.shown([word.reading])[0]}
						<li>
							<span class="surface" lang={studyLang(language)}>{word.surface}</span>
							{#if reading}<span class="word-reading" lang={readingLang(reading.type, language)}>
									{reading.value}
								</span>{/if}
						</li>
					{/each}
				</ul>
			</section>
		{/if}
		<p class="muted tap">{t('flashcards.read.tapWord')}</p>
		{#if current.source}<SentenceSource source={current.source} />{/if}
	</FaceAnswer>
	<div data-card-input>
		<PopupStackView {lookup} {studyWorkspaceId} />
	</div>
{/if}

<style>
	.sentence-box {
		min-width: 0;
		max-width: 100%;
	}

	.fp-sentence {
		margin: 0;
		font-family: var(--font-hanzi);
		font-size: calc(1.5rem * var(--study-scale, 1));
		line-height: calc(1.6 * var(--line-scale, 1));
		text-align: center;
		overflow-wrap: anywhere;
	}

	.reading {
		margin: 0;
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}

	.meaning {
		min-width: 0;
	}

	.words {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
	}

	.words-title {
		margin: 0;
		font-size: var(--font-size-label);
		font-weight: var(--weight-medium);
		color: var(--readable-muted);
	}

	.words ul {
		margin: 0;
		padding: 0;
		list-style: none;
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-3);
	}

	.words li {
		display: inline-flex;
		gap: var(--space-1);
		align-items: baseline;
	}

	.surface {
		font-family: var(--font-hanzi);
	}

	.word-reading {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.muted {
		margin: 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
</style>
