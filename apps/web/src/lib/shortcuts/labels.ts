// How a key reads (#306): ⌥ and ⇧ on Apple devices, Alt and Shift elsewhere; the named keys in the
// interface language; arrows as arrows with a spoken name for screen readers.

import { t } from '#lib/i18n/index.ts';
import { keyParts } from './keys';
import type { ShortcutDef } from './registry';

export interface KeyLabel {
	/** What is shown. */
	text: string;
	/** What a screen reader says (the same as text when that reads well). */
	spoken: string;
}

/** isAppleDevice: macOS, iOS or iPadOS (where Alt is ⌥ Option). */
export function isAppleDevice(
	nav: { platform?: string; userAgent?: string } | undefined = globalThis.navigator
): boolean {
	if (!nav) return false;
	return /Mac|iPhone|iPad|iPod/i.test(nav.platform ?? '') || /Mac OS X|iPhone|iPad/i.test(nav.userAgent ?? '');
}

function base(name: string): KeyLabel {
	switch (name) {
		case 'Space':
			return { text: t('app.shortcuts.key.space'), spoken: t('app.shortcuts.key.space') };
		case 'Enter':
			return { text: t('app.shortcuts.key.enter'), spoken: t('app.shortcuts.key.enter') };
		case 'Escape':
			return { text: t('app.shortcuts.key.escape'), spoken: t('app.shortcuts.key.escape') };
		case 'Backspace':
			return { text: t('app.shortcuts.key.backspace'), spoken: t('app.shortcuts.key.backspace') };
		case 'Shift':
			return { text: t('app.shortcuts.key.shift'), spoken: t('app.shortcuts.key.shift') };
		case 'ArrowLeft':
			return { text: '←', spoken: t('app.shortcuts.key.arrowLeft') };
		case 'ArrowRight':
			return { text: '→', spoken: t('app.shortcuts.key.arrowRight') };
		case 'ArrowUp':
			return { text: '↑', spoken: t('app.shortcuts.key.arrowUp') };
		case 'ArrowDown':
			return { text: '↓', spoken: t('app.shortcuts.key.arrowDown') };
		default:
			return { text: name, spoken: name };
	}
}

/** keyLabel: how a key (written form) reads. */
export function keyLabel(key: string, apple: boolean = isAppleDevice()): KeyLabel {
	const { alt, shift, base: name } = keyParts(key);
	const b = base(name);
	const mods: KeyLabel[] = [];
	if (alt) mods.push(apple ? { text: '⌥', spoken: 'Option' } : { text: 'Alt', spoken: 'Alt' });
	if (shift)
		mods.push(
			apple
				? { text: '⇧', spoken: t('app.shortcuts.key.shift') }
				: { text: t('app.shortcuts.key.shift'), spoken: t('app.shortcuts.key.shift') }
		);
	const all = [...mods, b];
	return { text: all.map((p) => p.text).join(apple ? '' : '+'), spoken: all.map((p) => p.spoken).join(' ') };
}

/** fieldKeyLabel: the key that works inside a text field (Alt plus the first key) for a shortcut with that variant. */
export function fieldKeyLabel(def: ShortcutDef, keys: readonly string[]): KeyLabel | null {
	if (def.field !== 'alt' || keys.length === 0) return null;
	return keyLabel(keys[0].startsWith('Alt+') ? keys[0] : `Alt+${keys[0]}`);
}

/**
 * pressLabel: how a press with Ctrl or Meta reads (it has no written form; a refusal names it). Ctrl, Meta and
 * Shift come from the catalogue (German keyboards print Strg); Apple devices show ⌃ ⌘ ⌥ ⇧ without "+".
 */
export function pressLabel(
	e: { key: string; ctrlKey?: boolean; metaKey?: boolean; altKey?: boolean; shiftKey?: boolean },
	apple: boolean = isAppleDevice()
): string {
	const mods: string[] = [];
	if (e.ctrlKey) mods.push(apple ? '⌃' : t('app.shortcuts.key.ctrl'));
	if (e.metaKey) mods.push(apple ? '⌘' : t('app.shortcuts.key.meta'));
	if (e.altKey) mods.push(apple ? '⌥' : 'Alt');
	if (e.shiftKey) mods.push(apple ? '⇧' : t('app.shortcuts.key.shift'));
	const name = e.key === ' ' ? 'Space' : e.key;
	const key = [...name].length === 1 ? name.toUpperCase() : base(name).text;
	return [...mods, key].join(apple ? '' : '+');
}

/** ariaKeys: the aria-keyshortcuts value of a shortcut's keys (written form is the ARIA syntax). */
export function ariaKeys(keys: readonly string[]): string | undefined {
	return keys.length === 0 ? undefined : keys.join(' ');
}
