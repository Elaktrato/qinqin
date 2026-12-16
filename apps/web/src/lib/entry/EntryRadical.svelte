<script lang="ts">
	// The entry page's radical sections: the entry's radical (with find by radical) and the characters under it.
	import type { Entry, EntryBase } from '#lib/api/types.ts';
	import ReadingText from '#lib/components/ReadingText.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { entryRadicalLinks } from '#lib/radicals/selection.ts';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';

	let {
		entry,
		radicalWritten,
		chars
	}: {
		entry: Pick<Entry, 'written' | 'kind' | 'language' | 'radicalId'>;
		/** The radical's written form, once fetched; empty shows the id instead. */
		radicalWritten: string;
		/** The characters under the entry. */
		chars: EntryBase[];
	} = $props();
	const roman = useRomanisation();
	const lookupLinks = $derived(entryRadicalLinks(entry.written, entry.kind, radicalWritten));
</script>

{#if entry.radicalId !== null}
	<section class="section" aria-labelledby="radical-heading">
		<SectionHeading id="radical-heading" text={t('entry.page.radical')} />
		<p>
			<a href={`/entry/${entry.radicalId}`}>
				{radicalWritten || t('entry.page.radicalFallback', { number: `#${entry.radicalId}` })}
			</a>
			{#if lookupLinks.withRadical}· <a href={lookupLinks.withRadical}>
					{t('entry.page.withRadical')}
				</a>{/if}
		</p>
	</section>
{/if}
{#if chars.length > 0}
	<section class="section" aria-labelledby="chars-heading">
		<SectionHeading id="chars-heading" text={t('entry.page.underRadical')} />
		{#if lookupLinks.browse}<p class="browse">
				<a href={lookupLinks.browse}>{t('entry.page.browseStrokes')}</a>
			</p>{/if}
		<ul class="plain-list">
			{#each chars as char (char.id)}
				{@const charReading = roman.shown(char.readings)[0]}
				<li>
					<a href={`/entry/${char.id}`} lang={studyLang(entry.language)}>
						{char.written}
					</a>
					{#if charReading}<span class="reading">
							<ReadingText type={charReading.type} value={charReading.value} language={entry.language} />
						</span>{/if}
				</li>
			{/each}
		</ul>
	</section>
{/if}

<style>
	.plain-list {
		margin: 0;
		padding: 0;
		list-style: none;
		display: grid;
		gap: var(--space-1);
	}

	.plain-list li {
		display: flex;
		align-items: baseline;
		gap: var(--space-1);
	}

	.plain-list a,
	.section > p a {
		color: var(--text);
		text-decoration: none;
		box-shadow: inset 0 -1px 0 var(--line);
	}
</style>
