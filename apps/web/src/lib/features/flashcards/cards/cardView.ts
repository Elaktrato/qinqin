// The display content of one vocab card. The front shows the word, its
// readings, and an example sentence with the word blanked; the back is
// the same content plus glosses grouped by dictionary, every dictionary
// open in the person's order (#503), in the order of the sense display rule
// (docs/contracts/senses: vulgar and derogatory glosses last, folded
// behind "more"). Building this separately from the page keeps the reveal
// rules testable.

import type { Entry, Sentence, Workspace } from '#lib/api/types.ts';
import { shownWritten } from '#lib/entry/displayForm.ts';
import { entrySenses, senseGlossLanguage, unitsOf, type EntrySense, type UnitOf } from '#lib/entry/entrySenses.ts';
import { richGlossesFor, type RichNode } from '#lib/entry/richGloss.ts';
import { fitsReading, type SenseMark } from '#lib/entry/senseDisplay.ts';
import {
	dictionaryPrefs,
	entrySenses as personsSenses,
	sameLanguage,
	type DictionaryPrefs,
	type GlossView
} from '#lib/workspace/dictionaryPrefs.ts';
import { hiddenDictionaries } from '#lib/workspace/dictionaryVisibility.ts';
import { articleLines } from '#lib/aids/genders.ts';
import { isInWordReading, soundsAsWritten } from '#lib/languages/profiles.ts';
import { wordStress } from '#lib/languages/stress.ts';
import { storedWritten } from '#lib/languages/hanScript.ts';

/**
 * The person's dictionaries as a card shows them (#503): their order and names, and the dictionaries left out — those
 * the workspace hides (`hidden`, `hiddenDictionaries`) and those off in lookups (`lookupHidden`). `hidden` absent:
 * none.
 */
export interface CardDictionaries extends DictionaryPrefs {
	hidden?: ReadonlySet<number>;
}

/**
 * cardDictionaries reads the dictionary settings of the card's own workspace (the session's, `workspaceId`), falling
 * back to the current workspace when that is not in the list. `view` (the session's installed dictionaries and the
 * interface language) gives the default order and each dictionary's meaning language.
 */
export function cardDictionaries(
	list: readonly Workspace[],
	workspaceId: number | null | undefined,
	current: Workspace | null,
	view?: GlossView
): CardDictionaries {
	const own = workspaceId === null || workspaceId === undefined ? undefined : list.find((w) => w.id === workspaceId);
	const ws = own ?? current;
	return { ...dictionaryPrefs(ws, view), hidden: hiddenDictionaries(ws) };
}

/**
 * shownGlossesLang: the `lang` of the glosses `shownGlosses(units, max)` shows: their senses' meaning language
 * (senseGlossLanguage: the answer's, else the dictionary's) when they all share one known language; undefined when they mix languages or one is unknown (the
 * glosses then carry no `lang` of their own).
 */
export function shownGlossesLang(
	units: readonly UnitOf<Pick<EntrySense, 'dictionaryId' | 'glossLanguage'>>[],
	max: number,
	dicts?: Pick<DictionaryPrefs, 'glossLanguages'>
): string | undefined {
	const langs = new Set<string | undefined>();
	let count = 0;
	for (const unit of units) {
		if (count >= max) break;
		if (unit.folded || unit.glosses.length === 0) continue;
		langs.add(senseGlossLanguage(unit.of, (id) => dicts?.glossLanguages.get(id)));
		count += unit.glosses.length;
	}
	const [only] = langs;
	return langs.size === 1 ? only : undefined;
}

/**
 * cardSenses: the entry's senses as a card shows them: renamed and in the person's order, without the dictionaries
 * they hide or keep out of lookups; when that would leave none, all of them (a card never goes blank). Of those, only
 * the senses in the learner's meaning language: the language of the first dictionary in their order (Setup's meaning
 * choice writes that order), so a Chinese card with English meanings does not also list HanDeDict's German ones. The
 * other languages stay on the entry page, and come back on the card only when the meaning language has nothing for
 * it (`pinned`: the card's pinned reading, whose meanings must not go blank either).
 */
