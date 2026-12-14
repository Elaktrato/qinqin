<script lang="ts">
	// A page of a note lesson (explanations of the start section): the note's title, the page's text in the interface
	// language (paragraphs split by a blank line) and its examples in the course's language, each with its reading
	// (through the learner's romanisation setting), its bopomofo, its translation and a button to hear it. The course's
	// Chinese is shown in the learner's script unless the page compares the scripts (`asWritten`).
	import PlayButton from '#lib/components/PlayButton.svelte';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { readingLang, studyLang } from '#lib/i18n/lang.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import type { CoursePage, CourseTitle } from '#lib/api/courses.ts';
	import { scriptVariant, type Convert } from './courseScript';
	import { readingTag, uiText } from './uiText';

	let {
		title,
		page,
		n,
		of,
		language,
		deviceVoice,
		convert,
		heading = $bindable(null)
	}: {
		title: CourseTitle;
		page: CoursePage;
		n: number;
		of: number;
		language: string;
		deviceVoice: boolean;
		convert: Convert;
		heading?: HTMLElement | null;
	} = $props();

	const roman = useRomanisation();
	const ui = getLanguage();
	// Examples in the learner's script carry its tag; a page that compares the scripts keeps the simplified one.
	const lang = $derived(
		studyLang(language, { variant: page.asWritten ? undefined : scriptVariant(convert) }) ?? language
	);
	const shown = (text: string) => (page.asWritten ? text : convert(text));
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
				{@const reading = roman.text(e.reading, language)}
				{@const bopomofo = roman.text(e.bopomofo, language)}
				<li>
					<div class="line">
						<span class="text" {lang}>{shown(e.text)}</span>
						<PlayButton
							clips={[]}
							speakText={e.text}
							lang={language}
							{deviceVoice}
							label={t('courses.page.play')}
						/>
					</div>
					{#if reading}<span class="reading" lang={readingTag(reading, language)}>{reading}</span>{/if}
					{#if bopomofo}<span class="reading" lang={readingLang('bopomofo', language)}>{bopomofo}</span>{/if}
					<span class="translation">{uiText(e.translation, ui, shown)}</span>
				</li>
			{/each}
		</ul>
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
