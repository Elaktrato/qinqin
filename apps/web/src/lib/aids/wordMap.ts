// Word maps (#276): the words around a word on its page, as a small graph with one branch per kind — compounds that
// share a character (GET /api/entries/{id}/compounds), the dictionaries' cross-references (related), opposites
// (JMdict <ant> as `ant:` sense tags, CC-CEDICT "opposite: X[...]") and the look-alike characters of #228. Built
// here from what the page has; drawn by WordMap.svelte. Contract: docs/contracts/aids/word-map.json ("map").

import { t } from '#lib/i18n/index.ts';
import type { EntryBase, SearchGloss } from '#lib/api/types.ts';
import type { Confusion } from '#lib/features/practice/lookAlikes/confused.ts';
import { TAG_ANTONYM } from '#lib/entry/senseDisplay.ts';
import { parseXref } from '#lib/features/reader/entryDisplay.ts';

export const MAX_RELATED = 8;
export const MAX_OPPOSITES = 8;

export type BranchKind = 'compounds' | 'related' | 'opposites' | 'lookalikes';

export interface MapWord {
	text: string;
	/** The word's entry, when the map knows it (a compound): its page; else the search for its text. */
	entryId?: number;
	reading?: { type: string; value: string };
	gloss?: string;
}

export interface MapGroup {
	/** The character the group belongs to (compounds, a word's look-alikes), else null. */
	char: string | null;
	words: MapWord[];
}

export interface MapBranch {
	kind: BranchKind;
	groups: MapGroup[];
}

/** One group of GET /api/entries/{id}/compounds. */
export interface CompoundGroup {
	char: string;
	words: (EntryBase & { glosses: SearchGloss[] })[];
}

export interface WordMapInput {
	entry: {
		written: string;
		language: string;
		senseGroups?: readonly { glosses: readonly string[]; xrefs: readonly string[]; tags: readonly string[] }[];
	};
	compounds: readonly CompoundGroup[];
	confusions: readonly Confusion[];
	/** A traditional-script workspace: a CC-CEDICT reference "傳統|传统[...]" gives its traditional form. */
	hant: boolean;
}

// A CC-CEDICT reference: a headword (traditional|simplified, or one form) directly before its bracketed pinyin.
const CEDICT_REF = /([^\s|[\]/,;:()]+)(?:\|([^\s|[\]/,;:()]+))?\[[^\]]*\]/gu;

/** cedictRefs: the headwords referenced after `keyword` ("opposite", "see also") in a gloss, in order. */
function cedictRefs(gloss: string, keyword: string, hant: boolean): string[] {
	const at = gloss.toLowerCase().indexOf(keyword);
	if (at < 0) return [];
	const out: string[] = [];
	for (const m of gloss.slice(at + keyword.length).matchAll(CEDICT_REF)) {
		const word = m[2] === undefined ? m[1] : hant ? m[1] : m[2];
		if (word) out.push(word);
	}
	return out;
}

/** pushWord adds a word once, never the entry's own, up to `cap`. */
function pushWord(list: MapWord[], text: string, own: string, cap: number): void {
	const word = text.trim();
	if (word === '' || word === own || list.length >= cap || list.some((w) => w.text === word)) return;
	list.push({ text: word });
}

/** buildWordMap: the map's branches in order (compounds, related, opposites, look-alikes), the empty ones left out. */
export function buildWordMap(input: WordMapInput): MapBranch[] {
	const own = input.entry.written;
	const branches: MapBranch[] = [];

	const compounds: MapGroup[] = input.compounds
		.map((g) => ({
			char: g.char,
			words: g.words.map((w) => {
				const word: MapWord = { text: w.written, entryId: w.id };
				const reading = [...(w.readings ?? [])].sort((a, b) => a.ord - b.ord)[0];
				if (reading) word.reading = { type: reading.type, value: reading.value };
				const gloss = w.glosses?.[0]?.gloss;
				if (gloss) word.gloss = gloss;
				return word;
			})
		}))
		.filter((g) => g.words.length > 0);
	if (compounds.length > 0) branches.push({ kind: 'compounds', groups: compounds });

	const opposites: MapWord[] = [];
	const related: MapWord[] = [];
	for (const group of input.entry.senseGroups ?? []) {
		for (const tag of group.tags ?? []) {
			if (tag.startsWith(TAG_ANTONYM))
				pushWord(opposites, parseXref(tag.slice(TAG_ANTONYM.length)).headword, own, MAX_OPPOSITES);
		}
		for (const gloss of group.glosses ?? []) {
			for (const word of cedictRefs(gloss, 'opposite', input.hant)) pushWord(opposites, word, own, MAX_OPPOSITES);
		}
	}
	const isOpposite = (text: string) => opposites.some((w) => w.text === text.trim());
	for (const group of input.entry.senseGroups ?? []) {
		for (const xref of group.xrefs ?? []) {
			const word = parseXref(xref).headword;
			if (!isOpposite(word)) pushWord(related, word, own, MAX_RELATED);
		}
		for (const gloss of group.glosses ?? []) {
			for (const word of cedictRefs(gloss, 'see also', input.hant)) {
				if (!isOpposite(word)) pushWord(related, word, own, MAX_RELATED);
			}
		}
	}
	if (related.length > 0) branches.push({ kind: 'related', groups: [{ char: null, words: related }] });
	if (opposites.length > 0) branches.push({ kind: 'opposites', groups: [{ char: null, words: opposites }] });

	const lookalikes: MapGroup[] = input.confusions
		.filter((c) => c.others.length > 0)
		.map((c) => ({
			char: input.confusions.length === 1 && c.char === own ? null : c.char,
			words: c.others.map((text) => ({ text }))
		}));
	if (lookalikes.length > 0) branches.push({ kind: 'lookalikes', groups: lookalikes });

	return branches;
}

/** branchName: a branch's name in the interface language, beside its line. */
export function branchName(kind: BranchKind): string {
	switch (kind) {
		case 'compounds':
			return t('study.aids.wordMap.compounds');
		case 'related':
			return t('study.aids.wordMap.related');
		case 'opposites':
			return t('study.aids.wordMap.opposites');
		default:
			return t('study.aids.wordMap.lookalikes');
	}
}

/** wordLabel: a word with its reading (when `shows` its type) and gloss: "主要 zhǔyào (main)". */
export function wordLabel(word: MapWord, shows: (type: string) => boolean): string {
	let out = word.text;
	if (word.reading && shows(word.reading.type)) out += ` ${word.reading.value}`;
	if (word.gloss) out += ` (${word.gloss})`;
	return out;
}

/** wordMapText: the text alternative, one line per group. */
export function wordMapText(branches: readonly MapBranch[], shows: (type: string) => boolean): string[] {
	const lines: string[] = [];
	for (const branch of branches) {
		for (const group of branch.groups) {
			const words = group.words.map((w) => wordLabel(w, shows)).join(', ');
			switch (branch.kind) {
				case 'compounds':
					lines.push(t('study.aids.wordMap.text.compounds', { char: group.char ?? '', words }));
					break;
				case 'related':
					lines.push(t('study.aids.wordMap.text.related', { words }));
					break;
				case 'opposites':
					lines.push(t('study.aids.wordMap.text.opposites', { words }));
					break;
				default:
					lines.push(
						group.char === null
							? t('study.aids.wordMap.text.lookalikesOwn', { words })
							: t('study.aids.wordMap.text.lookalikes', { char: group.char, words })
					);
			}
		}
	}
	return lines;
}
