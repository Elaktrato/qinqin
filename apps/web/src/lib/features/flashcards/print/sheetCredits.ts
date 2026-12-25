// The credits line at the foot of a printed sheet: what the licences of its content ask for when the sheet is shared.
// A word list names the dictionaries of the workspace's language installed on the server (GET /api/dictionaries:
// name, licence, attribution and notice), a writing sheet the strokes packs that draw the language's characters
// (GET /api/stroke-packs: all of them, the language's first, as the server may fall back to any). A user's own
// Yomitan dictionaries are not named (their copies are never shared), but the line says that their
// meanings may be on the sheet. Pure.

import type { Dictionary, StrokePack } from '#lib/api/types.ts';
import { primaryLanguage } from '#lib/languages/primary.ts';
import { parseNotice } from '#lib/sources/notice.ts';

/** noticeText: a pack notice as one line of plain text (a link as its text and address). */
export function noticeText(notice: string | null | undefined): string {
	return parseNotice(notice)
		.map((p) => p.parts.map((part) => (part.type === 'link' ? `${part.text} (${part.href})` : part.text)).join(''))
		.join(' ');
}

/** credit: one source as the sheet names it: its name, then its licence, attribution and notice where it has them. */
function credit(source: { name: string; license: string; attribution: string; notice?: string }): string {
	const extra = [source.license, source.attribution, noticeText(source.notice)].map((s) => s.trim()).filter(Boolean);
	return extra.length === 0 ? source.name : `${source.name} (${extra.join('; ')})`;
}

export interface Credits {
	/** One entry per source, in the server's order, each named once. */
	sources: string[];
	/** A word list only: the user's own dictionaries of the language may have given meanings too. */
	local: boolean;
}

/** dictionaryCredits: the installed dictionaries of `language` (its primary subtag). */
export function dictionaryCredits(list: readonly Dictionary[], language: string): Credits {
	const lang = primaryLanguage(language);
	// A dictionary from before pack management has no language: it may give this one's meanings too.
	const mine = list.filter((d) => d.language === '' || primaryLanguage(d.language) === lang);
	const sources = [...new Set(mine.filter((d) => !d.local).map(credit))];
	return { sources, local: mine.some((d) => d.local === true) };
}

/**
 * strokeCredits: every installed strokes pack, those made for `language` (listing it, or no language) first: the
 * server answers a character no such pack has from any other pack that has it (docs/contracts/strokes).
 */
export function strokeCredits(list: readonly StrokePack[], language: string): Credits {
	const lang = primaryLanguage(language);
	const fits = (p: StrokePack) => p.languages.length === 0 || p.languages.some((l) => primaryLanguage(l) === lang);
	const ordered = [...list.filter(fits), ...list.filter((p) => !fits(p))];
	return { sources: [...new Set(ordered.map(credit))], local: false };
}
