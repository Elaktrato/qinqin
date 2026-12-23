<script lang="ts">
	// Say it (#136, CardSpeaking board): play the model, record yourself, play your take back, and see both sound waves
	// with one line of advice (#213 stages 1 and 2, on the device). The microphone is asked for only when Record
	// is first pressed and is released as soon as a take ends. A take lives in memory (an object URL for playback) and
	// is dropped when the panel goes; the caller may keep it (`onTake`, Keep my recordings). Nothing is sent anywhere.
	// After a take its sound wave shows as voice-message bars, with the model clip's above it to slide and play together
	// (SlideCompare, #492; the pitch lines are a switch there). A voice is the model's wave too when its speech can be
	// had as audio (#519, modelSource.ts): the AI voice's clip, the server's natural voice, or the device voice spoken
	// into a file in the Android app; the row then names the voice. The page's speech synthesis cannot be captured, and
	// a clip of NaN or silence is not drawn: the take's wave alone, with a note. The waves live in memory with the take
	// and go with the panel; the natural voice is made on the learner's own server from the text, never the take.
	// Online, a take may also be sent, on a press, to a speech recogniser to see whether it was understood (#430,
	// HearingCheck: stages 3 and 4); the page names the recogniser first.
	import { onDestroy, untrack } from 'svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import type { ListeningSound } from '#lib/features/flashcards/cards/listening.ts';
	import {
		speakingAdvice,
		speakingFeedback,
		speakingPinyin,
		type SpeakingAdvice,
		type TakeOutcome
	} from '#lib/features/flashcards/cards/speaking.ts';
	import SlideCompare from './SlideCompare.svelte';
	import HearingCheck from './HearingCheck.svelte';
	import { aiOn } from '#lib/features/index.ts';
	import { hearingReading, MAX_TEXT_RUNES, type HearingCapabilities, checkTake } from './hearing';
	import { createSlidePlayer, type SlidePlayer } from './slidePlayer';
	import type { Waveform } from './waveform';
	import { compareContours } from './compare';
	import { audible, type ModelAudio, type ModelSource } from './modelSource';
	import type { Contour } from './contour';
	import { expectedTones, judgeTones } from './mandarin';
	import { judgeAccent, type PitchAccentPattern } from './japanese';
	import {
		browserMicrophone,
		decodeTake,
		type Microphone,
		type MicrophoneProblem,
		type MicrophoneState
	} from './microphone';
	import type { KeptTake } from './recordings';
	import { createAnalyser, type PitchAnalyser } from './worker';
	import { DEFAULT_STRICTNESS, strictThresholds, type Strictness } from './strictness';
	import { existingApp } from '#lib/context/context.ts';

	interface Props {
		/** The word as written (Mandarin tone sandhi reads it). */
		written: string;
		language: string;
		readings: readonly { type: string; value: string }[];
		/** What the model is: a clip, a voice, or nothing (the listening card's rule). */
		model: ListeningSound;
		/** Plays the model through the session's player. */
		onPlayModel?: () => void;
		/**
		 * The model's audio to compare with (modelSource.ts): a clip, or a voice's speech when it can be had as audio
		 * (#519). Absent: there is none here (no model, or the browser's device voice).
		 */
		loadModel?: () => Promise<ModelAudio | null>;
		/** The word's pitch-accent patterns (Japanese, #182). */
		accents?: readonly PitchAccentPattern[];
		/** Whether takes are kept on this device (Settings → Keep my recordings): only what the privacy line says. */
		kept?: boolean;
		/** The first kept take of this word, to hear the progress. */
		earlier?: KeptTake | null;
		/** A take ended (the speaking card is done; the caller may keep it). */
		onTake?: (blob: Blob) => void;
		/** Free practice outside a speaking card (Say it on a page): the privacy line says so. */
		practice?: boolean;
		/** How strict the feedback is (Settings → How strict); absent: this person's level on this device. */
		strictness?: Strictness;
		/** Test seams: the microphone, the pitch analyser, the decoder and the take's playback. */
		microphone?: (onState: (s: MicrophoneState) => void) => Microphone;
		analyser?: PitchAnalyser;
		decode?: (blob: Blob) => Promise<{ samples: Float32Array; sampleRate: number }>;
		playTake?: (url: string) => void;
		slidePlayer?: SlidePlayer;
		hearingCapabilities?: (workspaceId: number) => Promise<HearingCapabilities>;
		hearingCheck?: typeof checkTake;
	}

	let {
		written,
		language,
		readings,
		model,
		onPlayModel,
		loadModel,
		accents = [],
		kept = false,
		earlier = null,
		onTake,
		practice = false,
		strictness,
		microphone,
		analyser,
		decode = decodeTake,
		playTake,
		slidePlayer,
		hearingCapabilities,
		hearingCheck
	}: Props = $props();

	const uid = $props.id();
	const app = existingApp();
	const level = $derived(strictness ?? app?.session?.speakingStrictness?.level ?? DEFAULT_STRICTNESS);
	let mic: Microphone | null = null;
	let micState = $state<MicrophoneState>({ kind: 'idle' });
	let takeUrl = $state<string | null>(null);
	// The last take's samples, for the check whether it was understood (raw: never proxied).
	let lastTake = $state.raw<{ samples: Float32Array; sampleRate: number } | null>(null);
	const workspaceId = $derived(app?.session?.workspaces.current?.id ?? null);
	const online = $derived(app?.offline.online ?? false);
	// A sentence longer than a check takes is not offered: its cut text would not match the whole take.
	// The hearing check is the AI's: not offered while the learner's AI switch is off (Settings → Features).
	const checkable = $derived(
		Array.from(written.trim()).length <= MAX_TEXT_RUNES && aiOn(app?.session?.features.list ?? [])
	);
	let outcome = $state<TakeOutcome | null>(null);
	let busy = $state(false);
	let earlierUrl: string | null = null;
	let audio: HTMLAudioElement | null = null;
	let ownAnalyser: PitchAnalyser | null = null;
	let ownSlidePlayer: SlidePlayer | null = null;
	let theModelClip: Promise<ModelClip | null> | null = null;
	// Chosen once, Overlay and Show pitch stay as they are for the next take.
	let overlay = $state(false);
	let showPitch = $state(false);
	// Raw: replaced whole, never changed in place; no deep proxies over the contours drawn every frame.
	let slide = $state.raw<{
		model: { wave: Waveform; contour: Contour; source: ModelSource } | null;
		take: { wave: Waveform; contour: Contour };
		suggested: number;
		sources: { model: Blob | null; take: Blob };
	} | null>(null);
	// Why there is no model wave beside the take: a voice (nothing to decode) or a clip that would not decode.
	let modelMissing = $state<'voice' | 'unreadable' | null>(null);

	interface ModelClip {
		blob: Blob;
		source: ModelSource;
		contour: Contour;
		wave: Waveform;
	}

	const feedback = $derived(
		speakingFeedback({
			language,
			model,
			readings,
			accents: accents.length,
			voiceAudio: model === 'voice' && loadModel !== undefined
		})
	);
	// Before a take: how to go about it; while a take is analysed: nothing; then what the analysis found.
	const advice = $derived<SpeakingAdvice | null>(busy ? null : speakingAdvice(takeUrl === null ? null : outcome));
	const recording = $derived(micState.kind === 'recording');
	const waiting = $derived(micState.kind === 'asking' || micState.kind === 'processing' || busy);

	function analyserOf(): PitchAnalyser {
		if (analyser) return analyser;
		ownAnalyser ??= createAnalyser();
		return ownAnalyser;
	}

	function adviceText(a: SpeakingAdvice): string {
		switch (a.id) {
			case 'tone':
				return t('study.speaking.advice.tone', { syllable: a.syllable, heard: a.heard, expected: a.expected });
			case 'before':
				return practice ? t('study.speaking.advice.practiceBefore') : t('study.speaking.advice.before');
			case 'unsure':
				return t('study.speaking.advice.unsure');
			case 'tonesRight':
				return t('study.speaking.advice.tonesRight');
			case 'accent':
				return t('study.speaking.advice.accent');
			case 'accentRight':
				return t('study.speaking.advice.accentRight');
			case 'compare':
				return practice ? t('study.speaking.advice.practiceCompare') : t('study.speaking.advice.compare');
			case 'self':
				return practice ? t('study.speaking.advice.practiceSelf') : t('study.speaking.advice.self');
		}
	}

	function problemText(problem: MicrophoneProblem): string {
		switch (problem) {
			case 'denied':
				return t('study.speaking.problem.denied');
			case 'blocked':
				return t('study.speaking.problem.blocked');
			case 'unavailable':
				return t('study.speaking.problem.unavailable');
			case 'busy':
				return t('study.speaking.problem.busy');
			case 'unsupported':
				return t('study.speaking.problem.unsupported');
			case 'insecure':
				return t('study.speaking.problem.insecure');
			case 'failed':
				return t('study.speaking.problem.failed');
		}
	}

	function statusText(s: MicrophoneState): string {
		switch (s.kind) {
			case 'asking':
				return t('study.speaking.status.asking');
			case 'recording':
				return t('study.speaking.status.recording');
			case 'processing':
				return t('study.speaking.status.processing');
			case 'problem':
				return problemText(s.problem);
			default:
				return busy ? t('study.speaking.status.processing') : '';
		}
	}

	async function theModel(a: PitchAnalyser): Promise<ModelClip | null> {
		if (feedback.compare !== 'model' || !loadModel) return null;
		theModelClip ??= (async () => {
			try {
				const got = await loadModel();
				if (!got) return null;
				const { samples, sampleRate } = await decode(got.blob);
				// A clip of mostly NaN or silence is never drawn as a flat model wave: the take alone, with the note.
				if (!audible(samples)) return null;
				const analysis = await a.analyse(samples, sampleRate);
				return { blob: got.blob, source: got.source, contour: analysis.contour, wave: analysis.waveform };
			} catch {
				return null;
			}
		})();
		return theModelClip;
	}

	async function judge(samples: Float32Array, sampleRate: number, blob: Blob): Promise<void> {
		busy = true;
		try {
			const a = analyserOf();
			const analysis = await a.analyse(samples, sampleRate);
			const take = analysis.contour;
			const clip = await theModel(a);
			const ref = clip?.contour ?? null;
			const next: TakeOutcome = { failed: false };
			if (clip && ref) {
				const c = compareContours(ref, take);
				next.comparison = { sure: c.sure };
				slide = {
					model: { wave: clip.wave, contour: ref, source: clip.source },
					take: { wave: analysis.waveform, contour: take },
					suggested: c.offset,
					sources: { model: clip.blob, take: blob }
				};
				modelMissing = null;
			} else {
				slide = {
					model: null,
					take: { wave: analysis.waveform, contour: take },
					suggested: 0,
					sources: { model: null, take: blob }
				};
				modelMissing = model === 'voice' ? 'voice' : model === 'clip' ? 'unreadable' : null;
			}
			const pinyin = speakingPinyin(readings);
			const thresholds = strictThresholds(level);
			if (feedback.judge === 'tones' && pinyin !== null)
				next.tones = judgeTones(take, expectedTones(pinyin, written), thresholds);
			if (feedback.judge === 'accent' && accents.length > 0)
				next.accent = { match: judgeAccent(take, accents[0], thresholds).match };
			outcome = next;
		} catch {
			outcome = { failed: true };
			slide = null;
			modelMissing = null;
		} finally {
			busy = false;
		}
	}

	async function record(): Promise<void> {
		if (waiting) return;
		mic ??= (microphone ?? browserMicrophone)((s) => (micState = s));
		if (micState.kind === 'recording') {
			let take;
			try {
				take = await mic.stop();
			} catch {
				return;
			}
			if (takeUrl) URL.revokeObjectURL(takeUrl);
			takeUrl = URL.createObjectURL(take.blob);
			outcome = null;
			slide = null;
			modelMissing = null;
			onTake?.(take.blob);
			lastTake = { samples: take.samples, sampleRate: take.sampleRate };
			await judge(take.samples, take.sampleRate, take.blob);
			return;
		}
		// The speaker must be quiet while the microphone listens: what plays here would bleed into the take.
		audio?.pause();
		quietWaves();
		await mic.start();
	}

	/** The side-by-side view's playback: one per panel, so a new recording can silence it. */
	function slidePlayerOf(): SlidePlayer {
		if (slidePlayer) return slidePlayer;
		ownSlidePlayer ??= createSlidePlayer();
		return ownSlidePlayer;
	}

	/** The waves' playback stops when a round button plays something else, so two sounds never mix by accident. */
	function quietWaves(): void {
		ownSlidePlayer?.stop();
		slidePlayer?.stop();
	}

	function play(url: string): void {
		quietWaves();
		if (playTake) return playTake(url);
		try {
			audio?.pause();
			audio = new Audio(url);
			void audio.play().catch(() => undefined);
		} catch {
			// No audio element (a test page): nothing to play.
		}
	}

	function playEarlier(): void {
		if (!earlier) return;
		earlierUrl ??= URL.createObjectURL(earlier.blob);
		play(earlierUrl);
	}

	onDestroy(() => {
		untrack(() => {
			mic?.cancel();
			audio?.pause();
			if (takeUrl) URL.revokeObjectURL(takeUrl);
			if (earlierUrl) URL.revokeObjectURL(earlierUrl);
			ownAnalyser?.dispose();
			ownSlidePlayer?.dispose();
		});
	});

	const recordLabel = $derived(
		recording ? t('study.speaking.stop') : takeUrl ? t('study.speaking.recordAgain') : t('study.speaking.record')
	);
