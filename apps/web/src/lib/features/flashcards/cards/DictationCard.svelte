<script lang="ts">
	// The dictation card (#229, docs/contracts/cards/dictation.json): the front plays the word (once on its own, then
	// Play again and Slower or Normal speed), shows its meaning to tell homophones apart, and the learner types the
	// word. Every play before the answer beyond the first one and the free replays counts as a hint. The answer
	// marks the typed characters against the closest written form. Without any sound the card says so and offers Skip
	// (the listening card's rule); there is then nothing to transcribe, so no field.
	import StressedText from '#lib/components/StressedText.svelte';
	import CardGrammar from './CardGrammar.svelte';
	import { onMount } from 'svelte';
	import ReadingTable from '#lib/features/flashcards/cards/ReadingTable.svelte';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import HandwritingInput from '#lib/components/HandwritingInput.svelte';
	import { usesHan } from '#lib/languages/index.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import AnswerKeyboard from '#lib/components/AnswerKeyboard.svelte';
	import { useScreenKeyboard } from '#lib/languages/useScreenKeyboard.svelte.ts';
	import { isImeKey } from '#lib/ui/ime.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { useIpaCards } from '#lib/languages/useIpaCards.ts';
	import SlipNote from './SlipNote.svelte';
	import type { Entry } from '#lib/api/types.ts';
	import { creditLine } from '#lib/audio/button.ts';
	import { joinSentences } from '#lib/stats/forecast.ts';
	import type { CardAudio } from '#lib/audio/cue.ts';
	import type { CardResult, FlowItem } from '../session/cardFlow';
	import { buildVocabFaces, cardDictionaries } from './cardView';
	import { cardSlipForms, cardSlipSearch, slipOthers } from './slips';
	import { existingApp } from '#lib/context/context.ts';
	import { buildReverseFront } from './reverse';
	import CardGlosses from './CardGlosses.svelte';
	import type { ListeningSound, NoSound } from './listening';
	import type { ModelAudio } from '#lib/speaking/modelSource.ts';
	import {
		DICTATION_SLOW,
		checkDictation,
		dictationResult,
		freeReplaysLeft,
		replayHints,
		type DictationCheck,
		type DictationSettings
	} from './dictation';
	import AnswerAids from '../face/AnswerAids.svelte';
	import FaceAnswer from '../face/FaceAnswer.svelte';
	import FacePrompt from '../face/FacePrompt.svelte';
	import FaceWork from '../face/FaceWork.svelte';
	import HintControl from '../face/HintControl.svelte';
	import HintShown from '../face/HintShown.svelte';
	import { usePrimary } from '../face/cardFace.svelte';
	import ShadowControl from '#lib/speaking/ShadowControl.svelte';
	import { prefersReducedMotion } from '#lib/ui/water.ts';

	interface Props {
		item: FlowItem;
		entry: Entry;
		/** The runner owns the reveal so Space/Enter can trigger it too. */
		revealed: boolean;
		/** The workspace language: the typed word is study-language text. */
		language: string;
		onDone: (result: CardResult) => void;
		/** The card's sound (listeningAudio); absent while it is being resolved. */
		audio?: CardAudio;
		/** What the front can play. */
		sound: ListeningSound;
		/** Why there is no sound (with `sound: 'none'`). */
		noSound?: NoSound | null;
		/** The workspace's dictation setting: slow by default, free replays. */
		settings: DictationSettings;
		/** Plays the word at a rate (the session's player, so a newer sound stops it). */
		onPlay: (rate: number) => void;
		/** Skip for now: the card leaves this session, nothing is recorded, it stays due. */
		onSkip?: () => void;
		/** The word's audio pack clip, to compare a shadowing take with (Say it, #136). */
		loadModel?: () => Promise<ModelAudio | null>;
		/** The card's own workspace (the session's, #503): its dictionary order and hidden dictionaries; absent: the current one. */
		workspaceId?: number | null;
	}

	let {
		item,
		entry,
		revealed,
		language,
		onDone,
		audio,
		sound,
		noSound = null,
		settings,
		onPlay,
		onSkip,
		loadModel,
		workspaceId = null
	}: Props = $props();
	const roman = useRomanisation();

	// A card pinned to a reading (#346) shows only that reading's meanings and accepts that reading only.
	const pinned = $derived(item.card?.reading);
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
	const front = $derived(buildReverseFront(entry, pinned, prefs));
	const faces = $derived(buildVocabFaces(entry, null, language, pinned, prefs).back);
	// Show IPA on cards (#745): a Portuguese word's IPA shows with the answer unless the workspace says never.
	const ipa = useIpaCards();
	const answerReadings = $derived(ipa.on(faces.readings, entry.language, 'back'));
	const hasReadings = $derived(roman.shown(answerReadings).length > 0);
	const credit = $derived(audio && sound === 'clip' ? creditLine(audio.clips) : '');
	const mainRate = $derived(settings.slow ? DICTATION_SLOW : 1);
	const otherRate = $derived(settings.slow ? 1 : DICTATION_SLOW);

	let typed = $state('');
	// Write instead of type (#70): the handwriting pad; a chosen character is typed into the field.
	let writing = $state(false);
	const canWrite = $derived(usesHan(language));

	function toggleWriting(): void {
		writing = !writing;
		// The pad replaces the on-screen keyboard on a phone.
		if (writing) field?.blur();
	}

	function written(char: string): void {
		typed += char;
	}
	let field = $state<HTMLInputElement | HTMLTextAreaElement>();
	// The on-screen keyboard (#712): offered where the language has one, shown while the workspace keeps it on.
	const keyboard = useScreenKeyboard(() => language);
	/** Plays before the answer, the automatic first one included (dictation.json `replays`). */
	let plays = $state(0);
	let check = $state<DictationCheck | null>(null);

	const left = $derived(freeReplaysLeft(plays, settings.freeReplays));
	// No free replay left (also with 0 free before the first play): the hint note, never "0 left" (the message
	// parser refuses =0 branches).
	const counting = $derived(left === 0);
	const marksRight = $derived(check === null ? 0 : check.answerMarks.filter((m) => m.mark === 'ok').length);
	// Portuguese (#735): the dictionary's words a slip of the marks or an older spelling would hit (slips.ts).
	let others = $state<ReadonlySet<string>>(new Set());
	const slipSearch = cardSlipSearch();
	const slipForms = cardSlipForms();

	onMount(() => {
		void slipOthers(entry.language, entry.written, entry.id, slipSearch, slipForms).then(
			(found) => (others = found)
		);
		if (sound !== 'none') field?.focus();
		// A card that leaves while its field has focus leaves no timer or resize listener behind.
		return () => releaseView?.();
	});

	/** markPlayed: the session played the word on its own (the card's first showing). */
	export function markPlayed(): void {
		if (!revealed) plays += 1;
	}

	/** replay plays the word again at the main rate (the button, and P or Alt+P from the session). */
	export function replay(): void {
		play(mainRate);
	}

	function play(rate: number): void {
		if (!revealed) plays += 1;
		onPlay(rate);
	}

	/** Finishes the card with what was typed; the runner's Space/Enter calls it too. */
	export function finish(): void {
		if (revealed) return;
		const result = checkDictation({ language, entry, typed, pinned, others });
		check = result.verdict === 'empty' ? null : result;
		// A hint asked for with the Hint control is added by the session (hints.ts); replays beyond the free ones are this card's.
		onDone(dictationResult(result.grade, replayHints(plays, settings.freeReplays)));
	}

	usePrimary(() =>
		revealed
			? null
			: { label: typed.trim() === '' ? t('flashcards.card.showAnswer') : t('flashcards.card.check'), run: finish }
	);

	function onFieldKeydown(event: KeyboardEvent): void {
		if (event.key !== 'Enter') return;
		// An IME confirming a candidate also sends Enter (keyCode 229, isComposing, or an open composition).
		if (isImeKey(event)) return;
		event.preventDefault();
		if (typed.trim() === '') return;
		finish();
	}

	// The on-screen keyboard must not hide the field (phone first): once it has opened (the visual viewport shrinks),
	// the field is scrolled into the middle of what is left. Only while the field still has focus: once the learner
	// has moved on (Write by hand, drawing on the pad), the page must not scroll under them.
	/** Stops the pending centring and the resize listener of the field's current focus; null while it has none. */
	let releaseView: (() => void) | null = null;

	function keepInView(): void {
		const el = field;
		if (!el) return;
		releaseView?.();
		// Reduced motion (#369): the jump is instant.
		const centre = () => {
			if (document.activeElement === el)
				el.scrollIntoView?.({ block: 'center', behavior: prefersReducedMotion() ? 'instant' : 'smooth' });
		};
		const timer = setTimeout(centre, 300);
		const vv = typeof window === 'undefined' ? undefined : window.visualViewport;
		vv?.addEventListener('resize', centre);
		const release = (): void => {
			clearTimeout(timer);
			vv?.removeEventListener('resize', centre);
			el.removeEventListener('blur', release);
			if (releaseView === release) releaseView = null;
		};
		releaseView = release;
		el.addEventListener('blur', release, { once: true });
	}
	// The pitch-accent lines of the answer (#281): the word's, or only the reading the card is pinned to (#346).
	const pitchOf = $derived({ entryId: entry.id, language: entry.language, reading: item.card?.reading ?? null });
