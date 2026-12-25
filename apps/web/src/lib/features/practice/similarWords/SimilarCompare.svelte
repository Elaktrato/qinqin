<script lang="ts">
	// A group of words with a similar meaning side by side (drill id `similar-words`, and the entry page's "Similar
	// words"): each word with its reading (pinyin through the romanisation settings, kana always) and gloss, the note on
	// when to use which, and one example sentence per word with the word filled in. The texts follow the interface
	// language where the data has it, else English. On the entry page the words link to their search and the entry's own
	// word is marked; in the drill they are plain text (the answer is already given).
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { readingLang, studyLang } from '#lib/i18n/lang.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { primaryLanguage } from '#lib/languages/primary.ts';
	import { pick, type SimilarGroup, type SimilarWord } from './data';
	import { sentenceOf, wordIn } from './items';

	let {
		group,
		language,
		current = null,
		links = false
	}: {
		group: SimilarGroup;
		/** The workspace (or entry) language: the script the words are written in. */
		language: string;
		/** The entry's word (its `text`), marked; none in the drill. */
		current?: string | null;
		/** Whether the words link to their search (the entry page). */
		links?: boolean;
	} = $props();

	const roman = useRomanisation();
	const ui = $derived(getLanguage());
	const lang = $derived(studyLang(language) ?? language);

	/** The reading shown beside a word: kana for Japanese, pinyin where the settings show it, else none. */
	function readingOf(w: SimilarWord): { text: string; lang: string } | null {
		if (w.reading === undefined) return null;
		const primary = primaryLanguage(language);
		if (primary === 'zh')
			return roman.shows('pinyin') ? { text: w.reading, lang: readingLang('pinyin', 'zh') ?? 'zh-Latn' } : null;
		return { text: w.reading, lang };
	}

	/** The first example each word fills, so every word has one sentence. */
	const examples = $derived(
		group.words
			.map((w) => group.examples.findIndex((e) => e.word === w.text))
			.filter((i) => i >= 0)
			.map((i) => ({ i, s: sentenceOf(group, i, language), meaning: pick(group.examples[i].meaning, ui) }))
	);
</script>

<div class="compare">
	<ul class="words">
		{#each group.words as w (w.text)}
			{@const reading = readingOf(w)}
			<li class:current={current === w.text}>
				{#if links && current !== w.text}
					<a class="word" href={`/search?q=${encodeURIComponent(wordIn(w, language))}`} {lang}>
						{wordIn(w, language)}
					</a>
				{:else}
					<span class="word" {lang}>{wordIn(w, language)}</span>
				{/if}
				{#if reading !== null}<span class="reading" lang={reading.lang}>{reading.text}</span>{/if}
				<span class="gloss">{pick(w.gloss, ui)}</span>
			</li>
		{/each}
	</ul>
	<p class="note">{pick(group.note, ui)}</p>
	<p class="hint">{t('practice.similarWords.examples')}</p>
	<ul class="examples">
		{#each examples as e (e.i)}
			<li>
				<span {lang}>{e.s.before}<mark>{e.s.fill}</mark>{e.s.after}</span>
				{#if e.meaning !== ''}<span class="meaning">{e.meaning}</span>{/if}
			</li>
		{/each}
	</ul>
</div>

<style>
	.compare {
		display: grid;
		gap: var(--space-2);
	}
	ul {
		display: grid;
		gap: var(--space-1);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.words li {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: var(--space-2);
	}
	.word {
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
		color: var(--text);
	}
	a.word {
		text-decoration: none;
		box-shadow: inset 0 -1px 0 var(--line);
	}
	.current .word {
		font-weight: var(--weight-strong);
	}
	.reading,
	.meaning,
	.hint {
		color: var(--readable-muted);
	}
	.note,
	.hint {
		margin: 0;
	}
	.examples li {
		display: grid;
	}
	mark {
		background: none;
		color: inherit;
		font-weight: var(--weight-strong);
		box-shadow: inset 0 -2px 0 var(--line);
	}
</style>
