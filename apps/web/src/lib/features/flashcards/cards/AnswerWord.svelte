<script lang="ts">
	// The word of a vocabulary card's answer (reverse, listening, dictation): the word with its stress and grammar, the
	// visual aids, then one row with the readings and the play button, each only when there is something to show.
	// FaceAnswer styles the .fa-* classes.
	import type { ComponentProps } from 'svelte';
	import StressedText from '#lib/components/StressedText.svelte';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import type { Entry } from '#lib/api/types.ts';
	import type { CardAudio } from '#lib/audio/cue.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { t } from '#lib/i18n/index.ts';
	import AnswerAids from '../face/AnswerAids.svelte';
	import CardGrammar from './CardGrammar.svelte';
	import ReadingTable from './ReadingTable.svelte';

	let {
		entry,
		written,
		stressed,
		lang = entry.language,
		readings,
		showReadings,
		audio
	}: {
		entry: Entry;
		written: string;
		stressed?: string | null;
		/** The language the word is marked up in (the workspace's, for a reverse card). */
		lang?: string;
		readings: ComponentProps<typeof ReadingTable>['readings'];
		showReadings: boolean;
		/** The clips to play; none: no play button. */
		audio?: CardAudio | null;
	} = $props();
</script>

<p class="fa-word" lang={studyLang(lang)}>
	<StressedText text={written} {stressed} /><CardGrammar language={entry.language} attrs={entry.attrs} />
</p>
<AnswerAids {entry} />
{#if showReadings || audio}
	<div class="fa-readings">
		{#if showReadings}
			<ReadingTable {readings} language={entry.language} label={t('flashcards.card.readings')} />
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
