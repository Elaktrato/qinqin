// The one registry of keyboard shortcuts (#306, docs/contracts/shortcuts/shortcuts.json `shortcuts` and
// `scopes`; a test compares them). Handlers ask the shortcut store whether a key press is one of these;
// the `?` overlay and Settings → Keyboard list them. A new shortcut is a line here and in the fixture.
// Widget keys (Escape closing a dialog, arrows in a tablist, Enter submitting a form) are not shortcuts.

import { t } from '#lib/i18n/index.ts';

export type ScopeId =
	'global' | 'study' | 'study.flip' | 'study.grade' | 'study.tone' | 'study.tiles' | 'choice' | 'reader' | 'video';

export interface ScopeDef {
	id: ScopeId;
	/** The scopes active at the same time as this one (symmetric; global is with every scope). */
	with: readonly ScopeId[];
	label(): string;
}

export interface ShortcutDef {
	/** The stored name (never translated). */
	id: string;
	scope: ScopeId;
	/** The default keys, written form (keys.ts). */
	keys: readonly string[];
	/** A widget convention: listed, never remapped. */
	fixed?: true;
	/** In a text field the same key with Alt (the hint's rule). */
	field?: 'alt';
	/** Held, not pressed (matched by its own handler). */
	hold?: true;
	label(): string;
}

export const SCOPES: readonly ScopeDef[] = [
	{
		id: 'global',
		with: ['study', 'study.flip', 'study.grade', 'study.tone', 'study.tiles', 'choice', 'reader', 'video'],
		label: () => t('app.shortcuts.scope.global')
	},
	{
		id: 'study',
		with: ['global', 'study.flip', 'study.grade', 'study.tone', 'study.tiles', 'choice'],
		label: () => t('app.shortcuts.scope.study')
	},
	{ id: 'study.flip', with: ['global', 'study'], label: () => t('app.shortcuts.scope.flip') },
	{ id: 'study.grade', with: ['global', 'study'], label: () => t('app.shortcuts.scope.grade') },
	{ id: 'study.tone', with: ['global', 'study'], label: () => t('app.shortcuts.scope.tone') },
	{ id: 'study.tiles', with: ['global', 'study'], label: () => t('app.shortcuts.scope.tiles') },
	{ id: 'choice', with: ['global', 'study'], label: () => t('app.shortcuts.scope.choice') },
	{ id: 'reader', with: ['global'], label: () => t('app.shortcuts.scope.reader') },
	{ id: 'video', with: ['global'], label: () => t('app.shortcuts.scope.video') }
];

const grade = (key: () => string) => () => t('app.shortcuts.action.grade', { grade: key() });
const tone = (n: number) => () => t('app.shortcuts.action.tone', { n });
const choice = (n: number) => () => t('app.shortcuts.action.choice', { n });

