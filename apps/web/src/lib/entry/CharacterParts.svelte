<script lang="ts">
	// A character's board sections (#361): its parts tree (two levels) and the words that start with it (a Korean
	// Hanja's: the words written with it, #209 K9).
	import type { SearchHit } from '#lib/api/types.ts';
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { readingLang, studyLang } from '#lib/i18n/lang.ts';
	import { isBracketReading, isInWordReading, profileOf, soundsAsWritten } from '#lib/languages/profiles.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { rowGloss } from '#lib/search/rowText.ts';
	import PartsTree from '#lib/ui/PartsTree.svelte';
	import type { TreePart } from '#lib/ui/partsTree.ts';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import WordRow from '#lib/ui/WordRow.svelte';
	import { hiddenDictionaries } from '#lib/workspace/dictionaryVisibility.ts';

	let {
		written,
		kind,
		language,
		tree,
		words
	}: {
		written: string;
		kind: string;
		language: string;
		tree: TreePart[];
		words: SearchHit[];
	} = $props();
	const session = useSession();
	const roman = useRomanisation();
	// The rows' meanings: the workspace's hidden dictionaries left out, the person's order derived once for all rows.
	const hidden = $derived(hiddenDictionaries(session.workspaces.current));
	const glossOrder = $derived(session.dictionaries.prefs(session.workspaces.current).order);
	// A row's reading as the search page shows it: a pronunciation in brackets, and only where it differs from the
	// spelling (학생 [학쌩], 학교 [학꾜], 나무 without one).
	function readingOf(hit: SearchHit): { value: string; lang?: string } | null {
		const r = roman
			.shown(hit.readings)
			.filter((x) => !isInWordReading(x.type) && !soundsAsWritten(x, hit.written))[0];
		if (!r) return null;
		return { value: isBracketReading(r.type) ? `[${r.value}]` : r.value, lang: readingLang(r.type, hit.language) };
	}
</script>

{#if kind === 'character' && tree.length > 0}
	<section class="section" aria-labelledby="parts-heading">
		<SectionHeading id="parts-heading" text={t('entry.parts.title')} />
		<PartsTree
			root={written}
			label={t('entry.parts.label', { char: written })}
			parts={tree}
			lang={studyLang(language)}
		/>
	</section>
{/if}
{#if words.length > 0}
	<section class="section" aria-labelledby="words-with-heading">
		<SectionHeading id="words-with-heading" text={t('entry.wordsWith.title')} />
		<ul
			class="words-with"
			aria-label={t(profileOf(language).hanja ? 'entry.wordsWith.hanjaLabel' : 'entry.wordsWith.label', {
				char: written
			})}
		>
			{#each words as hit (hit.id)}
				{@const reading = readingOf(hit)}
				{@const gloss = rowGloss(hit, hidden, glossOrder, session.dictionaries)}
				<li>
					<WordRow
						word={hit.written}
						lang={studyLang(hit.language)}
						href={`/entry/${hit.id}`}
						reading={reading?.value}
						readingLang={reading?.lang}
						gloss={gloss.text}
						glossLang={gloss.lang}
					/>
				</li>
			{/each}
		</ul>
	</section>
{/if}
