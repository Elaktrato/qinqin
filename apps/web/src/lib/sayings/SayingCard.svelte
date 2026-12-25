<script lang="ts">
	// One saying or idiom (docs/contracts/sayings/): the saying in the studied language with its reading, its kind
	// (and a Rude tag), what it says word for word (the literal meaning, else a chengyu's or yojijukugo's characters
	// with their meanings), its meanings, its examples with their translations and, folded, where it comes from.
	// The reading follows the romanisation setting (useRomanisation). With a dictionary entry it links the entry and offers Add to deck (the entry page's AddToStudy).
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import AddToStudy from '#lib/entry/AddToStudy.svelte';
	import { Tag } from '#lib/ui/index.ts';
	import { KIND_LABELS, type Saying } from './sayings';

	let {
		saying,
		language,
		compact = false
	}: {
		saying: Saying;
		/** The study language: the saying's and the examples' lang attribute. */
		language: string;
		/** On an entry page: no examples, no origin and no add button, to keep the section short. */
		compact?: boolean;
	} = $props();

	const roman = useRomanisation();
	const lang = $derived(studyLang(language));
	// The reading as the workspace's romanisation setting allows (#284): pinyin can be hidden, kana shows.
	const reading = $derived(roman.text(saying.reading, language));
	const charsShown = $derived(saying.literal === '' && saying.characters.some((c) => c.gloss !== ''));
</script>

<article class="saying" data-testid="saying">
	<header>
		<p class="text">
			{#if saying.entryId !== null}<a href={`/entry/${saying.entryId}`} {lang}>{saying.text}</a>{:else}<span
					{lang}
				>
					{saying.text}
				</span>{/if}
			{#if reading !== ''}<span class="reading" {lang}>{reading}</span>{/if}
		</p>
		<span class="tags">
			<Tag>{t(KIND_LABELS[saying.kind])}</Tag>
			{#if saying.rude}<Tag>{t('search.sayings.rude')}</Tag>{/if}
		</span>
	</header>
	{#if saying.variants.length > 0 && !compact}
		<p class="variants">{t('search.sayings.variants')} <span {lang}>{saying.variants.join(' · ')}</span></p>
	{/if}
	{#if saying.literal !== ''}
		<p class="literal">{t('search.sayings.literal', { text: saying.literal })}</p>
	{:else if charsShown}
		<ul class="chars" aria-label={t('search.sayings.characters')}>
			{#each saying.characters as c (c.char)}
				<li>
					{#if c.entryId !== null}<a href={`/entry/${c.entryId}`} {lang}>{c.char}</a>{:else}<span {lang}>
							{c.char}
						</span>{/if}
					<span class="gloss">{c.gloss === '' ? '—' : c.gloss}</span>
				</li>
			{/each}
		</ul>
	{/if}
	{#if saying.meanings.length === 1}
		<p class="meaning">{saying.meanings[0]}</p>
	{:else}
		<ol class="meanings">
			{#each saying.meanings as m, i (i)}<li>{m}</li>{/each}
		</ol>
	{/if}
	{#if !compact}
		{#each saying.examples as ex, i (i)}
			<blockquote class="example">
				<p {lang}>{ex.text}</p>
				{#if ex.translation !== ''}<p class="translation">{ex.translation}</p>{/if}
			</blockquote>
		{/each}
		{#if saying.origin !== ''}
			<details class="origin">
				<summary>{t('search.sayings.origin')}</summary>
				<p>{saying.origin}</p>
			</details>
		{/if}
		{#if saying.entryId !== null}
			<div class="add"><AddToStudy entryId={saying.entryId} written={saying.text} /></div>
		{/if}
	{/if}
</article>

<style>
	.saying {
		padding: var(--space-3) 0;
		border-bottom: 1px solid var(--line);
	}

	header {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: baseline;
		justify-content: space-between;
	}

	.text {
		display: flex;
		flex-wrap: wrap;
		gap: 0 var(--space-2);
		align-items: baseline;
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: 700;
		overflow-wrap: anywhere;
	}

	.reading {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		font-weight: 400;
	}

	.tags {
		display: flex;
		gap: var(--space-1);
	}

	a {
		color: var(--text);
		text-decoration: none;
		box-shadow: inset 0 -1px 0 var(--line);
	}

	.variants,
	.literal {
		margin: var(--space-1) 0 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.literal {
		font-style: italic;
	}

	.chars {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-3);
		margin: var(--space-2) 0 0;
		padding: 0;
		list-style: none;
		font-size: var(--font-size-s);
	}

	.chars li {
		display: flex;
		gap: var(--space-1);
		align-items: baseline;
	}

	.chars a,
	.chars span[lang] {
		font-size: var(--font-size-m);
	}

	.gloss {
		color: var(--readable-muted);
	}

	.meaning,
	.meanings {
		margin: var(--space-2) 0 0;
	}

	.meanings {
		padding-inline-start: var(--space-4);
	}

	.example {
		margin: var(--space-2) 0 0;
		padding-inline-start: var(--space-3);
		border-inline-start: 1px solid var(--line);
	}

	.example p {
		margin: 0;
	}

	.translation {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.origin {
		margin-top: var(--space-2);
		font-size: var(--font-size-s);
	}

	.origin summary {
		color: var(--readable-muted);
		cursor: pointer;
	}

	.origin p {
		margin: var(--space-1) 0 0;
	}

	.add {
		margin-top: var(--space-2);
	}
</style>