export function cardSenses(
	entry: Pick<Entry, 'senses' | 'senseGroups'>,
	dicts?: CardDictionaries,
	pinned?: string
): EntrySense[] {
	const senses = entrySenses(entry);
	if (dicts === undefined) return senses;
	const all = personsSenses(senses, dicts);
	const kept = all.filter(
		(s) => !dicts.lookupHidden.has(s.dictionaryId) && !(dicts.hidden?.has(s.dictionaryId) ?? false)
	);
	const shown = kept.length > 0 ? kept : all;
	const langOf = (s: EntrySense) => senseGlossLanguage(s, (id) => dicts.glossLanguages.get(id)) ?? 'en';
	const picked = shown[0] === undefined ? undefined : langOf(shown[0]);
	if (picked === undefined) return shown;
	const own = shown.filter((s) => sameLanguage(langOf(s), picked));
	const explains = (list: EntrySense[]) =>
		list.some((s) => s.glosses.length > 0 && (!pinned || fitsReading(s, pinned)));
	return own.length < shown.length && (explains(own) || !explains(shown)) ? own : shown;
}

/**
 * withShownWritten is the entry a card is drawn with: its written form is
 * shownWritten(entry, the card's snapshot), so a card copied from a starter
 * deck's kana row shows that kana on every face. The same entry otherwise.
 */
export function withShownWritten(entry: Entry, snapshot: string | undefined): Entry {
	const written = shownWritten(entry, snapshot);
	return written === entry.written ? entry : { ...entry, written };
}

const ONE_KANA = /^[\u3041-\u3096\u30a1-\u30fa\u30fc]$/u;

/** The placeholder that replaces the studied word in an example sentence. */
export const BLANK = '____';

/** One reading as the card displays it; `plain` and `ord` are not needed. */
export interface VocabReading {
	type: string;
	value: string;
}

/** One gloss on a card; mark: the vulgar or derogatory mark of a sensitive gloss, slang on a slang sense's, else null. */
export interface VocabGloss {
	text: string;
	mark: SenseMark | null;
	/** A Yomitan gloss's structured content (#299, #503), rendered like the popup's; absent for a plain gloss. */
	rich?: RichNode[];
	/** With `rich`: the dictionary it comes from (its pictures are served per dictionary). */
	dictionaryId?: number;
}

/** One dictionary's glosses for the word, in display order. */
export interface VocabGlossGroup {
	dictionaryName: string;
	/** The language of the dictionary's meanings (the glosses' `lang`); absent when unknown (English). */
	lang?: string;
	glosses: VocabGloss[];
}

export interface VocabFace {
	written: string;
	/**
	 * The written form with its stress marks (Russian, #719: the one stressed spelling its stress readings give), drawn
	 * in the word wherever the word shows; null when it has none.
	 */
	stressed: string | null;
	/** The readings shown as rows; a reading written in the word (stress) is never one. */
	readings: VocabReading[];
	sentenceLines: string[];
}

export interface VocabBackFace extends VocabFace {
	/** The glosses shown at once: every dictionary, in the person's order (#503). */
	glosses: VocabGlossGroup[];
	/** The folded vulgar and derogatory ones, behind "Show n more meanings" (empty for most words). */
	folded: VocabGlossGroup[];
}

export interface VocabFaces {
	front: VocabFace;
	back: VocabBackFace;
}

/**
 * sentenceLines blanks the written form inside the example sentence. An
 * absent sentence (or an id that no longer resolves, which the caller
 * passes as null) has no block at all; a sentence that does not contain
 * the word is shown verbatim rather than silently dropped. A one-kana
 * headword (の, で — shown in kana by the display form) is never blanked:
 * the same kana sits inside other words (この), so blanking would garble
 * the sentence.
 */
function sentenceLines(entry: Entry, sentence: Sentence | null | undefined): string[] {
	if (sentence === null || sentence === undefined) return [];
	// The sentence is stored as the dictionary stores the word: a word shown in traditional characters is found by its
	// stored form (lib/languages/hanScript.ts).
	const word = storedWritten(entry);
	if (word.length === 0 || ONE_KANA.test(word) || !sentence.hanzi.includes(word)) {
		return [sentence.hanzi];
	}
	return [sentence.hanzi.split(word).join(BLANK)];
}

