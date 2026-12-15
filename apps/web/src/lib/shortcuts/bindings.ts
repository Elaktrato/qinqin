// The learner's own keys (#306): the user-global keyed row `shortcuts`
// (docs/contracts/shortcuts/README.md "The row", "A remap"). Pure: parse the row, resolve every
// shortcut's keys, match a key press, check and write a remap or a reset keeping every member this
// client does not know.

import { composingEvent, isKeyText, isReserved, keyOfEvent, keyParts, takesText, type KeyEventLike } from './keys';
import { SHORTCUTS, concurrent, shortcutDef, type ShortcutDef } from './registry';

export const SHORTCUTS_KEY = 'shortcuts';
const VERSION = 1;

/** Every shortcut id → its keys now (written form; may be empty). */
export type Bindings = Readonly<Record<string, readonly string[]>>;

export type RemapRefusal = 'unknown' | 'fixed' | 'invalid' | 'reserved' | 'clash';
export type RemapResult =
	{ ok: true; write: Record<string, unknown> } | { ok: false; reason: RemapRefusal; other?: string };

function isObject(v: unknown): v is Record<string, unknown> {
	return typeof v === 'object' && v !== null && !Array.isArray(v);
}

function isRow(v: unknown): v is Record<string, unknown> {
	return isObject(v) && typeof v.version === 'number' && Number.isInteger(v.version) && v.version >= VERSION;
}

/** storedKeys: the row's raw entries (no row, a bad version or no `keys` object: none). */
function storedKeys(value: unknown): Record<string, unknown> {
	return isRow(value) && isObject(value.keys) ? value.keys : {};
}

/** learnerKeys: the stored entries of known shortcuts, in their raw form. */
export function learnerKeys(value: unknown): Readonly<Record<string, string>> {
	const out: Record<string, string> = {};
	for (const [id, key] of Object.entries(storedKeys(value)))
		if (shortcutDef(id) && typeof key === 'string') out[id] = key;
	return out;
}

function takenBy(
	taken: readonly { def: ShortcutDef; key: string }[],
	def: ShortcutDef,
	key: string
): ShortcutDef | null {
	return taken.find((x) => x.def.id !== def.id && x.key === key && concurrent(x.def.scope, def.scope))?.def ?? null;
}

/** resolveEntries: docs/contracts/shortcuts/README.md "Resolving", from entries (id → key). */
function resolveEntries(entries: Readonly<Record<string, unknown>>): Record<string, string[]> {
	const fixed = SHORTCUTS.filter((s) => s.fixed).flatMap((def) => def.keys.map((key) => ({ def, key })));
	const custom: { def: ShortcutDef; key: string }[] = [];
	for (const def of SHORTCUTS) {
		const key = entries[def.id];
		if (def.fixed || !isKeyText(key) || isReserved(key)) continue;
		if (takenBy(fixed, def, key) || takenBy(custom, def, key)) continue;
		custom.push({ def, key });
	}
	const out: Record<string, string[]> = {};
	for (const def of SHORTCUTS) {
		const own = custom.find((x) => x.def.id === def.id);
		out[def.id] = own ? [own.key] : def.keys.filter((key) => !takenBy(custom, def, key));
	}
	return out;
}

/** resolveBindings: the keys of every shortcut for a stored row (null: no row). */
export function resolveBindings(value: unknown): Bindings {
	return resolveEntries(storedKeys(value));
}

/** keyLike: a press of `key` (written form) as an event, for matching. */
function pressOf(e: KeyEventLike): string | null {
	if (e.repeat || e.defaultPrevented || composingEvent(e)) return null;
	return keyOfEvent(e);
}

/**
 * matchShortcut: the press is the shortcut `id` (docs/contracts/shortcuts/README.md "Matching").
 * inField: the press was typed into a text field (default: its target takes text).
 */
export function matchShortcut(
	bindings: Bindings,
	id: string,
	e: KeyEventLike,
	inField: boolean = takesText(e.target)
): boolean {
	const def = shortcutDef(id);
	if (!def || def.hold) return false;
	const press = pressOf(e);
	if (press === null) return false;
	const keys = bindings[id] ?? [];
	if (def.field === 'alt') {
		return keys.some((key) => {
			const withAlt = keyParts(key).alt ? key : `Alt+${key}`;
			return press === withAlt || (!inField && press === key);
		});
	}
	if (inField) return false;
	return keys.includes(press);
}

/**
 * defaultMatcher: a matcher of one shortcut with its default keys, ignoring the text-field test (a caller
 * with its own typing guard, or a fixed shortcut that can't be remapped).
 */
export function defaultMatcher(id: string): (e: KeyEventLike) => boolean {
	const bindings = resolveBindings(null);
	return (e) => matchShortcut(bindings, id, e, false);
}

function write(value: unknown, keys: Record<string, unknown>): Record<string, unknown> {
	const base = isObject(value) ? value : {};
	return { ...base, version: isRow(value) ? base.version : VERSION, keys };
}

/** checkRemap: refuse (with the reason and, for a clash, the other shortcut) or write the remap. */
export function checkRemap(value: unknown, id: string, key: string): RemapResult {
	const def = shortcutDef(id);
	if (!def) return { ok: false, reason: 'unknown' };
	if (def.fixed) return { ok: false, reason: 'fixed' };
	if (isReserved(key)) return { ok: false, reason: 'reserved' };
	if (!isKeyText(key)) return { ok: false, reason: 'invalid' };
	const stored = { ...storedKeys(value) };
	delete stored[id];
	const others = resolveEntries(stored);
	const other = SHORTCUTS.find((s) => s.id !== id && concurrent(s.scope, def.scope) && others[s.id].includes(key));
	if (other) return { ok: false, reason: 'clash', other: other.id };
	if (!(def.keys.length === 1 && def.keys[0] === key)) stored[id] = key;
	return { ok: true, write: write(value, stored) };
}

/** writeReset: the row without the entry of `id`, or (null) without the entries of every known shortcut. */
export function writeReset(value: unknown, id: string | null): Record<string, unknown> {
	const stored = { ...storedKeys(value) };
	for (const key of Object.keys(stored))
		if (id === null ? shortcutDef(key) !== undefined : key === id) delete stored[key];
	return write(value, stored);
}
