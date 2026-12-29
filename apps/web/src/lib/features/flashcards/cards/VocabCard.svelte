<script lang="ts">
	import StressedText from '#lib/components/StressedText.svelte';
	import { useSentenceStress } from '#lib/languages/useSentenceStress.svelte.ts';
	import GenderWord from '#lib/aids/GenderWord.svelte';
	import { genderOf } from '#lib/aids/genders.ts';
	import ReadingTable from '#lib/features/flashcards/cards/ReadingTable.svelte';
	import SentenceSource from '#lib/entry/SentenceSource.svelte';
	import AiTag from '#lib/components/AiTag.svelte';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { useIpaCards } from '#lib/languages/useIpaCards.ts';
	import type { Entry } from '#lib/api/types.ts';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import SayIt from '#lib/speaking/SayIt.svelte';
	import { creditLine } from '#lib/audio/button.ts';
	import type { CardAudio } from '#lib/audio/cue.ts';
	import type { CardResult, FlowItem } from '../session/cardFlow';
	import type { StarterFront } from '#lib/starter/starter.ts';
	import { buildVocabFaces, cardDictionaries } from './cardView';
	import { existingApp } from '#lib/context/context.ts';
	import CardGlosses from './CardGlosses.svelte';
	import CardGrammar from './CardGrammar.svelte';
	import AnswerAids from '../face/AnswerAids.svelte';
	import FaceAnswer from '../face/FaceAnswer.svelte';
	import FacePrompt from '../face/FacePrompt.svelte';
	import FaceWork from '../face/FaceWork.svelte';
	import HintControl from '../face/HintControl.svelte';
	import HintShown from '../face/HintShown.svelte';
	import { usePrimary } from '../face/cardFace.svelte';

	interface Props {
		item: FlowItem;
		entry: Entry;
		/** The runner owns the reveal so Space/Enter can trigger it too. */
		revealed: boolean;
		onDone: (result: CardResult) => void;
		/** Pronunciation; its button shows only after the reveal. */
		audio?: CardAudio;
		/**
		 * Starter mode (#214): what the front shows at this word's stage, and the "New" note for the
		 * first time at a stage. Without it (or with a null front) the card is the normal card.
		 */
		starter?: { front: StarterFront | null; note: string | null } | null;
		/** The card's own workspace (the session's, #503): its dictionary order and hidden dictionaries; absent: the current one. */
		workspaceId?: number | null;
	}

	let { item, entry, revealed, onDone, audio, starter = null, workspaceId = null }: Props = $props();
	const front = $derived(starter?.front ?? null);
	// Hidden romanisation (#284): the answer's reading table drops a hidden type (ReadingTable).
	const roman = useRomanisation();

	// A sentence id that no longer resolves is passed as null so the card
	// simply has no sentence block. A virtual level card previews the
	// sentence it will be created with.
	const shownSentence = $derived(
		item.virtual
			? (entry.sentences[0] ?? null)
			: item.card?.sentenceId === undefined
				? null
				: (entry.sentences.find((candidate) => candidate.id === item.card?.sentenceId) ?? null)
	);
	// A card pinned to a reading (#346, a Starter word's) shows only that reading's meanings.
	// The person's own dictionary names and order on the source line (#397), and the dictionaries the card's own
	// workspace hides or keeps out of lookups left out (#503).
	const cardSession = existingApp()?.session;
	const prefs = $derived(
		cardDictionaries(
			cardSession?.workspaces.list ?? [],
			workspaceId,
			cardSession?.workspaces.current ?? null,
			cardSession?.dictionaries.view
		)
	);
	// A Russian example's stress (#719), from the server's segmentation once it answers.
	const sentenceStress = useSentenceStress();
	const faces = $derived(buildVocabFaces(entry, shownSentence, entry.language, item.card?.reading, prefs));

	// The prompt is the word alone; its readings and example sentence belong
	// to the answer, below the hairline (design §9, #101).
	// Show IPA on cards (#745): a Portuguese word's IPA shows with the answer unless the workspace says never.
	const ipa = useIpaCards();
	const answerReadings = $derived(ipa.on(faces.back.readings, entry.language, 'back'));
	const hasReadings = $derived(roman.shown(answerReadings).length > 0);

	const credit = $derived(audio ? creditLine(audio.clips) : '');

	function reveal(): void {
		onDone({ suggested: null, meta: {} });
	}

	// The docked primary (#101): Show answer until the reveal.
	usePrimary(() => (revealed ? null : { label: t('flashcards.card.showAnswer'), run: reveal }));
	// The pitch-accent lines of the answer (#281): the word's, or only the reading the card is pinned to (#346).
	const pitchOf = $derived({ entryId: entry.id, language: entry.language, reading: item.card?.reading ?? null });
