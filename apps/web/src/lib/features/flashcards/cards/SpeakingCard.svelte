<script lang="ts">
	// The speaking card (#136, CardSpeaking board): the word and its reading; the learner plays the model, says the
	// word, records it on the device and compares (SpeakPanel). The card is done when a take ends, or with "Grade
	// without recording" (no microphone never blocks it); then the grade row shows and the meaning sits below the
	// panel. Self-graded: the advice is never a grade. Recordings stay on the device (cards/README.md "Speaking").
	import StressedText from '#lib/components/StressedText.svelte';
	import CardGrammar from './CardGrammar.svelte';
	import SpeakPanel from '#lib/speaking/SpeakPanel.svelte';
	import type { PitchAccentPattern } from '#lib/speaking/japanese.ts';
	import type { Microphone, MicrophoneState } from '#lib/speaking/microphone.ts';
	import type { KeptTake } from '#lib/speaking/recordings.ts';
	import type { PitchAnalyser } from '#lib/speaking/worker.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { t } from '#lib/i18n/index.ts';
	import type { Entry } from '#lib/api/types.ts';
	import type { CardResult, FlowItem } from '../session/cardFlow';
	import { buildVocabFaces, cardDictionaries } from './cardView';
	import { existingApp } from '#lib/context/context.ts';
	import CardGlosses from './CardGlosses.svelte';
	import type { ListeningSound } from './listening';
	import type { ModelAudio } from '#lib/speaking/modelSource.ts';
	import FaceAnswer from '../face/FaceAnswer.svelte';
	import FacePrompt from '../face/FacePrompt.svelte';
	import FaceWork from '../face/FaceWork.svelte';
	import HintControl from '../face/HintControl.svelte';
	import HintShown from '../face/HintShown.svelte';
	import { usePrimary } from '../face/cardFace.svelte';

	interface Props {
		item: FlowItem;
		entry: Entry;
		/** Done: the grade row shows. */
		revealed: boolean;
		onDone: (result: CardResult) => void;
		/** What the model is (the listening card's sources). */
		sound: ListeningSound;
		/** Plays the model through the session's player. */
		onPlay: () => void;
		/** The model clip, to compare the take with. */
		loadModel?: () => Promise<ModelAudio | null>;
		accents?: readonly PitchAccentPattern[];
		/** Keep my recordings is on for this person on this device. */
		kept?: boolean;
		earlier?: KeptTake | null;
		/** The latest take of this showing (the session keeps it when the card is graded, if Keep is on). */
		onTake?: (blob: Blob) => void;
		microphone?: (onState: (s: MicrophoneState) => void) => Microphone;
		analyser?: PitchAnalyser;
		decode?: (blob: Blob) => Promise<{ samples: Float32Array; sampleRate: number }>;
		playTake?: (url: string) => void;
		/** The card's own workspace (the session's, #503): its dictionary order and hidden dictionaries; absent: the current one. */
		workspaceId?: number | null;
	}

	let {
		item,
		entry,
		revealed,
		onDone,
		sound,
		onPlay,
		loadModel,
		accents = [],
		kept = false,
		earlier = null,
		onTake,
		microphone,
		analyser,
		decode,
		playTake,
		workspaceId = null
	}: Props = $props();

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
	const faces = $derived(buildVocabFaces(entry, null, entry.language, item.card?.reading, prefs).back);

	function finish(): void {
		if (!revealed) onDone({ suggested: null, meta: {} });
	}

	function took(blob: Blob): void {
		onTake?.(blob);
		finish();
	}

	usePrimary(() => (revealed ? null : { label: t('flashcards.speaking.gradeWithout'), run: finish }));
</script>

<FacePrompt>
	<section class="front" aria-label={t('flashcards.speaking.front')} data-testid="speaking-front">
		<p class="fp-word" lang={studyLang(entry.language)}>
			<StressedText text={faces.written} stressed={faces.stressed} /><CardGrammar
				language={entry.language}
				attrs={entry.attrs}
			/>
		</p>
		<HintShown {entry} />
		<SpeakPanel
			written={entry.written}
			language={entry.language}
			readings={entry.readings}
			model={sound}
			onPlayModel={onPlay}
			{loadModel}
			{accents}
			{kept}
			{earlier}
			onTake={took}
			{microphone}
			{analyser}
			{decode}
			{playTake}
		/>
	</section>
</FacePrompt>

<FaceWork>
	{#if !revealed}
		<HintControl />
	{/if}
</FaceWork>

{#if revealed}
	<FaceAnswer>
		{#if faces.glosses.length > 0}
			{#key entry.id}<CardGlosses glosses={faces.glosses} folded={faces.folded} />{/key}
		{:else}
			<p class="fa-source">{t('flashcards.card.noGlosses')}</p>
		{/if}
	</FaceAnswer>
{/if}

<style>
	.front {
		display: grid;
		gap: var(--space-3);
		justify-items: center;
		width: 100%;
	}
	.front :global(.hint-readings) {
		color: var(--reading-accent);
		font-size: var(--font-size-l);
		font-weight: var(--weight-strong);
	}
</style>
