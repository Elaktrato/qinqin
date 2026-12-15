<script lang="ts">
	// The readings in the entry's header as a small table (owner request 2026-12-08): one row per reading type, its
	// label once in the row header ("On", "Kun", "Pinyin", "Kana"), then every value of that type in reading order,
	// joined by the list separator of the reading's script ("む.れる、む.れ", "xíng, háng"). A table rather than a
	// description list: each value cell is announced with its row header while moving through the table, and the
	// study cards' ReadingTable reads the same way. Built here rather than shared with ReadingTable, which has no
	// play buttons, is centred and joins with " | ".
	// Each value is one unit with its play button: a long row wraps between values, never inside a reading (unless
	// one reading alone is wider than the line, then at its spaces).
	import ToneText from '#lib/aids/ToneText.svelte';
	import { readingLang } from '#lib/i18n/lang.ts';
	import { readingLabel } from '#lib/languages/format.ts';
	import type { Reading } from '#lib/api/types.ts';
	import type { AudioClip } from '#lib/api/audio.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import PlayButton from '#lib/components/PlayButton.svelte';

	let {
		readings,
		audioFor,
		lang = '',
		deviceVoice = false,
		word = '',
		language = ''
	}: {
		readings: Reading[];
		/**
		 * Syllable clips of a pinyin reading, aligned with the readings the API
		 * resolved; null when it has none. Without it no play button shows.
		 */
		audioFor?: (reading: Reading, index: number) => AudioClip[] | null;
		lang?: string;
		deviceVoice?: boolean;
		/** The headword, for the play buttons' accessible names. */
		word?: string;
		/** The entry's language: the readings' `lang` (lib/i18n/lang.ts). */
		language?: string;
	} = $props();

	// The spoken romanisation carries the reading accent; the phonetic
	// scripts (zhuyin, kana, on/kun) stay muted.
	const isRomanised = (type: string): boolean => type === 'pinyin' || type === 'romaji' || type === 'bopomofo';
	// Readings in a CJK script are listed with 、 (Japanese and Chinese), romanised ones with a comma.
	const separator = (readingLanguage: string | undefined): string =>
		readingLanguage && /^(ja|zh)\b/.test(readingLanguage) && !/-Latn\b/.test(readingLanguage) ? '、' : ', ';

	// The API orders readings, but ord is the contract: sort a copy so a
	// badly ordered pack still displays predictably.
	const sorted = $derived([...readings].sort((a, b) => a.ord - b.ord));
	// Hidden romanisation (#284): a hidden type has no row (the headword's own play button keeps the sound); the
	// index stays the sorted one the audio is aligned with.
	const roman = useRomanisation();
	const rows = $derived.by(() => {
		const byType = new Map<string, { reading: Reading; index: number }[]>();
		sorted.forEach((reading, index) => {
			if (!roman.shows(reading.type)) return;
			const key = reading.type.trim().toLowerCase();
			const values = byType.get(key);
			if (values === undefined) byType.set(key, [{ reading, index }]);
			else values.push({ reading, index });
		});
		return [...byType].map(([type, values]) => {
			const valueLang = readingLang(type, language);
			return { type, label: readingLabel(type), lang: valueLang, separator: separator(valueLang), values };
		});
	});
</script>

{#if rows.length > 0}
	<!-- No section heading: the readings sit in the entry's header (#104). -->
	<table class="readings" aria-label={t('entry.readings.title')}>
		<tbody>
			{#each rows as row (row.type)}
				<tr data-type={row.type}>
					{#if row.label !== null}<th scope="row">{row.label}</th>{/if}
					<td colspan={row.label === null ? 2 : undefined}>
						{#each row.values as { reading, index }, i (`${reading.ord}:${index}`)}<span class="value">
								<span class="reading" class:romanised={isRomanised(row.type)} lang={row.lang}>
									<ToneText type={row.type} value={reading.value} />
								</span>{#if audioFor && row.type === 'pinyin'}<PlayButton
										clips={audioFor(reading, index) ?? []}
										{lang}
										{deviceVoice}
										label={word ? `${word} (${reading.value})` : reading.value}
									/>{/if}
							</span>{#if i < row.values.length - 1}<span class="sep" lang={row.lang}>
									{row.separator}
								</span>{/if}{/each}
					</td>
				</tr>
			{/each}
		</tbody>
	</table>
{/if}

<style>
	.readings {
		border-collapse: collapse;
		margin: 0;
	}

	th,
	td {
		padding: 0;
		vertical-align: baseline;
		text-align: start;
	}

	th {
		padding-inline-end: var(--space-3);
		color: var(--readable-muted);
		font-size: var(--font-size-label);
		font-weight: var(--weight-regular);
		white-space: nowrap;
	}

	tr + tr > * {
		padding-top: var(--space-1);
	}

	td {
		font-size: 1.0625rem;
		color: var(--readable-muted);
	}

	/* One value and its play button: an atomic box, so a row wraps between values. Wider than the line on its own,
	   it takes the line and wraps at the reading's spaces. */
	.value {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		max-width: 100%;
	}

	.romanised {
		color: var(--reading-accent);
		font-weight: var(--weight-medium);
	}

	.sep {
		white-space: pre-wrap;
	}
</style>
