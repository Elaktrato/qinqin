// View helpers of rich glosses (#299): the labels of a kanji sense's info and the tag notes as a title.

import { t } from '#lib/i18n/index.ts';
import type { RichInfo } from './richGloss';

/** infoLabel: the label of one info line; a stat keeps the dictionary's own label. */
export function infoLabel(line: RichInfo): string {
	switch (line.key) {
		case 'onyomi':
			return t('entry.rich.onyomi');
		case 'kunyomi':
			return t('entry.rich.kunyomi');
		case 'freq':
			return t('entry.rich.frequency');
		case 'stat':
			return line.label || line.name || '';
	}
}

/** tagTitle: the dictionary's notes of the tags shown, for a title attribute; undefined when it has none. */
export function tagTitle(tags: readonly string[], notes: Readonly<Record<string, string>>): string | undefined {
	const parts = tags.filter((tag) => notes[tag]).map((tag) => `${tag}: ${notes[tag]}`);
	return parts.length > 0 ? parts.join('; ') : undefined;
}
