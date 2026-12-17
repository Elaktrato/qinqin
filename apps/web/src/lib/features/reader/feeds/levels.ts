// The names of the suggested feeds' levels (docs/contracts/library/feeds.json `levels`).
import type { MessageKey } from '#lib/i18n/index.ts';
import type { FeedLevel } from './feedList';

export const LEVEL_KEYS: Readonly<Record<FeedLevel, MessageKey>> = {
	beginner: 'reader.feeds.levelBeginner',
	intermediate: 'reader.feeds.levelIntermediate',
	advanced: 'reader.feeds.levelAdvanced'
};