export const SHORTCUTS: readonly ShortcutDef[] = [
	{ id: 'global.help', scope: 'global', keys: ['?'], label: () => t('app.shortcuts.action.help') },
	{ id: 'study.back', scope: 'study', keys: ['Z'], label: () => t('app.shortcuts.action.back') },
	{ id: 'study.hint', scope: 'study', keys: ['H'], field: 'alt', label: () => t('app.shortcuts.action.hint') },
	{ id: 'study.suspend', scope: 'study', keys: ['S'], label: () => t('app.shortcuts.action.suspend') },
	{
		id: 'study.reveal',
		scope: 'study.flip',
		keys: ['Space', 'Enter'],
		label: () => t('app.shortcuts.action.reveal')
	},
	{ id: 'study.grade.1', scope: 'study.grade', keys: ['1'], label: grade(() => t('study.grade.again')) },
	{ id: 'study.grade.2', scope: 'study.grade', keys: ['2'], label: grade(() => t('study.grade.hard')) },
	{ id: 'study.grade.3', scope: 'study.grade', keys: ['3'], label: grade(() => t('study.grade.good')) },
	{ id: 'study.grade.4', scope: 'study.grade', keys: ['4'], label: grade(() => t('study.grade.easy')) },
	{ id: 'study.play', scope: 'study.grade', keys: ['P'], field: 'alt', label: () => t('app.shortcuts.action.play') },
	{
		id: 'study.leave',
		scope: 'study.grade',
		keys: ['Escape'],
		fixed: true,
		label: () => t('app.shortcuts.action.leave')
	},
	{ id: 'study.tone.1', scope: 'study.tone', keys: ['1'], label: tone(1) },
	{ id: 'study.tone.2', scope: 'study.tone', keys: ['2'], label: tone(2) },
	{ id: 'study.tone.3', scope: 'study.tone', keys: ['3'], label: tone(3) },
	{ id: 'study.tone.4', scope: 'study.tone', keys: ['4'], label: tone(4) },
	{ id: 'study.tone.5', scope: 'study.tone', keys: ['5'], label: () => t('app.shortcuts.action.toneNeutral') },
	{
		id: 'study.tone.prev',
		scope: 'study.tone',
		keys: ['ArrowLeft'],
		fixed: true,
		label: () => t('app.shortcuts.action.prevSyllable')
	},
	{
		id: 'study.tone.next',
		scope: 'study.tone',
		keys: ['ArrowRight'],
		fixed: true,
		label: () => t('app.shortcuts.action.nextSyllable')
	},
	{
		id: 'study.tone.clear',
		scope: 'study.tone',
		keys: ['Backspace'],
		fixed: true,
		label: () => t('app.shortcuts.action.clearTone')
	},
	{
		id: 'study.tone.check',
		scope: 'study.tone',
		keys: ['Enter'],
		fixed: true,
		label: () => t('app.shortcuts.action.check')
	},
	{
		id: 'study.tiles.left',
		scope: 'study.tiles',
		keys: ['Alt+ArrowLeft'],
		fixed: true,
		label: () => t('app.shortcuts.action.tileLeft')
	},
	{
		id: 'study.tiles.right',
		scope: 'study.tiles',
		keys: ['Alt+ArrowRight'],
		fixed: true,
		label: () => t('app.shortcuts.action.tileRight')
	},
	{
		id: 'study.tiles.cancel',
		scope: 'study.tiles',
		keys: ['Escape'],
		fixed: true,
		label: () => t('app.shortcuts.action.cancelDrag')
	},
	{ id: 'choice.1', scope: 'choice', keys: ['1'], label: choice(1) },
	{ id: 'choice.2', scope: 'choice', keys: ['2'], label: choice(2) },
	{ id: 'choice.3', scope: 'choice', keys: ['3'], label: choice(3) },
	{ id: 'choice.4', scope: 'choice', keys: ['4'], label: choice(4) },
	{ id: 'choice.5', scope: 'choice', keys: ['5'], label: choice(5) },
	{ id: 'reader.bookmark', scope: 'reader', keys: ['B'], label: () => t('app.shortcuts.action.bookmark') },
	{ id: 'reader.highlight', scope: 'reader', keys: ['H'], label: () => t('app.shortcuts.action.highlight') },
	{ id: 'reader.reveal', scope: 'reader', keys: ['R'], label: () => t('app.shortcuts.action.readings') },
	{ id: 'reader.aloud', scope: 'reader', keys: ['P'], label: () => t('app.shortcuts.action.readAloud') },
	{ id: 'reader.aloud.stop', scope: 'reader', keys: ['S'], label: () => t('app.shortcuts.action.stopReading') },
	{
		id: 'reader.aloud.previous',
		scope: 'reader',
		keys: [','],
		label: () => t('app.shortcuts.action.previousSentence')
	},
	{ id: 'reader.aloud.next', scope: 'reader', keys: ['.'], label: () => t('app.shortcuts.action.nextSentence') },
	{
		id: 'reader.close',
		scope: 'reader',
		keys: ['Escape'],
		fixed: true,
		label: () => t('app.shortcuts.action.closeLookup')
	},
	{
		id: 'reader.scan',
		scope: 'reader',
		keys: ['Shift'],
		fixed: true,
		hold: true,
		label: () => t('app.shortcuts.action.scan')
	},
	// The video page (#554): the player's study tools.
	{ id: 'video.play', scope: 'video', keys: ['Space', 'K'], label: () => t('app.shortcuts.action.videoPlay') },
	{
		id: 'video.previous',
		scope: 'video',
		keys: [',', 'ArrowLeft'],
		label: () => t('app.shortcuts.action.videoPrevious')
	},
	{ id: 'video.next', scope: 'video', keys: ['.', 'ArrowRight'], label: () => t('app.shortcuts.action.videoNext') },
	{ id: 'video.replay', scope: 'video', keys: ['R'], label: () => t('app.shortcuts.action.videoReplay') },
	{ id: 'video.pauseAfter', scope: 'video', keys: ['P'], label: () => t('app.shortcuts.action.videoPauseAfter') },
	{ id: 'video.second', scope: 'video', keys: ['T'], label: () => t('app.shortcuts.action.videoSecond') },
	{ id: 'video.loop', scope: 'video', keys: ['L'], label: () => t('app.shortcuts.action.videoLoop') },
	{ id: 'video.speed', scope: 'video', keys: ['S'], label: () => t('app.shortcuts.action.videoSpeed') },
	{ id: 'video.fullScreen', scope: 'video', keys: ['F'], label: () => t('app.shortcuts.action.videoFullScreen') }
];

const BY_ID: ReadonlyMap<string, ShortcutDef> = new Map(SHORTCUTS.map((s) => [s.id, s]));

/** shortcutDef: the shortcut of an id, or undefined. */
export function shortcutDef(id: string): ShortcutDef | undefined {
	return BY_ID.get(id);
}

/** scopeDef: the scope of an id. */
export function scopeDef(id: ScopeId): ScopeDef {
	return SCOPES.find((s) => s.id === id) ?? SCOPES[0];
}

/** concurrent: two scopes can be active at the same moment (the same scope, or listed in `with`). */
export function concurrent(a: ScopeId, b: ScopeId): boolean {
	return a === b || scopeDef(a).with.includes(b);
}
