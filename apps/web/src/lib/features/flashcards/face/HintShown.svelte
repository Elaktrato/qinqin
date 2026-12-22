<script lang="ts">
	// The hints on view for the card (#215), in the fixed order: the readings — a table, one row per reading system
	// with its label, as on the card backs (#486, ReadingTable) — and the picture (#212/#216). One place draws every hint kind, so
	// Starter mode (#214) and every card kind show a hint the same way.
	import EntryPicture from '#lib/aids/EntryPicture.svelte';
	import ReadingTable from '../cards/ReadingTable.svelte';
	import { t } from '#lib/i18n/index.ts';
	import type { Entry } from '#lib/api/types.ts';
	import { useCardHints } from './cardHints.svelte';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { useIpaCards } from '#lib/languages/useIpaCards.ts';

	import { studyLang } from '#lib/i18n/lang.ts';

	let { entry }: { entry: Pick<Entry, 'readings' | 'language'> & Partial<Pick<Entry, 'id' | 'written'>> } = $props();
	const hints = useCardHints();
	// Hidden romanisation (#284): the reading hint is the readings the learner sees; the hidden ones are the
	// romanisation hint, the last step, shown only when asked for.
	const roman = useRomanisation();
	// A Portuguese word's IPA is never a hint (#745, ipaCards.ts): the card shows it with the answer.
	const ipa = useIpaCards();
	const frontReadings = $derived(ipa.on(entry.readings, entry.language, 'front'));
	const shown = $derived(roman.shown(frontReadings));
	const hidden = $derived(roman.hidden(frontReadings));
	// The words around {written} in the hint's label ("Written form: {written}", 「表記：{written}」).
	const MARK = '\u0001';
	const writtenLabel = $derived.by(() => {
		const text = t('flashcards.hint.written', { written: MARK });
		const at = text.indexOf(MARK);
		return at < 0 ? [`${text} `, ''] : [text.slice(0, at), text.slice(at + MARK.length)];
	});
</script>

{#each hints.visible as kind (kind)}
	{#if kind === 'picture' && entry.id !== undefined}
		<span data-hint="picture"><EntryPicture entryId={entry.id} size={7} /></span>
	{/if}
	{#if kind === 'reading' && shown.length > 0}
		<div class="hint-readings" data-hint="reading">
			<ReadingTable readings={shown} language={entry.language} label={t('flashcards.card.readings')} compact />
		</div>
	{/if}
	{#if kind === 'written' && entry.written}
		<!-- The listening card's written form (#135): the word as it is written, asked for as a hint. -->
		<!-- The label (with the interface's own colon) is read in the interface language; only the word is study text. -->
		<p class="hint-written" data-hint="written">
			<span class="visually-hidden">{writtenLabel[0]}</span><span lang={studyLang(entry.language)}>
				{entry.written}
			</span><span class="visually-hidden">{writtenLabel[1]}</span>
		</p>
	{/if}
	{#if kind === 'romanisation' && hidden.length > 0}
		<div class="hint-readings" data-hint="romanisation">
			<ReadingTable
				readings={hidden}
				language={entry.language}
				label={t('flashcards.card.romanisation')}
				reveal
				compact
			/>
		</div>
	{/if}
{/each}

<style>
	.hint-written {
		margin: 0;
		font-family: var(--font-hanzi);
		font-size: var(--font-size-xl);
		text-align: center;
	}
	.hint-readings {
		display: flex;
		justify-content: center;
		color: var(--reading-accent);
	}
</style>
