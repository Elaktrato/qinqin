// Keys of keyboard shortcuts (#306, docs/contracts/shortcuts/README.md "Keys"): the written form
// (`Alt+Shift+H`, `Space`, `?`), a key press to its written form, the reserved keys and the
// text-field guard. Pure; the labels a person reads are in labels.ts.

/** The named keys of the written form (shortcuts.json `named`). */
export const NAMED = [
	'Space',
	'Enter',
	'Escape',
	'Backspace',
	'Delete',
	'Tab',
	'Insert',
	'ArrowLeft',
	'ArrowRight',
	'ArrowUp',
	'ArrowDown',
	'Home',
	'End',
	'PageUp',
	'PageDown',
	'ContextMenu',
	'PrintScreen',
	'Pause',
	'Shift',
	'Alt',
	'Control',
	'Meta',
	'AltGraph',
	'CapsLock',
	'NumLock',
	'ScrollLock',
	'Fn',
	'OS',
	'F1',
	'F2',
	'F3',
	'F4',
	'F5',
	'F6',
	'F7',
	'F8',
	'F9',
	'F10',
	'F11',
	'F12'
] as const;

const NAMED_SET: ReadonlySet<string> = new Set(NAMED);
const MODIFIERS: ReadonlySet<string> = new Set([
	'Shift',
	'Alt',
	'Control',
	'Meta',
	'AltGraph',
	'CapsLock',
	'NumLock',
	'ScrollLock',
	'Fn',
	'OS',
	'Hyper',
	'Super',
	'Symbol',
	'FnLock',
	'SymbolLock'
]);
const NO_KEY: ReadonlySet<string> = new Set(['Process', 'Dead', 'Unidentified', '']);

/** Reserved with or without Alt (shortcuts.json `reserved.names`). */
const RESERVED_NAMES: ReadonlySet<string> = new Set([
	'Tab',
	'Escape',
	'Insert',
	'Home',
	'End',
	'PageUp',
	'PageDown',
	'ArrowUp',
	'ArrowDown',
	'ContextMenu',
	'PrintScreen',
	'Pause',
	'Shift',
	'Alt',
	'Control',
	'Meta',
	'AltGraph',
	'CapsLock',
	'NumLock',
	'ScrollLock',
	'Fn',
	'OS',
	'F1',
	'F2',
	'F3',
	'F4',
	'F5',
	'F6',
	'F7',
	'F8',
	'F9',
	'F10',
	'F11',
	'F12'
]);
/** Reserved as written (shortcuts.json `reserved.keys`). */
const RESERVED_KEYS: ReadonlySet<string> = new Set([
	'Alt+ArrowLeft',
	'Alt+ArrowRight',
	'Alt+Space',
	'Alt+D',
	'Alt+E',
	'Alt+F'
]);

/** What a press with Ctrl or Meta becomes: it can't be written and is reserved. */
export const RESERVED_PRESS = 'reserved';

/** A key event as the matcher reads it (a KeyboardEvent, or a plain object in tests). */
export interface KeyEventLike {
	key: string;
	code?: string;
	altKey?: boolean;
	ctrlKey?: boolean;
	metaKey?: boolean;
	shiftKey?: boolean;
	repeat?: boolean;
	isComposing?: boolean;
	keyCode?: number;
	defaultPrevented?: boolean;
	target?: unknown;
}

/** cased: a single character with a distinct single upper and lower case (a letter, any script). */
function cased(ch: string): boolean {
	const upper = ch.toUpperCase();
	const lower = ch.toLowerCase();
	return upper !== lower && [...upper].length === 1 && [...lower].length === 1;
}

function single(text: string): boolean {
	return [...text].length === 1 && !/\s/u.test(text);
}

interface Parts {
	alt: boolean;
	shift: boolean;
	base: string;
}

function split(text: string): Parts {
	let rest = text;
	let alt = false;
	let shift = false;
	if (rest.startsWith('Alt+') && rest.length > 4) {
		alt = true;
		rest = rest.slice(4);
	}
	if (rest.startsWith('Shift+') && rest.length > 6) {
		shift = true;
		rest = rest.slice(6);
	}
	return { alt, shift, base: rest };
}

/** isKeyText: the value is a key in its written form (docs/contracts/shortcuts/README.md "Keys"). */
export function isKeyText(value: unknown): value is string {
	if (typeof value !== 'string' || value === '') return false;
	const { shift, base } = split(value);
	if (NAMED_SET.has(base)) return !shift;
	if (!single(base)) return false;
	if (cased(base)) return base === base.toUpperCase();
	return !shift;
}

/** keyParts: the modifiers and the key of a written form (for labels). */
export function keyParts(text: string): Parts {
	return split(text);
}

function asciiLetterOrDigit(ch: string): boolean {
	return /^[A-Za-z0-9]$/.test(ch);
}

/** fromCode: the letter or digit of a physical key code (`KeyH` → H, `Digit1` → 1), or null. */
function fromCode(code: string | undefined): string | null {
	const m = /^(?:Key([A-Z])|Digit([0-9]))$/.exec(code ?? '');
	return m ? (m[1] ?? m[2]) : null;
}

/** composing: the press is part of an IME composition (isComposing, or keyCode 229). */
export function composingEvent(e: KeyEventLike): boolean {
	return e.isComposing === true || e.keyCode === 229;
}

/**
 * keyOfEvent: the written form of a key press; RESERVED_PRESS with Ctrl or Meta; null for no key (an
 * IME composition, Process/Dead/Unidentified, a modifier alone, a name outside NAMED).
 */
export function keyOfEvent(e: KeyEventLike): string | null {
	if (composingEvent(e)) return null;
	const raw = e.key ?? '';
	if (NO_KEY.has(raw) || MODIFIERS.has(raw)) return null;
	if (e.ctrlKey || e.metaKey) return RESERVED_PRESS;
	const alt = e.altKey ? 'Alt+' : '';
	if (raw === ' ') return `${alt}Space`;
	if ([...raw].length > 1) return NAMED_SET.has(raw) ? `${alt}${raw}` : null;
	let ch = raw;
	if (e.altKey && !asciiLetterOrDigit(ch)) ch = fromCode(e.code) ?? ch;
	if (!single(ch)) return null;
	if (cased(ch)) return `${alt}${e.shiftKey ? 'Shift+' : ''}${ch.toUpperCase()}`;
	return `${alt}${ch}`;
}

/** isReserved: a key a remap can't take (docs/contracts/shortcuts/README.md "Keys"). */
export function isReserved(text: string): boolean {
	if (text === RESERVED_PRESS) return true;
	if (RESERVED_KEYS.has(text)) return true;
	return RESERVED_NAMES.has(split(text).base);
}

const NON_TEXT_INPUTS = new Set(['checkbox', 'radio', 'button', 'submit', 'reset', 'range', 'color', 'file', 'image']);

/** takesText: the element takes typed text (a text-like input, a textarea, an editable element; not a closed select). */
export function takesText(target: unknown): boolean {
	if (typeof target !== 'object' || target === null) return false;
	const el = target as { tagName?: unknown; type?: unknown; isContentEditable?: unknown };
	if (el.isContentEditable === true) return true;
	const tag = typeof el.tagName === 'string' ? el.tagName.toUpperCase() : '';
	if (tag === 'TEXTAREA') return true;
	if (tag !== 'INPUT') return false;
	return !NON_TEXT_INPUTS.has(typeof el.type === 'string' ? el.type.toLowerCase() : '');
}
