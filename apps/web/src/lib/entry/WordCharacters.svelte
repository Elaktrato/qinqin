<script lang="ts">
	// A word's characters on the entry page: each links to its entry, with its reading, gloss and meta.
	import type { Entry } from '#lib/api/types.ts';
	import { t } from '#lib/i18n/index.ts';
	import { glossLang, readingLang, studyLang } from '#lib/i18n/lang.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import { characterMeta } from './characterMeta';

	let { characters, language }: { characters: NonNullable<Entry['characters']>; language: string } = $props();
	const roman = useRomanisation();
</script>

<section class="section chars-of-word" aria-labelledby="chars-of-word-heading">
	<SectionHeading id="chars-of-word-heading" text={t('entry.page.characters')} />
	<ul class="char-list">
		{#each characters as c (c.id)}
			<li>
				<a class="char" href={`/entry/${c.id}`}>
					<span class="glyph" lang={studyLang(language)}>{c.written}</span>
					<span class="char-meta">
						{#if c.reading && roman.shows(c.reading.type)}<span
								class="reading"
								lang={readingLang(c.reading.type, language)}
							>
								{c.reading.value}
							</span>{/if}
						{#if c.gloss}<span class="gloss" lang={glossLang(undefined)}>
								{c.gloss}
							</span>{/if}
						{#if characterMeta(c)}<small>{characterMeta(c)}</small>{/if}
					</span>
				</a>
			</li>
		{/each}
	</ul>
</section>

<style>
	.char-list {
		margin: 0;
		padding: 0;
		list-style: none;
		display: grid;
		gap: var(--space-1);
	}

	.char-list a {
		color: var(--text);
		text-decoration: none;
		box-shadow: inset 0 -1px 0 var(--line);
	}

	.char-list a.char {
		display: flex;
		gap: var(--space-2);
		align-items: baseline;
		box-shadow: none;
	}

	.char-list .glyph {
		font-size: 2rem;
		line-height: 1;
	}

	.char-meta {
		display: grid;
		gap: 2px;
		font-size: var(--font-size-label);
	}

	.char-meta .reading {
		color: var(--reading-accent);
		font-weight: var(--weight-medium);
	}

	.char-meta small {
		color: var(--readable-muted);
	}
</style>