</script>

<div class="speak" role="group" aria-labelledby="{uid}-h">
	<h3 id="{uid}-h" class="visually-hidden">{t('study.speaking.panel')}</h3>
	{#if slide}
		{#key slide}
			<SlideCompare
				model={slide.model}
				modelSource={slide.model?.source}
				take={slide.take}
				suggested={slide.suggested}
				sources={slide.sources}
				player={slidePlayerOf()}
				bind:overlay
				bind:pitch={showPitch}
			/>
		{/key}
		{#if modelMissing}
			<p class="note" data-testid="speak-wave-note">
				{modelMissing === 'voice' ? t('study.speaking.slide.needsClip') : t('study.speaking.slide.unreadable')}
			</p>
		{/if}
	{/if}
	<div class="buttons">
		<IconButton
			tone="soft"
			icon="sound"
			label={t('study.speaking.playModel')}
			disabled={model === 'none' || !onPlayModel}
			onclick={() => {
				quietWaves();
				onPlayModel?.();
			}}
			data-testid="speak-model"
		/>
		<IconButton
			tone="record"
			icon={recording ? 'stop' : 'mic'}
			label={recordLabel}
			disabled={waiting}
			onclick={() => void record()}
			data-testid="speak-record"
		/>
		<IconButton
			tone="soft"
			icon="play"
			label={t('study.speaking.playYours')}
			disabled={takeUrl === null}
			onclick={() => takeUrl && play(takeUrl)}
			data-testid="speak-yours"
		/>
	</div>
	<p class="status" role="status" data-testid="speak-status" data-state={micState.kind}>
		{#if micState.kind === 'recording'}<span class="dot" aria-hidden="true"></span>{/if}{statusText(micState)}
	</p>
	{#if model === 'none'}
		<p class="note" data-testid="speak-no-model">
			{practice ? t('study.speaking.noModelPractice') : t('study.speaking.noModel')}
		</p>
	{/if}
	{#if advice}
		<p class="advice" data-testid="speak-advice" aria-live="polite">{adviceText(advice)}</p>
	{/if}
	{#if lastTake && workspaceId !== null && online && checkable}
		<HearingCheck
			{workspaceId}
			{language}
			take={lastTake}
			disabled={busy || recording}
			target={{ text: written, reading: hearingReading(language, readings) }}
			capabilities={hearingCapabilities}
			check={hearingCheck}
		/>
	{/if}
	{#if earlier}
		<button type="button" class="link" onclick={playEarlier} data-testid="speak-earlier">
			{t('study.speaking.firstTry', { date: formatDate(earlier.at, { dateStyle: 'medium' }) })}
		</button>
	{/if}
	<p class="privacy">
		{kept
			? t('study.speaking.privacy.kept')
			: practice
				? t('study.speaking.privacy.practice')
				: t('study.speaking.privacy.memory')}
		{#if slide?.model?.source === 'natural'}{' '}<span data-testid="speak-privacy-natural">
				{t('study.speaking.privacy.natural')}
			</span>{/if}
	</p>
</div>

<style>
	.speak {
		display: grid;
		justify-items: center;
		gap: var(--space-2);
		width: 100%;
		text-align: center;
	}
	.speak p {
		margin: 0;
	}
	.buttons {
		display: flex;
		gap: var(--space-3);
	}
	.status:empty {
		display: none;
	}
	.status {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		font-weight: var(--weight-strong);
	}
	.status[data-state='problem'] {
		color: var(--readable-bad);
	}
	.dot {
		width: 0.5rem;
		height: 0.5rem;
		border-radius: 50%;
		background: var(--bad);
	}
	.advice {
		max-width: 32rem;
		color: var(--text);
	}
	.note,
	.privacy {
		max-width: 32rem;
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	.link {
		min-height: var(--hit);
		padding: 0 var(--space-2);
		border: none;
		background: transparent;
		color: var(--accent);
		font: inherit;
		font-weight: var(--weight-bold);
		cursor: pointer;
	}
	.link:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
</style>
