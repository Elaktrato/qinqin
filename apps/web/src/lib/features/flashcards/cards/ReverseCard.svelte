<script lang="ts">
	import StressedText from '#lib/components/StressedText.svelte';
	import CardGrammar from './CardGrammar.svelte';
	import { isImeKey } from '#lib/ui/ime.ts';
	import ReadingTable from '#lib/features/flashcards/cards/ReadingTable.svelte';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { useIpaCards } from '#lib/languages/useIpaCards.ts';
	import { onMount } from 'svelte';
	import type { Entry } from '#lib/api/types.ts';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import { creditLine } from '#lib/audio/button.ts';
	import type { CardAudio } from '#lib/audio/cue.ts';
	import type { CardResult, FlowItem } from '../session/cardFlow';
	import { buildVocabFaces, cardDictionaries } from './cardView';
	import { existingApp } from '#lib/context/context.ts';
	import CardGlosses from './CardGlosses.svelte';
	import { acceptedReverseAnswers, buildReverseFront, reverseSlip, suggestReverseGrade } from './reverse';
	import SlipNote from './SlipNote.svelte';
	import { cardSlipForms, cardSlipSearch, slipOthers } from './slips';
	import type { ReviewMeta } from '#lib/studycore/types.ts';
	import Field from '#lib/ui/Field.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import AnswerKeyboard from '#lib/components/AnswerKeyboard.svelte';
	import { useScreenKeyboard } from '#lib/languages/useScreenKeyboard.svelte.ts';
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
		/** The workspace language: the typed word is target-language text. */
		language: string;
		onDone: (result: CardResult) => void;
		audio?: CardAudio;
		/** The card's own workspace (the session's, #503): its dictionary order and hidden dictionaries; absent: the current one. */
		workspaceId?: number | null;
	}

	let { item, entry, revealed, language, onDone, audio, workspaceId = null }: Props = $props();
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
	const front = $derived(buildReverseFront(entry, item.card?.reading, prefs));
	const faces = $derived(buildVocabFaces(entry, null, language, item.card?.reading, prefs).back);
	const accepted = $derived(acceptedReverseAnswers(entry, item.card?.reading));
	// Show IPA on cards (#745): a Portuguese word's IPA shows with the answer unless the workspace says never.
	const ipa = useIpaCards();
	const answerReadings = $derived(ipa.on(faces.readings, entry.language, 'back'));
	const credit = $derived(audio ? creditLine(audio.clips) : '');

	let typed = $state('');
	let field = $state<HTMLInputElement | HTMLTextAreaElement>();
	// The on-screen keyboard (#712): offered where the language has one, shown while the workspace keeps it on.
	const keyboard = useScreenKeyboard(() => language);

	// Portuguese (#735): the dictionary's words a slip of the marks or an older spelling would hit (slips.ts).
	let others = $state<ReadonlySet<string>>(new Set());
	const slipSearch = cardSlipSearch();
	const slipForms = cardSlipForms();
	const typedGrade = $derived(suggestReverseGrade({ typed, accepted, language: entry.language, others }));
	const verdict = $derived(typedGrade === null ? null : typedGrade === 1 ? 'wrong' : 'right');
	// A slip graded right says what was corrected (#745).
	const slip = $derived(reverseSlip({ typed, accepted, language: entry.language, others }));

	onMount(() => {
		field?.focus();
		void slipOthers(entry.language, entry.written, entry.id, slipSearch, slipForms).then(
			(found) => (others = found)
		);
	});

	/** Finishes the card with what was typed; the runner's Space/Enter calls it too. */
	export function finish(): void {
		if (revealed) return;
		// A hint asked for with the Hint control is added by the session (lib/features/flashcards/face/hints.ts).
		const suggested = suggestReverseGrade({ typed, accepted, language: entry.language, others });
		const meta: ReviewMeta = {};
		if (suggested === 1) meta.mistakes = 1;
		onDone({ suggested, meta });
	}

	// The docked primary (#101): Show answer while the field is empty, Check
	// once something is typed; both finish the card as before.
	usePrimary(() =>
		revealed
			? null
			: { label: typed.trim() === '' ? t('flashcards.card.showAnswer') : t('flashcards.card.check'), run: finish }
	);

	function onFieldKeydown(event: KeyboardEvent): void {
		if (event.key !== 'Enter') return;
		// An IME confirming a candidate also sends Enter (keyCode 229).
		if (isImeKey(event)) return;
		event.preventDefault();
		if (typed.trim() === '') return;
		finish();
	}
	// The pitch-accent lines of the answer (#281): the word's, or only the reading the card is pinned to (#346).
	const pitchOf = $derived({ entryId: entry.id, language: entry.language, reading: item.card?.reading ?? null });
