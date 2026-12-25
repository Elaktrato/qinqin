<script lang="ts">
	// A word (or character) introduced in a lesson (#222, Ruling 13; v0.11.0 LessonWord board, #360): the kicker, its
	// reading in the accent as the workspace's romanisation setting allows (#284), the form large, its gloss and the
	// device voice; a single character also shows its origin (#230), without links out of the lesson. A word with a
	// picture shows it above, as a Starter card does (#212; nothing when the Pictures aid is off or no pack maps it).
	import EntryPicture from '#lib/aids/EntryPicture.svelte';
	import CharacterOrigin from '#lib/aids/CharacterOrigin.svelte';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import { readingLang, studyLang, type ScriptVariant } from '#lib/i18n/lang.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import type { WordInfo } from './flow';
	import { pinyinOf, taiwanFirst, voiceLangOf } from './taiwan';
	import { readingTag } from './uiText';

	let {
		word,
		language,
		deviceVoice,
		heading,
		variant
	}: { word: WordInfo; language: string; deviceVoice: boolean; heading: string; variant?: ScriptVariant } = $props();

	const roman = useRomanisation();
	// A Taiwan learner sees the word's Taiwan reading and hears a Taiwan voice (#567, #568).
	const taiwan = $derived(taiwanFirst(language, variant, roman.prefs));
	const reading = $derived(roman.text(pinyinOf(word, taiwan), language));
	const bopomofo = $derived(roman.text(word.bopomofo ?? '', language));
</script>

<section class="word" aria-label={heading}>
	<p class="kicker">{heading}</p>
	<div class="card">
		{#if word.entryId > 0}{#key word.entryId}<EntryPicture entryId={word.entryId} size={7} />{/key}{/if}
		{#if reading}<p class="reading" lang={readingTag(reading, language)}>{reading}</p>{/if}
		{#if bopomofo}<p class="reading" lang={readingLang('bopomofo', language)}>{bopomofo}</p>{/if}
		<p class="form" lang={studyLang(language, { variant }) ?? language}>{word.form}</p>
		<p class="gloss">{word.gloss ?? t('courses.player.noGloss')}</p>
		<PlayButton
			clips={[]}
			speakText={word.form}
			lang={voiceLangOf(language, taiwan)}
			reading={taiwan && word.taiwan ? word.taiwan : undefined}
			{deviceVoice}
			label={word.form}
		/>
	</div>
	<div class="origin">
		<CharacterOrigin entryId={word.entryId} written={word.form} {language} heading={null} links={false} />
	</div>
</section>

<style>
	.word {
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: var(--space-2);
	}

	.word p {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.kicker {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
		font-weight: var(--weight-bold);
	}

	.card {
		display: flex;
		flex: 1;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: var(--space-2);
		padding-block: var(--space-4);
		text-align: center;
	}

	.reading {
		color: var(--reading-accent);
		font-size: var(--font-size-l);
		font-weight: var(--weight-strong);
	}

	.form {
		font-family: var(--font-hanzi);
		font-size: calc(2 * var(--font-size-xxl));
		line-height: 1;
	}

	.gloss {
		font-size: var(--font-size-l);
		font-weight: var(--weight-strong);
	}

	.origin {
		width: 100%;
		max-width: 32rem;
		align-self: center;
	}

	.origin:empty {
		display: none;
	}
</style>
