// What the Dictionary page (routes/search) works out besides the results: the tab labels, the tone choice of a syllable,
// the announcement of a finished search, the line under a capped list and the row a list key moves to.
import { markedSyllable } from '#lib/exercises/tones.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';
import type { DictionaryTab, DictionaryView, QueryShape } from './dictionaryView';

const TAB_LABEL: Record<DictionaryTab, MessageKey> = {
	all: 'search.tabs.all',
	words: 'search.tabs.words',
	characters: 'search.tabs.characters',
	notes: 'search.tabs.notes'
};

/** The label of a Dictionary page tab. */
export function tabLabel(tab: DictionaryTab): string {
	return t(TAB_LABEL[tab]);
}

/** The tone choice of a syllable: All, then each tone the results have, written with its mark (gū, gú, …). */
export function toneChoices(view: DictionaryView, shape: QueryShape): { value: string; label: string }[] {
	if (view.mode !== 'syllable') return [];
	const plain = shape.kind === 'syllable' ? shape.syllables[0].plain : '';
	return [
		{ value: '0', label: t('search.tone.all') },
		...view.tones.map((tone) => ({
			value: String(tone),
			label: tone === 5 ? t('search.tone.neutral') : markedSyllable(plain, tone)
		}))
	];
}

/** What a screen reader hears once a search has its results: none while loading, on an error or in Notes. */
export function resultsAnnouncement(state: {
	loading: boolean;
	error: string;
	searched: boolean;
	tab: DictionaryTab;
	count: number;
	query: string;
}): string {
	if (state.loading || state.error || !state.searched || state.tab === 'notes') return '';
	if (state.count === 0) return t('search.noResults', { query: state.query });
	return t('search.resultsAnnounce', { count: state.count, query: state.query });
}

/**
 * The row a list key moves to from row `index` of `count`: Home and End to the ends, the arrows one step (stopping at
 * the ends); null for any other key.
 */
export function rowStep(key: string, index: number, count: number): number | null {
	if (key === 'Home') return 0;
	if (key === 'End') return count - 1;
	if (key === 'ArrowDown') return Math.min(index + 1, count - 1);
	if (key === 'ArrowUp') return Math.max(index - 1, 0);
	return null;
}

/**
 * cappedNote names the line under a capped result list: a pinyin query keeps only the results with its reading, so
 * over fewer rows than came back it says only those were checked, not "the first 50 are shown".
 */
export function cappedNote(view: DictionaryView, hitCount: number): 'search.capped' | 'search.cappedReading' {
	const reading = view.mode === 'syllable' || view.mode === 'pinyin';
	return reading && view.words.length + view.characters.length < hitCount ? 'search.cappedReading' : 'search.capped';
}
