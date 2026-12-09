<script lang="ts">
	// The card of a session showing (#418): one of the ten card kinds, inside the face's HintScope and {#key}.
	// Markup moved from the session page unchanged; the instances a key press drives (reverse, listening,
	// dictation) bind to the controller's fields.
	import ClozeCard from '#lib/features/flashcards/cards/ClozeCard.svelte';
	import ReverseCard from '#lib/features/flashcards/cards/ReverseCard.svelte';
	import SentenceCard from '#lib/features/flashcards/cards/SentenceCard.svelte';
	import ReadCard from '#lib/features/flashcards/cards/ReadCard.svelte';
	import ListeningCard from '#lib/features/flashcards/cards/ListeningCard.svelte';
	import DictationCard from '#lib/features/flashcards/cards/DictationCard.svelte';
	import SpeakingCard from '#lib/features/flashcards/cards/SpeakingCard.svelte';
	import ToneCard from '#lib/features/flashcards/cards/ToneCard.svelte';
	import VocabCard from '#lib/features/flashcards/cards/VocabCard.svelte';
	import WritingCard from '#lib/features/flashcards/cards/WritingCard.svelte';
	import { useSession } from '#lib/context/context.ts';
	import type { CardResult } from './cardFlow';
	import type { Resolved, StudySessionController } from './sessionController.svelte';
	import type { StarterView } from './sessionHints.svelte';

	const session = useSession();

	let {
		ctl,
		current,
		starter,
		done,
		onCardDone
	}: {
		ctl: StudySessionController;
		/** The card shown (the current one, or a step's under Back). */
		current: Resolved;
		starter: StarterView | null;
		/** Answered: the current card finished, or any step shown by Back. */
		done: boolean;
		/** The card's onDone: the controller's for the current card, nothing under Back. */
		onCardDone: (result: CardResult) => unknown;
	} = $props();
</script>

{#if current.item.kind === 'vocab'}
	<VocabCard
		workspaceId={ctl.sessionWorkspaceId}
		{starter}
		item={current.item}
		entry={current.entry}
		revealed={done}
		onDone={onCardDone}
		audio={ctl.currentAudio ?? undefined}
	/>
{:else if current.item.kind === 'sentence' && current.sentence !== null}
	<SentenceCard
		item={current.item}
		entry={current.entry}
		sentence={current.sentence}
		tier={current.tier}
		seed={current.seed}
		language={ctl.sessionLanguage || current.entry.language}
		{done}
		onDone={onCardDone}
	/>
{:else if current.item.kind === 'writing'}
	<WritingCard
		item={current.item}
		entry={current.entry}
		chars={current.chars}
		{done}
		onDone={onCardDone}
		workspaceId={ctl.sessionWorkspaceId}
	/>
{:else if current.item.kind === 'reverse'}
	<ReverseCard
		workspaceId={ctl.sessionWorkspaceId}
		bind:this={ctl.reverseCard}
		item={current.item}
		entry={current.entry}
		revealed={done}
		language={ctl.sessionLanguage || current.entry.language}
		onDone={onCardDone}
		audio={ctl.currentAudio ?? undefined}
	/>
{:else if current.item.kind === 'cloze' && current.cloze !== undefined}
	<ClozeCard
		item={current.item}
		entry={current.entry}
		sentence={current.cloze.sentence}
		prompt={current.cloze.prompt}
		mode={current.cloze.mode}
		choices={current.cloze.choices}
		accepted={current.cloze.accepted}
		language={ctl.sessionLanguage || current.entry.language}
		{done}
		onDone={onCardDone}
	/>
{:else if current.item.kind === 'read' && current.sentence !== null}
	<ReadCard
		item={current.item}
		entry={current.entry}
		sentence={current.sentence}
		revealed={done}
		language={ctl.sessionLanguage || current.entry.language}
		known={ctl.sessionKnown}
		studyWorkspaceId={ctl.sessionWorkspaceId}
		onDone={onCardDone}
		onTranslated={(next) => ctl.translatedSentences.set(next.id, next)}
	/>
{:else if current.item.kind === 'listening' && current.listening !== undefined}
	<ListeningCard
		workspaceId={ctl.sessionWorkspaceId}
		bind:this={ctl.listeningCard}
		item={current.item}
		entry={current.entry}
		revealed={done}
		onDone={onCardDone}
		audio={current.listening.audio}
		sound={current.listening.sound}
		noSound={current.listening.noSound}
		onPlay={(rate) => ctl.playCurrent(rate)}
		loadModel={current.listening.sound === 'clip' ? ctl.speakingModel(current.listening.audio) : undefined}
		onSkip={ctl.viewing === null && !current.item.virtual ? () => void ctl.skipListening(current.item) : undefined}
		homophones={ctl.homophones[String(current.entry.id)] ?? null}
	/>
{:else if current.item.kind === 'dictation' && current.dictation !== undefined}
	<DictationCard
		workspaceId={ctl.sessionWorkspaceId}
		bind:this={ctl.dictationCard}
		item={current.item}
		entry={current.entry}
		revealed={done}
		language={ctl.sessionLanguage || current.entry.language}
		onDone={onCardDone}
		audio={current.dictation.audio}
		sound={current.dictation.sound}
		noSound={current.dictation.noSound}
		settings={ctl.dictationSettings}
		onPlay={(rate) => ctl.playCurrent(rate)}
		loadModel={current.dictation.sound === 'clip' ? ctl.speakingModel(current.dictation.audio) : undefined}
		onSkip={ctl.viewing === null && !current.item.virtual ? () => void ctl.skipListening(current.item) : undefined}
	/>
{:else if current.item.kind === 'speaking' && current.speaking !== undefined}
	{@const spoken = current.speaking}
	{@const takeKey = `${ctl.index}:${current.item.cardId}`}
	<SpeakingCard
		workspaceId={ctl.sessionWorkspaceId}
		item={current.item}
		entry={current.entry}
		revealed={done}
		onDone={onCardDone}
		sound={spoken.sound}
		onPlay={() => ctl.playCurrent()}
		loadModel={spoken.sound === 'clip' ? ctl.speakingModel(spoken.audio) : undefined}
		accents={spoken.accents}
		kept={session.recordings.on}
		earlier={spoken.earlier}
		onTake={ctl.viewing === null ? (blob) => ctl.setSpokenTake({ key: takeKey, blob }) : undefined}
	/>
{:else if current.item.kind === 'tone'}
	<ToneCard
		item={current.item}
		entry={current.entry}
		{done}
		onDone={onCardDone}
		audio={ctl.currentAudio ?? undefined}
	/>
{/if}
