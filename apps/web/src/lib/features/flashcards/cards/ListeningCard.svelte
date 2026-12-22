<script lang="ts">
	// The listening card (#135): the front is the word's sound, the learner recalls its meaning and grades
	// themselves. The written form and the reading are hints (HintShown); the answer shows the written form, the
	// reading, the meaning and the words that sound the same. Without any sound the card says so and offers Skip.
	// The play controls sit in one row (`.listen-controls`, CardListening board): Slower before the answer (#134); after
	// it, Say it opens the recorder to shadow the word (#136: free practice, nothing kept, nothing counted).
	import StressedText from '#lib/components/StressedText.svelte';
	import CardGrammar from './CardGrammar.svelte';
	import ReadingTable from '#lib/features/flashcards/cards/ReadingTable.svelte';
	import ReadingText from '#lib/components/ReadingText.svelte';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { useIpaCards } from '#lib/languages/useIpaCards.ts';
	import type { Entry } from '#lib/api/types.ts';
	import type { Homophone } from '#lib/api/homophones.ts';
	import { creditLine } from '#lib/audio/button.ts';
	import { joinSentences } from '#lib/stats/forecast.ts';
	import type { CardAudio } from '#lib/audio/cue.ts';
	import type { CardResult, FlowItem } from '../session/cardFlow';
	import { buildVocabFaces, cardDictionaries } from './cardView';
	import { existingApp } from '#lib/context/context.ts';
	import CardGlosses from './CardGlosses.svelte';
	import type { ListeningSound, NoSound } from './listening';
	import type { ModelAudio } from '#lib/speaking/modelSource.ts';
	import AnswerAids from '../face/AnswerAids.svelte';
	import FaceAnswer from '../face/FaceAnswer.svelte';
	import FacePrompt from '../face/FacePrompt.svelte';
	import FaceWork from '../face/FaceWork.svelte';
	import HintControl from '../face/HintControl.svelte';
	import HintShown from '../face/HintShown.svelte';
	import { usePrimary } from '../face/cardFace.svelte';
	import { DICTATION_SLOW } from './dictation';
	import ShadowControl from '#lib/speaking/ShadowControl.svelte';

	interface Props {
		item: FlowItem;
		entry: Entry;
		/** The runner owns the reveal so Space/Enter can trigger it too. */
		revealed: boolean;
		onDone: (result: CardResult) => void;
		/** The card's sound (listeningAudio); absent while it is being resolved. */
		audio?: CardAudio;
		/** What the front can play. */
		sound: ListeningSound;
		/** Why there is no sound (with `sound: 'none'`). */
		noSound?: NoSound | null;
		/** Plays the word (the session's player, so a newer sound stops it); `rate` 0.75 is Slower. */
		onPlay: (rate?: number) => void;
		/** The word's audio pack clip, to compare a shadowing take with (Say it, #136). */
		loadModel?: () => Promise<ModelAudio | null>;
		/** Skip for now: the card leaves this session, nothing is recorded, it stays due. */
		onSkip?: () => void;
		/** The words that sound the same (GET /api/entries/{id}/homophones); null while unknown or unavailable. */
		homophones?: Homophone[] | null;
		/** The card's own workspace (the session's, #503): its dictionary order and hidden dictionaries; absent: the current one. */
		workspaceId?: number | null;
	}

	let {
		item,
		entry,
		revealed,
		onDone,
		audio,
		sound,
		noSound = null,
		onPlay,
		loadModel,
		onSkip,
		homophones = null,
		workspaceId = null
	}: Props = $props();
	// Hidden romanisation (#284): the answer's readings and the homophones' readings drop a hidden type.
	const roman = useRomanisation();

	// A card pinned to a reading (#346) shows only that reading's meanings.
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
	// Show IPA on cards (#745): a Portuguese word's IPA shows with the answer unless the workspace says never.
	const ipa = useIpaCards();
	const answerReadings = $derived(ipa.on(faces.readings, entry.language, 'back'));
	const hasReadings = $derived(roman.shown(answerReadings).length > 0);
	const credit = $derived(audio && sound === 'clip' ? creditLine(audio.clips) : '');
	const shownHomophones = $derived((homophones ?? []).filter((word) => word.id !== entry.id));

	let played = $state(false);

	function play(rate?: number): void {
		played = true;
		onPlay(rate);
	}

	/** markPlayed: the session played the word on its own (the card's first showing). */
	export function markPlayed(): void {
		played = true;
	}

	function reveal(): void {
		onDone({ suggested: null, meta: {} });
	}

	usePrimary(() => (revealed ? null : { label: t('flashcards.card.showAnswer'), run: reveal }));

	function firstReading(word: Homophone) {
		return roman.shown(word.readings)[0] ?? null;
	}
	// The pitch-accent lines of the answer (#281): the word's, or only the reading the card is pinned to (#346).
	const pitchOf = $derived({ entryId: entry.id, language: entry.language, reading: item.card?.reading ?? null });
</script>

