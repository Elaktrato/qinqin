<script lang="ts">
	// The word list: one line per word with its reading (through the romanisation setting, record 0004) and meaning.
	// A blank column keeps its ruled lines, so the sheet works as a test on paper: write the meaning from the word, or the
	// word from the meaning.
	import { t } from '#lib/i18n/index.ts';
	import { studyLang, wordReadingLang } from '#lib/i18n/lang.ts';
	import type { RomanisationView } from '#lib/languages/useRomanisation.ts';
	import type { WordBlank, WordLine } from './printSheet';

	let {
		lines,
		blank,
		language,
		roman
	}: {
		lines: readonly WordLine[];
		blank: WordBlank;
		language: string;
		roman: RomanisationView;
	} = $props();

	const showReading = $derived(
		blank !== 'word' && lines.some((line) => line.reading !== null && roman.text(line.reading, language) !== '')
	);
</script>

<table class="words">
	<thead>
		<tr>
			<th scope="col" class="n"><span class="visually-hidden">#</span></th>
			<th scope="col">{t('flashcards.print.colWord')}</th>
			{#if showReading}<th scope="col">{t('flashcards.print.colReading')}</th>{/if}
			<th scope="col">{t('flashcards.print.colMeaning')}</th>
		</tr>
	</thead>
	<tbody>
		{#each lines as line, i (i)}
			<tr>
				<td class="n">{i + 1}</td>
				<td class="word" lang={blank === 'word' ? undefined : studyLang(language)}>
					{blank === 'word' ? '' : line.written}
				</td>
				{#if showReading}
					<td class="reading" lang={wordReadingLang(language)}>{roman.text(line.reading, language)}</td>
				{/if}
				<td class="meaning">{blank === 'meaning' ? '' : line.meaning}</td>
			</tr>
		{/each}
	</tbody>
</table>

<style>
	.words {
		inline-size: 100%;
		border-collapse: collapse;
		font-size: var(--font-size-s);
	}
	th {
		text-align: start;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
		padding: var(--space-1) var(--space-2);
		border-bottom: 1px solid var(--line);
	}
	td {
		padding: var(--space-2);
		border-bottom: 1px solid var(--hair);
		vertical-align: top;
		block-size: 1.6em;
		overflow-wrap: anywhere;
	}
	tr {
		break-inside: avoid;
		page-break-inside: avoid;
	}
	.n {
		inline-size: 2.5em;
		color: var(--readable-muted);
		font-size: var(--font-size-xs);
		text-align: end;
	}
	.word {
		font-size: var(--font-size-m);
		inline-size: 25%;
	}
	.reading {
		inline-size: 20%;
		color: var(--readable-muted);
	}
	@media print {
		th,
		.n,
		.reading {
			color: inherit;
		}
		th,
		td {
			border-color: GrayText;
		}
	}
</style>