</script>

<FacePrompt>
	<section class="front" aria-label={t('flashcards.dictation.front')}>
		<p class="fp-sub">{t('flashcards.dictation.prompt')}</p>
		{#if sound !== 'none'}
			<div class="listen-controls">
				<button type="button" class="listen" data-testid="dictation-play" onclick={() => play(mainRate)}>
					<Icon name="sound" size="l" />
					<span>{plays > 0 ? t('flashcards.listening.playAgain') : t('flashcards.listening.play')}</span>
				</button>
				<Button onclick={() => play(otherRate)} data-testid="dictation-other-speed">
					{settings.slow ? t('flashcards.dictation.normalSpeed') : t('flashcards.dictation.slower')}
				</Button>
			</div>
			{#if !revealed}
				<p class="fp-sub replays" role="status" data-testid="dictation-replays">
					{counting
						? t('flashcards.dictation.replayHint')
						: t('flashcards.dictation.freeLeft', { count: left })}
				</p>
			{/if}
			{#if sound === 'voice'}
				<p class="fp-sub source">{t('common.audio.deviceVoice')}</p>
			{/if}
		{:else}
			<div class="no-sound" role="status" data-testid="dictation-no-sound">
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
						<Button onclick={onSkip} data-testid="dictation-skip">{t('flashcards.listening.skip')}</Button>
						<p class="fp-sub">{t('flashcards.listening.skipNote')}</p>
					</div>
				{/if}
			</div>
		{/if}
		{#if front.glosses.length > 0}
			<ol class="glosses fp-sub" aria-label={t('flashcards.card.meaning')}>
				{#each front.glosses as gloss, i (i)}
					<li lang={front.lang}>{gloss}</li>
				{/each}
			</ol>
		{/if}
	</section>
	{#if !revealed}
		<HintShown {entry} />
	{/if}
</FacePrompt>

{#snippet keyboardToggle()}
	<IconButton
		label={t('common.keyboard.show')}
		icon="keyboard"
		pressed={keyboard.on}
		onclick={() => keyboard.toggle(field)}
	/>
{/snippet}

<FaceWork>
	{#if sound !== 'none'}
		<div class="entry" class:right={revealed && check?.verdict === 'right'}>
			<Field
				label={t('flashcards.dictation.field')}
				id="dictation-answer"
				data-testid="dictation-answer"
				autocomplete="off"
				autocapitalize="off"
				spellcheck="false"
				enterkeyhint="done"
				lang={studyLang(language)}
				bind:element={field}
				bind:value={typed}
				disabled={revealed}
				onkeydown={onFieldKeydown}
				onfocus={keepInView}
				inputmode={keyboard.inputMode}
				end={keyboard.offered && !revealed ? keyboardToggle : undefined}
			/>
		</div>
		{#if keyboard.on && !revealed}
			<AnswerKeyboard {keyboard} target={field} />
		{/if}
		{#if !revealed && canWrite}
			<div class="write">
				<Button aria-pressed={writing} onclick={toggleWriting} data-testid="dictation-write">
					{t('flashcards.dictation.write')}
				</Button>
				{#if writing}
					<HandwritingInput {language} onpick={written} limit={8} />
				{/if}
			</div>
		{/if}
	{/if}
	{#if !revealed}
		<HintControl />
	{/if}
</FaceWork>

{#if revealed}
	<FaceAnswer pitch={pitchOf}>
		{#if check !== null}
			<p
				class="feedback"
				class:bad={check.verdict === 'wrong'}
				class:near={check.verdict === 'reading'}
				role="status"
				aria-live="polite"
				data-testid="dictation-verdict"
			>
				<Icon name={check.verdict === 'wrong' ? 'close' : 'check'} size="s" />
				<span>
					{check.verdict === 'right'
						? t('flashcards.card.correct')
						: check.verdict === 'reading'
							? t('flashcards.dictation.reading')
							: t('flashcards.card.notQuite')}<SlipNote slip={check.slip} />
				</span>
			</p>
			{#if check.verdict !== 'right'}
				<dl class="marks" data-testid="dictation-marks">
					<dt>{t('flashcards.dictation.typed')}</dt>
					<dd lang={studyLang(language)}>
						{#each check.typedMarks as m, i (i)}<span class="ch {m.mark}">{m.char}</span>{/each}
					</dd>
					<dt>{t('flashcards.dictation.answer')}</dt>
					<dd lang={studyLang(language)}>
						{#each check.answerMarks as m, i (i)}<span class="ch {m.mark}">{m.char}</span>{/each}
					</dd>
				</dl>
				<p class="fa-source summary">
					{t('flashcards.dictation.marks', { right: marksRight, total: check.answerMarks.length })}
				</p>
			{/if}
		{/if}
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
		{/if}
		<ShadowControl {entry} {sound} onPlayModel={() => onPlay(1)} {loadModel} />
		{#if credit}
			<p class="credit fa-source">{credit}</p>
		{/if}
	</FaceAnswer>
{/if}

<style>
	.write {
		display: grid;
		gap: var(--space-2);
		justify-items: center;
		width: 100%;
	}
	.front {
		display: grid;
		gap: var(--space-2);
		justify-items: center;
		text-align: center;
		width: 100%;
	}
	.listen-controls {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: center;
		gap: var(--space-2);
		max-width: 100%;
	}
	.listen {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-2);
		min-height: calc(var(--hit) * 1.25);
		min-width: min(12rem, 100%);
		max-width: 100%;
		padding: var(--space-2) var(--space-3);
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
	.replays,
	.source {
		margin: 0;
	}
	.glosses {
		display: grid;
		gap: var(--space-1);
		margin: 0;
		padding: 0;
		list-style: none;
		overflow-wrap: anywhere;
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
	.entry {
		width: 100%;
		max-width: 20rem;
		scroll-margin-block: var(--space-6);
	}
	.entry :global(input) {
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
		text-align: center;
	}
	.entry.right :global(input) {
		border-bottom-color: var(--good);
	}
	.feedback {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		font-weight: var(--weight-strong);
		color: var(--text);
		text-align: start;
	}
	.feedback.bad {
		color: var(--readable-bad);
	}
	.marks {
		display: grid;
		grid-template-columns: auto 1fr;
		gap: var(--space-1) var(--space-2);
		align-items: baseline;
		margin: 0;
		max-width: 100%;
	}
	.marks dt {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.marks dd {
		margin: 0;
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
		overflow-wrap: anywhere;
	}
	/* Not colour alone: a wrong character is struck through, a missing one is underlined with dots. */
	.ch.extra {
		color: var(--readable-bad);
		text-decoration: line-through;
		text-decoration-thickness: 2px;
	}
	.ch.missing {
		color: var(--readable-bad);
		text-decoration: underline dotted;
		text-decoration-thickness: 2px;
		text-underline-offset: 0.2em;
	}
	.summary {
		margin: 0;
	}
</style>