<FacePrompt>
	<section class="front" aria-label={t('flashcards.listening.front')}>
		<p class="fp-sub">{t('flashcards.listening.prompt')}</p>
		{#if sound !== 'none'}
			<button type="button" class="listen" data-testid="listening-play" onclick={() => play()}>
				<Icon name="sound" size="l" />
				<span>{played ? t('flashcards.listening.playAgain') : t('flashcards.listening.play')}</span>
			</button>
			{#if !revealed}
				<div class="listen-controls">
					<Button variant="plain" onclick={() => play(DICTATION_SLOW)} data-testid="listening-slower">
						{t('flashcards.listening.slower')}
					</Button>
				</div>
			{/if}
			{#if sound === 'voice'}
				<p class="fp-sub source">{t('common.audio.deviceVoice')}</p>
			{/if}
		{:else}
			<div class="no-sound" role="status" data-testid="listening-no-sound">
				<p class="no-sound-title">
					<Icon name="alert" size="s" /> <span>{t('flashcards.listening.noSound.title')}</span>
				</p>
				<!-- One paragraph; no space after a full-width full stop (ja). -->
				<p>
					{joinSentences([
						noSound?.offline
							? t('flashcards.listening.noSound.offline')
							: t('flashcards.listening.noSound.noClip'),
						noSound?.voiceOff
							? t('flashcards.listening.noSound.voiceOff')
							: t('flashcards.listening.noSound.noVoice')
					])}
				</p>
				{#if !revealed && onSkip}
					<div class="skip">
						<Button onclick={onSkip} data-testid="listening-skip">{t('flashcards.listening.skip')}</Button>
						<p class="fp-sub">{t('flashcards.listening.skipNote')}</p>
					</div>
				{/if}
			</div>
		{/if}
	</section>
	{#if !revealed}
		<HintShown {entry} />
	{/if}
</FacePrompt>

<FaceWork>
	{#if !revealed}
		<HintControl />
	{/if}
</FaceWork>

{#if revealed}
	<FaceAnswer pitch={pitchOf}>
		<p class="fa-word" lang={studyLang(entry.language)}>
			<StressedText text={faces.written} stressed={faces.stressed} /><CardGrammar
				language={entry.language}
				attrs={entry.attrs}
			/>
		</p>
		<AnswerAids {entry} />
		{#if hasReadings || (audio && sound !== 'none')}
			<div class="fa-readings">
				{#if hasReadings}
					<ReadingTable
						readings={answerReadings}
						language={entry.language}
						label={t('flashcards.card.readings')}
					/>
				{/if}
				{#if audio && sound !== 'none'}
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
		{#if faces.glosses.length > 0}
			{#key entry.id}<CardGlosses glosses={faces.glosses} folded={faces.folded} />{/key}
		{:else}
			<p class="hint">{t('flashcards.card.noGlosses')}</p>
		{/if}
		<ShadowControl {entry} {sound} onPlayModel={() => onPlay()} {loadModel} />
		{#if shownHomophones.length > 0}
			<section class="homophones" aria-labelledby="listening-homophones" data-testid="listening-homophones">
				<h3 id="listening-homophones" class="fa-source">{t('flashcards.listening.homophones')}</h3>
				<ul>
					{#each shownHomophones as word (word.id)}
						{@const reading = firstReading(word)}
						<li>
							<span class="hw" lang={studyLang(word.language)}>{word.written}</span>
							{#if reading}
								<span class="hr">
									<ReadingText type={reading.type} value={reading.value} language={word.language} />
								</span>
							{/if}
							{#if word.glosses.length > 0}
								<span class="hg">{word.glosses[0].gloss}</span>
							{/if}
						</li>
					{/each}
				</ul>
			</section>
		{/if}
		{#if credit}
			<p class="credit fa-source">{credit}</p>
		{/if}
	</FaceAnswer>
{/if}

<style>
	.front {
		display: grid;
		gap: var(--space-2);
		justify-items: center;
		text-align: center;
	}
	.listen {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-2);
		min-height: calc(var(--hit) * 1.5);
		min-width: min(16rem, 100%);
		max-width: 100%;
		padding: var(--space-2) var(--space-4);
		border: var(--outline-width) solid var(--accent);
		border-radius: 999px;
		background: transparent;
		color: var(--reading-accent);
		font: inherit;
		font-weight: var(--weight-bold);
		cursor: pointer;
	}
	.listen:hover {
		background: var(--selected-wash);
	}
	.listen:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.source {
		margin: 0;
	}
	.listen-controls {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-2);
	}
	.no-sound {
		display: grid;
		gap: var(--space-1);
		max-width: 32rem;
		padding: var(--space-2) var(--space-3);
		border-inline-start: 3px solid var(--warn);
		text-align: start;
	}
	.no-sound p {
		margin: 0;
	}
	.no-sound-title {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		font-weight: var(--weight-strong);
	}
	.skip {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1) var(--space-2);
		margin-top: var(--space-1);
	}
	.homophones {
		display: grid;
		gap: var(--space-1);
		width: 100%;
	}
	.homophones h3 {
		margin: 0;
		font-size: var(--font-size-s);
		font-weight: var(--weight-strong);
	}
	.homophones ul {
		display: grid;
		gap: var(--space-1);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.homophones li {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0 var(--space-2);
		min-width: 0;
	}
	.hw {
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
	}
	.hr {
		color: var(--reading-accent);
	}
	.hg {
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
</style>
