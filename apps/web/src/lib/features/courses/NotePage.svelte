<script lang="ts">
	// A page of a note lesson (explanations of the start section): the note's title, the page's text in the interface
	// language (paragraphs split by a blank line) and its examples in the course's language, each with its reading
	// (through the learner's romanisation setting; Russian stress drawn in the word, #725), its bopomofo, its translation and a button to hear it. The course's
	// Chinese is shown in the learner's script unless the page compares the scripts (`asWritten`). A note's last page
	// says when its checks to hear are left out for want of a voice, and where to get one (#570).
	import PlayButton from '#lib/components/PlayButton.svelte';
	import StressedText from '#lib/components/StressedText.svelte';
	import { hasInWordReadings } from '#lib/languages/profiles.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { readingLang, studyLang } from '#lib/i18n/lang.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { settingsHref } from '#lib/settings/tabs.ts';
	import { Button } from '#lib/ui/index.ts';
	import type { Step } from './flow';
	import { scriptVariant, type Convert } from './courseScript';
	import { pinyinOf, taiwanFirst, voiceLangOf } from './taiwan';
	import { readingTag, uiText, uiTranslation } from './uiText';

	let {
		step,
		language,
		deviceVoice,
		convert,
		heading = $bindable(null)
	}: {
		step: Extract<Step, { kind: 'page' }>;
		language: string;
		deviceVoice: boolean;
		convert: Convert;
		heading?: HTMLElement | null;
	} = $props();

	const { title, page, n, of } = $derived(step);
	const roman = useRomanisation();
	const ui = getLanguage();
	// Examples in the learner's script carry its tag; a page that compares the scripts keeps the simplified one.
	const lang = $derived(
		studyLang(language, { variant: page.asWritten ? undefined : scriptVariant(convert) }) ?? language
	);
	const shown = (text: string) => (page.asWritten ? text : convert(text));
	// A Taiwan learner sees each line's Taiwan reading and hears a Taiwan voice (#567, #568).
	const taiwan = $derived(taiwanFirst(language, scriptVariant(convert), roman.prefs));
	// A language that writes its reading in the word (Russian stress, #725): the example's reading is its text with
	// stress marks, drawn over the text rather than as a line of its own.
	const inWord = $derived(hasInWordReadings(language));
	// The body in the learner's script unless the page compares the scripts (Japanese text stays as written).
	const paragraphs = $derived(
		uiText(page.body, ui, shown)
			.split(/\n\s*\n/)
			.map((p) => p.trim())
			.filter((p) => p !== '')
	);
</script>

<article class="note-page">
	<h2 tabindex="-1" bind:this={heading}>{uiText(title, ui, convert)}</h2>
	{#if of > 1}<p class="count">{t('courses.page.count', { n, of })}</p>{/if}
	{#each paragraphs as p, i (i)}<p class="body">{p}</p>{/each}
	{#if page.examples.length > 0}
		<ul class="examples">
			{#each page.examples as e, i (i)}
				{@const reading = inWord ? '' : roman.text(pinyinOf(e, taiwan), language)}
				{@const bopomofo = roman.text(e.bopomofo, language)}
				<li>
					<div class="line">
						<span class="text" {lang}>
							{#if inWord}<StressedText text={e.text} stressed={e.reading} />{:else}{shown(e.text)}{/if}
						</span>
						<PlayButton
							clips={[]}
							speakText={e.text}
							lang={voiceLangOf(language, taiwan)}
							reading={taiwan && e.taiwan ? e.taiwan : undefined}
							{deviceVoice}
							label={t('courses.page.play')}
						/>
					</div>
					{#if reading}<span class="reading" lang={readingTag(reading, language)}>{reading}</span>{/if}
					{#if bopomofo}<span class="reading" lang={readingLang('bopomofo', language)}>{bopomofo}</span>{/if}
					{#if uiTranslation(e.translation, ui, shown) !== null}<span class="translation">
							{uiTranslation(e.translation, ui, shown)}
						</span>{/if}
				</li>
			{/each}
		</ul>
	{/if}
	{#if step.skipped}
		<p class="skipped" data-testid="note-checks-skipped">
			{t('courses.page.checksSkipped', { count: step.skipped, n: step.skipped })}
			<Button variant="plain" href={settingsHref('sound')}>{t('settings.screens.sound')}</Button>
		</p>
	{/if}
</article>

<style>
	.note-page {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	h2 {
		margin: 0;
		font-size: var(--font-size-l);
	}

	h2:focus {
		outline: none;
	}

	p {
		margin: 0;
		overflow-wrap: anywhere;
		white-space: pre-line;
	}

	.count,
	.translation {
		color: var(--readable-muted);
	}

	.count {
		font-size: var(--font-size-label);
	}

	.skipped {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}

	.examples {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.examples li {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		padding: var(--space-2) var(--space-3);
		border: 1px solid var(--hair);
		border-radius: var(--radius);
		background: var(--panel);
	}

	.line {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
	}

	.text {
		font-size: var(--font-size-xl);
	}

	.reading {
		color: var(--readable-muted);
	}
</style>