</script>

<FacePrompt>
	<section class="front" aria-label={t('flashcards.card.meaning')}>
		{#if front.pos.length > 0}
			<p class="fp-sub">{front.pos.join(', ')}</p>
		{/if}
		{#if front.glosses.length > 0}
			<ol class="glosses fp-meaning">
				{#each front.glosses as gloss, i (i)}
					<li lang={front.lang}>{gloss}</li>
				{/each}
			</ol>
		{:else}
			<p class="fp-sub">{t('flashcards.card.noGlosses')}</p>
		{/if}
	</section>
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
	<div class="entry" class:right={revealed && verdict === 'right'}>
		<Field
			label={t('flashcards.card.typeWord')}
			id="reverse-answer"
			data-testid="typing-answer"
			autocomplete="off"
			autocapitalize="off"
			spellcheck="false"
			lang={language}
			bind:element={field}
			bind:value={typed}
			disabled={revealed}
			onkeydown={onFieldKeydown}
			inputmode={keyboard.inputMode}
			end={keyboard.offered && !revealed ? keyboardToggle : undefined}
		/>
	</div>
	{#if keyboard.on && !revealed}
		<AnswerKeyboard {keyboard} target={field} />
	{/if}
	{#if !revealed}
		<HintShown {entry} />
		<HintControl />
	{/if}
</FaceWork>

{#if revealed}
	<FaceAnswer pitch={pitchOf}>
		{#if verdict !== null}
			<p class="feedback" class:bad={verdict === 'wrong'} role="status" aria-live="polite">
				<Icon name={verdict === 'right' ? 'check' : 'close'} size="s" />
				<span>
					{verdict === 'right' ? t('flashcards.card.correct') : t('flashcards.card.notQuite')}<SlipNote
						{slip}
					/>
				</span>
			</p>
		{/if}
		<p class="fa-word" lang={studyLang(language)}>
			<StressedText text={faces.written} stressed={faces.stressed} /><CardGrammar
				language={entry.language}
				attrs={entry.attrs}
			/>
		</p>
		<AnswerAids {entry} />
		{#if roman.shown(answerReadings).length > 0 || audio}
			<div class="fa-readings">
				{#if roman.shown(answerReadings).length > 0}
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
		{#key entry.id}<CardGlosses glosses={faces.glosses} folded={faces.folded} />{/key}
		{#if credit}
			<p class="credit fa-source">{credit}</p>
		{/if}
	</FaceAnswer>
{/if}

<style>
	.front {
		display: grid;
		gap: var(--space-1);
		justify-items: center;
	}
	.glosses {
		display: grid;
		gap: var(--space-1);
		padding: 0;
		list-style: none;
	}
	.entry {
		width: 100%;
		max-width: 20rem;
	}
	.entry :global(input) {
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
		text-align: center;
	}
	.entry.right :global(input) {
		box-shadow: inset 0 -2px 0 var(--good);
	}
	.feedback {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		font-weight: var(--weight-strong);
		color: var(--text);
	}
	.feedback.bad {
		color: var(--readable-bad);
	}
</style>
