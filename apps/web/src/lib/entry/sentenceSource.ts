// The source line of a saved book sentence (#280,
// docs/contracts/reader/sentence-sources.json): "From title, chapter n" in
// place of the user number, linking to the reader at the word while the
// book is there.
import { t } from '#lib/i18n/index.ts';
import type { SentenceSource } from '#lib/api/types.ts';
import { sourceHref } from '#lib/features/reader/route.ts';
import { formatClock } from '#lib/features/reader/video/video.ts';

export interface SourceLabel {
	/** The book's title; null for an untitled book. */
	title: string | null;
	/** The chapter, one-based. */
	chapter: number;
	/** The reader link; null once the book is deleted. */
	href: string | null;
	/** A line of a video (#470): its time on the video ("10:05"), named instead of the chapter; null otherwise. */
	time: string | null;
}

/** sourceLabel: what the line shows (contract `label`). */
export function sourceLabel(source: SentenceSource): SourceLabel {
	const title = source.title.trim();
	const time = typeof source.time === 'number' ? formatClock(source.time) : null;
	return { title: title === '' ? null : title, chapter: source.chapter + 1, href: sourceHref(source), time };
}

/** sourceText is the line as text: "From Book, chapter 3", or "From Episode 1, 10:05" (shared text, screen readers). */
export function sourceText(source: SentenceSource): string {
	const l = sourceLabel(source);
	if (l.time !== null)
		return l.title === null
			? t('entry.sentences.sourceUntitledAt', { time: l.time })
			: t('entry.sentences.sourceAt', { title: l.title, time: l.time });
	return l.title === null
		? t('entry.sentences.sourceUntitled', { n: l.chapter })
		: t('entry.sentences.source', { title: l.title, n: l.chapter });
}
