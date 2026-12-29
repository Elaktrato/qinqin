<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { glossLang, readingLang, studyLang } from '#lib/i18n/lang.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import type { Snippet } from 'svelte';
	import type { Sentence, SentenceAi } from '#lib/api/types.ts';
	import { aiMark } from '#lib/api/examples.ts';
	import { markTerm } from '#lib/entry/markTerm.ts';
	import AiTag from '#lib/components/AiTag.svelte';
	import SentenceCredit from '#lib/entry/SentenceCredit.svelte';
	import SentenceSource from '#lib/entry/SentenceSource.svelte';
	import { sourceText } from '#lib/entry/sentenceSource.ts';
	import ShareButton from '#lib/entry/ShareButton.svelte';
	import { creditText, sentenceShareText } from '#lib/entry/shareText.ts';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import Button from '#lib/ui/Button.svelte';
	import StressedText from '#lib/components/StressedText.svelte';
	import { hasInWordReadings } from '#lib/languages/profiles.ts';
	import { shiftMarks, stripReading, type MarkAt } from '#lib/languages/stress.ts';
	import { useSentenceStress } from '#lib/languages/useSentenceStress.svelte.ts';

	let {
		sentences,
		language = '',
		term = '',
		aiLabelOf,
		actions,
		ownActions,
		ownTranslation
	}: {
		sentences: Sentence[];
		/** The entry's language. */
		language?: string;
		/** The entry's word, set in the reading accent inside each example. */
		term?: string;
		/** The label of an AI-written sentence (#186: model and provider); "AI-written" without it. */
		aiLabelOf?: (mark: SentenceAi) => string;
		/** Controls after an AI-written sentence (delete, report); `id` is its text's element id. */
		actions?: Snippet<[Sentence, string]>;
		/** Controls after the learner's own other sentences (remove, #279); `id` is its text's element id. */
		ownActions?: Snippet<[Sentence, string]>;
		/** The translation of the learner's own other sentences, editable (#184); the plain line without it. */
		ownTranslation?: Snippet<[Sentence]>;
	} = $props();

	// Each part with its code-point start, so a Russian sentence's stress marks (#719) land in the right part.
	const parts = (hanzi: string) => {
		let at = 0;
		return markTerm(hanzi, term).map((part) => {
			const start = at;
			at += [...part.text].length;
			return { ...part, start };
		});
	};
	const stress = useSentenceStress();
	const shift = (marks: readonly MarkAt[], start: number) => shiftMarks(marks, -start);
	// A Russian (or Lithuanian) sentence's reading is its stressed spelling (drawn in the text), never a line of its own.
	const ownReading = (sentence: Sentence) =>
		hasInWordReadings(language) && stripReading(language, sentence.pinyin ?? '') === sentence.hanzi;

	// Pack sentences carry their source pack; user sentences have no
	// pack, so they are labelled with the user that wrote them, or with the
	// book the reader saved them from (#280).
	function origin(sentence: Sentence): string {
		if (sentence.source) return sourceText(sentence.source);
		if (sentence.userId !== null) {
			return sentence.sourcePack
				? t('entry.sentences.packUser', { pack: sentence.sourcePack, id: `#${sentence.userId}` })
				: t('entry.sentences.user', { id: `#${sentence.userId}` });
		}
		return sentence.sourcePack || t('entry.sentences.shared');
	}
	const roman = useRomanisation();

	// Three examples first (design review 2026-12-29): the page reads in learning order, the rest is one tap away.
	const SHOWN = 3;
	// The word whose examples are all open: another entry starts with three again.
	let openFor = $state<string | null>(null);
	const all = $derived(openFor === term);
	const shown = $derived(all ? sentences : sentences.slice(0, SHOWN));
	const hidden = $derived(sentences.length - shown.length);
</script>

