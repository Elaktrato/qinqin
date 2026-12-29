<script lang="ts">
	// One phrase of the phrasebook: the phrase in the study language (Russian stress drawn in the word), its reading
	// through the learner's romanisation setting, its translation and note in the interface language, a button to hear
	// it (a clip kept on the device first, docs/contracts/phrasebooks/README.md "Audio offline") and one to show it
	// full screen to the person the learner talks to.
	import PlayButton from '#lib/components/PlayButton.svelte';
	import StressedText from '#lib/components/StressedText.svelte';
	import { naturalClip } from '#lib/audio/player.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { hasInWordReadings } from '#lib/languages/profiles.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { IconButton } from '#lib/ui/index.ts';
	import { readingTag } from '../uiText';
	import { textIn, translationIn, type Phrase } from './data';

	let {
		phrase,
		language,
		deviceVoice,
		keptClip = null,
		onshow
	}: {
		phrase: Phrase;
		language: string;
		deviceVoice: boolean;
		/** The object URL of the phrase's clip kept on the device, or null. */
		keptClip?: string | null;
		onshow: () => void;
	} = $props();

	const ui = getLanguage();
	const roman = useRomanisation();
	const inWord = $derived(hasInWordReadings(language));
	const reading = $derived(inWord ? '' : roman.text(phrase.reading, language));
	const lang = $derived(studyLang(language) ?? language);
	const clips = $derived(keptClip === null ? [] : [naturalClip(keptClip)]);
</script>

<li class="phrase" data-testid="phrase">
	<div class="line">
		<span class="text" {lang}>
			{#if inWord}<StressedText text={phrase.text} stressed={phrase.reading} />{:else}{phrase.text}{/if}
		</span>
		<span class="buttons">
			<PlayButton {clips} speakText={phrase.text} {lang} {deviceVoice} label={t('courses.phrasebook.play')} />
			<IconButton icon="full-screen" label={t('courses.phrasebook.show')} onclick={onshow} />
		</span>
	</div>
	{#if reading}<span class="reading" lang={readingTag(reading, language)}>{reading}</span>{/if}
	{#if translationIn(phrase, ui)}<span class="translation">{translationIn(phrase, ui)}</span>{/if}
	{#if phrase.note}<span class="note">{textIn(phrase.note, ui)}</span>{/if}
</li>

<style>
	.phrase {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		padding: var(--space-3) 0;
		border-bottom: 1px solid var(--hair);
	}
	.line {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
	}
	.text {
		font-size: var(--font-size-l);
		overflow-wrap: anywhere;
	}
	.buttons {
		display: flex;
		align-items: center;
		flex-shrink: 0;
	}
	.reading,
	.translation {
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.note {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
		font-style: italic;
	}
</style>
