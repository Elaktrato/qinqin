// The script data (CC BY-SA 4.0, project-written; ./data/ATTRIBUTION.md) as ScriptSystems. The JSON files are part of the
// web build, so the trainer works offline in the PWA and the Android shell (spec 2026-11-26, Ruling).

import kana from './data/kana.json';
import hangul from './data/hangul.json';
import cyrillic from './data/cyrillic.json';
import bopomofo from './data/bopomofo.json';
import { stripStress } from '#lib/languages/stress.ts';
import { localise } from './localised';
import { SYSTEM_IDS, type ScriptItem, type ScriptSystem, type SystemId } from './types';

/** Text in the data: a plain string (English) or one per language (`{"en": …, "de": …}`). */
type RawText = string | { en: string; [lang: string]: string };

interface RawItem {
	glyph: string;
	lower?: string;
	roman: string;
	alt?: string[];
	group: string;
	sound?: string;
	key?: string;
	phonetic?: string;
	note?: RawText;
	lookalike?: boolean;
	italic?: RawText;
	italicLike?: string[];
}

interface RawWord {
	text: string;
	/** The word with its stress marked (U+0301), when the system marks stress. */
	stressed?: string;
	roman: string;
	gloss: RawText;
	note?: RawText;
	sound?: string;
	pron?: string;
	rule?: string;
	misread?: string[];
}

interface RawSystem {
	id: string;
	language: string;
	voice?: string;
	groups: string[];
	items: RawItem[];
	words: RawWord[];
	syllables?: { text: string; roman: string; pair?: string }[];
	rules?: { id: string; title: RawText; text: RawText; examples: string[] }[];
}

/** The combining acute that marks stress (U+0301). */
export const STRESS = '\u0301';

/** buildSystem turns one raw system into the trainer's shape. */
export function buildSystem(raw: RawSystem): ScriptSystem {
	const id = raw.id as SystemId;
	if (!SYSTEM_IDS.includes(id)) throw new Error(`unknown writing system: ${raw.id}`);
	const items: ScriptItem[] = raw.items.map((r) => ({
		id: `${id}:${r.glyph}`,
		glyph: r.glyph,
		...(r.lower === undefined ? {} : { lower: r.lower }),
		roman: r.roman,
		sounds: [...new Set([r.roman, ...r.roman.split('/').filter((s) => s !== '' && s !== '-'), ...(r.alt ?? [])])],
		group: r.group,
		sound: r.sound ?? r.glyph,
		...(r.key === undefined ? {} : { key: r.key }),
		...(r.phonetic === undefined ? {} : { phonetic: r.phonetic }),
		...(r.note === undefined ? {} : { note: localise(r.note, r.glyph) }),
		...(r.lookalike === true ? { lookalike: true } : {}),
		...(r.italic === undefined ? {} : { italic: localise(r.italic, r.glyph) }),
		...(r.italicLike === undefined ? {} : { italicLike: r.italicLike })
	}));
	const words = raw.words.map((w) => {
		const shown = w.stressed ?? w.text;
		if (stripStress(shown) !== w.text) throw new Error(`script data: ${w.text} is stressed as ${shown}`);
		return {
			text: w.text,
			shown,
			roman: w.roman,
			gloss: localise(w.gloss, w.text),
			...(w.note === undefined ? {} : { note: localise(w.note, w.text) }),
			sound: w.sound ?? w.text,
			...(w.pron === undefined ? {} : { pron: w.pron }),
			...(w.rule === undefined ? {} : { rule: w.rule }),
			...(w.misread === undefined ? {} : { misread: w.misread })
		};
	});
	const syllables = (raw.syllables ?? []).map((y) => ({
		text: y.text,
		roman: y.roman,
		...(y.pair === undefined ? {} : { pair: y.pair })
	}));
	for (const w of words)
		if (w.rule !== undefined && !(raw.rules ?? []).some((r) => r.id === w.rule))
			throw new Error(`script data: ${w.text} names the unknown rule ${w.rule}`);
	const rules = (raw.rules ?? []).map((r) => ({
		id: r.id,
		title: localise(r.title, r.id),
		text: localise(r.text, r.id),
		examples: r.examples
	}));
	return {
		id,
		language: raw.language,
		voice: raw.voice ?? raw.language,
		groups: raw.groups,
		items,
		words,
		syllables,
		rules
	};
}

const ALL: readonly ScriptSystem[] = [...kana.systems, ...hangul.systems, ...cyrillic.systems, ...bopomofo.systems].map(
	buildSystem
);

/** The writing systems of a language by the language profile's list (`writingSystems`), in that order. */
export function systemsFor(ids: readonly string[]): ScriptSystem[] {
	return ids.flatMap((id) => ALL.filter((s) => s.id === id));
}

/** The writing system with the id; undefined when there is none. */
export function systemById(id: string): ScriptSystem | undefined {
	return ALL.find((s) => s.id === id);
}

/** Every writing system the trainer knows. */
export function allSystems(): readonly ScriptSystem[] {
	return ALL;
}