{#if sentences.length > 0}
	<section class="sentences" aria-labelledby="sentences-heading">
		<SectionHeading id="sentences-heading" focusable text={t('entry.page.examples')} />
		<ul>
			{#each shown as sentence (sentence.id)}
				{@const mark = aiMark(sentence.ai)}
				{@const marks = stress.marks(language, sentence.hanzi, sentence.pinyin)}
				<li class="sentence">
					<p class="hanzi" id={`sentence-${sentence.id}`} lang={studyLang(language)}>
						{#each parts(sentence.hanzi) as part, index (index)}{#if part.match}<b class="term">
									<StressedText text={part.text} marks={shift(marks, part.start)} />
								</b>{:else}<StressedText
									text={part.text}
									marks={shift(marks, part.start)}
								/>{/if}{/each}
					</p>
					{#if sentence.pinyin && !ownReading(sentence) && roman.showsText(sentence.pinyin, language)}<p
							class="pinyin"
							lang={readingLang('pinyin', language)}
						>
							{sentence.pinyin}
						</p>{/if}
					{#if ownTranslation && sentence.userId !== null && mark === null && !sentence.credit}
						<div class="translation">{@render ownTranslation(sentence)}</div>
					{:else if sentence.translation}
						<p class="translation" lang={glossLang(undefined)}>{sentence.translation}</p>
						{#if aiMark(sentence.translationAi) !== null}<span class="tr-ai">
								{t('entry.translation.byAi')}
							</span>{/if}
					{/if}
					<div class="foot">
						{#if mark !== null}
							<AiTag ai={sentence.ai} label={aiLabelOf?.(mark)} />
							{@render actions?.(sentence, `sentence-${sentence.id}`)}
						{:else if sentence.credit}
							<SentenceCredit credit={sentence.credit} />
						{:else}
							{#if sentence.source}<SentenceSource source={sentence.source} />{:else}<span class="origin">
									{origin(sentence)}
								</span>{/if}
							{#if sentence.userId !== null}{@render ownActions?.(
									sentence,
									`sentence-${sentence.id}`
								)}{/if}
						{/if}
						<!-- An icon at the end of the source line, not a "Share" row under every sentence. -->
						<span class="share">
							<ShareButton
								icon
								text={sentenceShareText(
									sentence,
									mark === null
										? sentence.credit
											? creditText(sentence.credit)
											: origin(sentence)
										: ''
								)}
								label={t('entry.sentences.shareLabel')}
							/>
						</span>
					</div>
				</li>
			{/each}
		</ul>
		{#if hidden > 0}
			<div class="more">
				<Button variant="plain" onclick={() => (openFor = term)}>
					{t('entry.sentences.showMore', { count: hidden })}
				</Button>
			</div>
		{/if}
	</section>
{/if}

<style>
	.sentences {
		display: grid;
		gap: var(--space-2);
	}
	/* The gap and the heading's margin make its 1rem step to the list. */
	.sentences > :global(.section-heading) {
		margin-bottom: var(--space-2);
	}

	.sentences ul {
		margin: 0;
	}

	.sentences ul {
		list-style: none;
		padding: 0;
		display: grid;
		gap: var(--space-3);
	}

	.sentence {
		display: grid;
		gap: var(--space-1);
	}

	.sentence p {
		margin: 0;
	}

	.hanzi {
		font-size: 1.125rem;
	}

	.term {
		font-weight: var(--weight-strong);
		color: var(--reading-accent);
	}

	.pinyin {
		font-size: 0.9rem;
		color: var(--readable-muted);
	}

	.translation {
		font-size: 0.95rem;
		color: var(--readable-muted);
	}

	.tr-ai {
		justify-self: start;
		font-size: 0.7rem;
		color: var(--readable-muted);
	}

	.foot {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1) var(--space-2);
	}
	.share {
		margin-inline-start: auto;
	}
	.more {
		justify-self: start;
	}

	.origin {
		display: inline-block;
		font-size: 0.7rem;
		color: var(--readable-muted);
	}
</style>
