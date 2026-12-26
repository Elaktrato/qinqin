// The words of the trainer's ids: catalogue text for each writing system, chart group and mode.

import { labelRecord } from '#lib/i18n/index.ts';
import type { KeyOrder } from '#lib/languages/screenKeyboard.ts';
import type { Mode, SystemId } from './types';

/** The name of a writing system; the id itself when it is unknown. */
export const systemLabel = (id: string): string => (Object.hasOwn(SYSTEMS, id) ? SYSTEMS[id as SystemId] : id);
/** The name of a chart group; the id itself when it is unknown. */
export const groupLabel = (id: string): string => (Object.hasOwn(GROUPS, id) ? GROUPS[id] : id);
/** The name of a practice mode. */
export const modeLabel = (m: Mode): string => MODES[m];
/** The one-line hint of a practice mode. */
export const modeHint = (m: Mode): string => MODE_HINTS[m];
/** The keyboard note of a writing system; '' when it has none. */
export const keyboardNote = (id: string): string => (Object.hasOwn(KEYBOARD, id) ? KEYBOARD[id as SystemId] : '');
/** The question prompt of a practice mode. */
export const promptLabel = (m: Mode): string => PROMPTS[m];
/** The name of an on-screen keyboard order (ЙЦУКЕН, phonetic). */
export const layoutLabel = (l: KeyOrder): string => LAYOUTS[l];

const SYSTEMS = labelRecord({
	hiragana: 'scripts.system.hiragana',
	katakana: 'scripts.system.katakana',
	hangul: 'scripts.system.hangul',
	cyrillic: 'scripts.system.cyrillic',
	bopomofo: 'scripts.system.bopomofo'
} as const);

const GROUPS: Readonly<Record<string, string>> = labelRecord({
	basic: 'scripts.group.basic',
	dakuten: 'scripts.group.dakuten',
	handakuten: 'scripts.group.handakuten',
	combo: 'scripts.group.combo',
	consonant: 'scripts.group.consonant',
	tense: 'scripts.group.tense',
	vowel: 'scripts.group.vowel',
	compound: 'scripts.group.compound',
	signs: 'scripts.group.signs',
	initial: 'scripts.group.initial',
	medial: 'scripts.group.medial',
	final: 'scripts.group.final',
	cluster: 'scripts.group.cluster',
	tone: 'scripts.group.tone'
} as const);

const MODES = labelRecord({
	recognise: 'scripts.mode.recognise',
	recall: 'scripts.mode.recall',
	read: 'scripts.mode.read',
	type: 'scripts.mode.type',
	write: 'scripts.mode.write',
	forms: 'scripts.mode.forms'
} as const);

const MODE_HINTS = labelRecord({
	recognise: 'scripts.mode.recogniseHint',
	recall: 'scripts.mode.recallHint',
	read: 'scripts.mode.readHint',
	type: 'scripts.mode.typeHint',
	write: 'scripts.mode.writeHint',
	forms: 'scripts.mode.formsHint'
} as const);

const PROMPTS = labelRecord({
	recognise: 'scripts.run.prompt.recognise',
	recall: 'scripts.run.prompt.recall',
	read: 'scripts.run.prompt.read',
	type: 'scripts.run.prompt.type',
	write: 'scripts.run.prompt.write',
	forms: 'scripts.run.prompt.forms'
} as const);

const LAYOUTS = labelRecord({
	standard: 'scripts.run.layout.standard',
	phonetic: 'scripts.run.layout.phonetic'
} as const);

const KEYBOARD = labelRecord({
	hiragana: 'scripts.keyboard.hiragana',
	katakana: 'scripts.keyboard.katakana',
	hangul: 'scripts.keyboard.hangul',
	cyrillic: 'scripts.keyboard.cyrillic',
	bopomofo: 'scripts.keyboard.bopomofo'
} as const);