/**
 * groupGlosses puts the card's senses (cardSenses) through the sense display
 * rule and groups the shown and the folded units by dictionary: a dictionary
 * appears at its first unit, and later units of the same dictionary append to
 * it; the rule keeps a dictionary's units together, in the person's order.
 * Grouping is by name because that is what the card shows; a dictionary
 * renamed between responses still collapses to one group.
 */
function groupGlosses(
	entry: Entry,
	pinned: string | undefined,
	dicts: CardDictionaries | undefined
): Pick<VocabBackFace, 'glosses' | 'folded'> {
	const shown: VocabGlossGroup[] = [];
	const folded: VocabGlossGroup[] = [];
	const byName = new Map<string, VocabGlossGroup>();
	for (const unit of unitsOf(cardSenses(entry, dicts, pinned), pinned)) {
		const name = unit.of.dictionaryName;
		const key = `${unit.folded ? 1 : 0}\u0000${name}`;
		let group = byName.get(key);
		if (group === undefined) {
			const lang = senseGlossLanguage(unit.of, (id) => dicts?.glossLanguages.get(id));
			group =
				lang === undefined
					? { dictionaryName: name, glosses: [] }
					: { dictionaryName: name, lang, glosses: [] };
			byName.set(key, group);
			(unit.folded ? folded : shown).push(group);
		}
		const rich = richGlossesFor(unit.of, unit.glosses);
		unit.glosses.forEach((text, i) => {
			const tree = rich[i];
			group.glosses.push(
				tree
					? { text, mark: unit.mark, rich: tree, dictionaryId: unit.of.dictionaryId }
					: { text, mark: unit.mark }
			);
		});
	}
	return { glosses: shown, folded };
}

/** groupReadings keeps the API order but gathers readings of one type (on, kun, pinyin). */
function groupReadings(readings: readonly VocabReading[]): VocabReading[] {
	const types = [...new Set(readings.map((reading) => reading.type))];
	return types.flatMap((type) => readings.filter((reading) => reading.type === type));
}

/**
 * buildVocabFaces turns one resolved entry and its optional example
 * sentence into the two card faces; `pinned` is the card's pinned reading
 * (#346): the back shows only that reading's meanings; `dicts` the card workspace's dictionary names, order and
 * hidden dictionaries (#397, #503: the source line shows the person's own name). `language` is accepted so callers do
 * not have to special-case a workspace's scripts; the blanking rule is
 * language-independent.
 */
export function buildVocabFaces(
	entry: Entry,
	sentence: Sentence | null | undefined,
	language: string,
	pinned?: string,
	dicts?: CardDictionaries
): VocabFaces {
	void language;

	// A Korean pronunciation that sounds as written (나무 [나무]) is shown on no card (plan ruling 8.4).
	// A card pinned to one of a German noun's article lines (Gehalt the salary) shows that line alone.
	const lines = articleLines(entry.readings, pinned);
	const readings = entry.readings
		.filter((r) => !isInWordReading(r.type) && !soundsAsWritten(r, entry.written))
		.filter((r) => r.type !== 'article' || lines.includes(r.value.trim()))
		.map(({ type, value }): VocabReading => ({ type, value }));
	const stressed = wordStress(entry.written, entry.readings);
	if (entry.kind === 'character') {
		// A character's readings (on/kun, several pinyin) would give the
		// answer away and a blanked sentence would show half of it: the
		// front is the glyph alone, the readings appear after the reveal.
		return {
			front: { written: entry.written, stressed, readings: [], sentenceLines: [] },
			back: {
				written: entry.written,
				stressed,
				readings: groupReadings(readings),
				sentenceLines: [],
				...groupGlosses(entry, pinned, dicts)
			}
		};
	}

	const front: VocabFace = {
		written: entry.written,
		stressed,
		readings,
		sentenceLines: sentenceLines(entry, sentence)
	};

	return {
		front,
		back: {
			...front,
			...groupGlosses(entry, pinned, dicts)
		}
	};
}