</script>

<FacePrompt>
	{#if starter?.note}
		<p class="starter-note" role="status" data-testid="starter-note">{starter.note}</p>
	{/if}
	<HintShown {entry} />
	{#if front !== null}
		<!-- Starter mode: the word as far as the learner has come (#214). The annotation is ruby when it sits above the
		word (furigana, pinyin), so a screen reader and a browser without ruby both get it. -->
		<p class="fp-word starter-front" data-testid="starter-front" data-placement={front.placement ?? 'none'}>
			{#if front.annotation !== null && front.placement === 'above'}
				<ruby>
					<span lang={front.mainLang}>{front.main}</span><rp>(</rp><rt
						lang={front.annotationLang ?? undefined}
					>
						{front.annotation}
					</rt><rp>)</rp>
				</ruby>
			{:else}
				<span lang={front.mainLang}>{front.main}</span>
			{/if}<CardGrammar language={entry.language} attrs={entry.attrs} />
		</p>
		{#if front.annotation !== null && front.placement === 'below'}
			<p class="starter-below" lang={front.annotationLang ?? undefined}>{front.annotation}</p>
		{/if}
		{#if audio && !revealed}
			<span class="fa-play" data-testid="starter-play">
				<PlayButton
					clips={audio.clips}
					speakText={audio.speakText}
					lang={audio.lang}
					deviceVoice={audio.deviceVoice}
					label={entry.written}
				/>
			</span>
		{/if}
	{:else}
		<p class="fp-word" lang={studyLang(entry.language)}>
			<GenderWord
				text={faces.front.written}
				stressed={faces.front.stressed}
				gender={genderOf(entry.language, entry.readings, entry.attrs, item.card?.reading)}
				language={entry.language}
			/><CardGrammar language={entry.language} attrs={entry.attrs} />
		</p>
	{/if}
</FacePrompt>

<FaceWork>
	<HintControl />
</FaceWork>

{#if revealed}
	<FaceAnswer pitch={pitchOf}>
		{#snippet extras()}
			<!-- Say it (#136, the FaceAnswer extras of #359): shadow the word; no grade changes, nothing kept. -->
			<SayIt
				text={entry.written}
				language={entry.language}
				readings={entry.readings}
				entryId={entry.id}
				align="center"
			/>
		{/snippet}
		{#if front?.writtenOnAnswer}
			<!-- Starter Chinese before its character stage: the characters with the answer, seen before they are asked. -->
			<p class="starter-written" lang={studyLang(entry.language)} data-testid="starter-written">
				{faces.back.written}
			</p>
		{/if}
		<AnswerAids {entry} />
		{#if hasReadings || audio}
			<div class="fa-readings">
				{#if hasReadings}
					<ReadingTable
						readings={answerReadings}
						language={entry.language}
						label={t('flashcards.card.readings')}
					/>
				{/if}
				{#if audio}
					<span class="fa-play">
						<PlayButton
							clips={audio.clips}
							speakText={audio.speakText}
							lang={audio.lang}
							deviceVoice={audio.deviceVoice}
							label={entry.written}
						/>
					</span>
				{/if}
			</div>
		{/if}
		{#each faces.back.sentenceLines as line, lineIndex (lineIndex)}
			<p class="sentence">
				<StressedText text={line} marks={sentenceStress.marks(entry.language, line)} />
			</p>
		{/each}
		{#if faces.back.sentenceLines.length > 0}<AiTag ai={shownSentence?.ai} />{/if}
		{#if faces.back.sentenceLines.length > 0 && shownSentence?.source}<SentenceSource
				source={shownSentence.source}
				linked={false}
			/>{/if}
		{#if faces.back.glosses.length > 0}
			{#key entry.id}<CardGlosses glosses={faces.back.glosses} folded={faces.back.folded} />{/key}
		{:else if entry.kind !== 'character'}
			<p class="hint">{t('flashcards.card.noGlosses')}</p>
		{/if}
		{#if credit}
			<p class="credit fa-source">{credit}</p>
		{/if}
	</FaceAnswer>
{/if}

<style>
	.starter-note {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		text-align: center;
	}
	.starter-front ruby {
		ruby-position: over;
	}
	.starter-front rt {
		color: var(--reading-accent);
		font-size: 45%;
	}
	.starter-written {
		margin: 0;
		font-size: var(--font-size-xl);
		text-align: center;
	}

	.starter-below {
		margin: 0;
		color: var(--reading-accent);
		font-size: var(--font-size-l);
	}
	.sentence {
		font-family: var(--font-hanzi);
		font-size: calc(var(--font-size-l) * var(--study-scale, 1));
	}
	.hint {
		color: var(--readable-muted);
	}
</style>
