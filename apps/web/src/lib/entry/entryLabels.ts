// The entry page's labels (EntryView): the tag chips under the word and the word beside a Chinese variant.
import type { Entry, EntryBase } from '#lib/api/types.ts';
import { formatNumber } from '#lib/i18n/format.ts';
import { t } from '#lib/i18n/index.ts';
import { profileOf } from '#lib/languages/profiles.ts';
import type { TagItem } from '#lib/ui/tags.ts';
import { badgeScheme } from './badgeText';
import { dictionaryLevel, type KoreanLevel } from './koreanFacts';
import { variantLabel } from './variant';

const LEVEL: Record<KoreanLevel, () => string> = {
	beginner: () => t('entry.korean.level.beginner'),
	intermediate: () => t('entry.korean.level.intermediate'),
	advanced: () => t('entry.korean.level.advanced')
};

/** The chips: the entry's levels, its frequency rank when known, word or character, and the decks holding it. */
export function entryTags(entry: Entry, rank: number | null, inDecks: number): TagItem[] {
	const out: TagItem[] = entry.badges.map((b) => ({
		kind: 'level',
		label: `${badgeScheme(b.schemeName)} ${b.levelName}${b.derived ? ` · ${t('entry.badges.derived')}` : ''}`
	}));
	// A Korean word's level in the Basic Korean Dictionary itself (plan K8), not TOPIK's: only while no levels pack
	// (ko-levels, from the same dictionary) gives it a level badge of its own.
	const krdict = profileOf(entry.language).code === 'ko' && out.length === 0 ? dictionaryLevel(entry.attrs) : null;
	if (krdict !== null) out.push({ kind: 'level', label: t('entry.korean.levelBadge', { level: LEVEL[krdict]() }) });
	if (rank !== null) out.push({ kind: 'frequency', label: t('entry.chips.frequency', { rank: formatNumber(rank) }) });
	out.push({ kind: 'wordKind', label: t(entry.kind === 'character' ? 'entry.chips.character' : 'entry.chips.word') });
	if (inDecks > 0) out.push({ kind: 'own', label: t('entry.chips.inDecks', { count: inDecks }) });
	return out;
}

/** The label beside a variant of the entry: traditional, simplified or plain variant (variant.ts). */
export function variantText(entry: Entry, variant: EntryBase): string {
	const label = variantLabel(entry, variant);
	return label === 'traditional'
		? t('entry.page.traditional')
		: label === 'simplified'
			? t('entry.page.simplified')
			: t('entry.page.variant');
}
