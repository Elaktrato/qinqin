// The on-screen keyboard of an answer field (#712): whether the field's language has one (./screenKeyboard.ts), and
// whether the current workspace shows it on this device, in which order. Call it while the component is initialised
// (it reads the app context, record 0009); its getters are reactive. Outside an app context or without a workspace
// nothing is offered. Used beside a Field:
//
//   const keyboard = useScreenKeyboard(() => language);
//   <Field … bind:element={field} inputmode={keyboard.inputMode} end={keyboard.offered ? toggle : undefined} />
//   {#snippet toggle()}<IconButton label={t('common.keyboard.show')} icon="keyboard" pressed={keyboard.on}
//     onclick={() => keyboard.toggle(field)} />{/snippet}
//   {#if keyboard.on}<AnswerKeyboard {keyboard} target={field} />{/if}   (lib/components)

import { tick } from 'svelte';
import { existingApp } from '#lib/context/context.ts';
import {
	SCREEN_KEYBOARD_DEFAULTS,
	keyboardLayoutOf,
	readScreenKeyboard,
	writeScreenKeyboard,
	type KeyOrder,
	type ScreenKeyboardPrefs
} from './screenKeyboard';

export interface ScreenKeyboardView {
	/** The language: the keys' `lang`. */
	readonly language: string;
	/** The field's language has a keyboard and there is a workspace to keep the setting in: show the toggle. */
	readonly offered: boolean;
	/** The keyboard shows. */
	readonly on: boolean;
	readonly order: KeyOrder;
	/** The letter keys in the chosen order (empty when not offered). */
	readonly rows: readonly (readonly string[])[];
	/** The layout has a phonetic order to choose (Cyrillic). */
	readonly hasPhonetic: boolean;
	/** The keys with Shift held, when the layout has a Shift key (Hangul); null otherwise. */
	readonly shifted: readonly (readonly string[])[] | null;
	/** How the keys join (Hangul: jamo into syllable blocks), or null. */
	readonly compose: 'hangul' | null;
	/** The field's inputmode: 'none' while the keyboard shows, so a phone's own keyboard stays down. */
	readonly inputMode: 'none' | undefined;
	/** Shows or hides the keyboard and keeps the choice; shown, the focus goes to `field` (its caret is where keys type). */
	toggle(field?: HTMLInputElement | HTMLTextAreaElement | null): void;
	setOrder(order: KeyOrder): void;
}

/** useScreenKeyboard: the on-screen keyboard of an answer field in `language`, for the current workspace and device. */
export function useScreenKeyboard(language: () => string | null | undefined): ScreenKeyboardView {
	const app = existingApp();
	// What was set on this page, for the workspace it was set in (storage may refuse to keep it).
	let set = $state<{ workspaceId: number; prefs: ScreenKeyboardPrefs } | null>(null);

	const workspaceId = (): number | null => app?.session?.workspaces.current?.id ?? null;
	const layout = () => keyboardLayoutOf(language());
	const offered = () => layout() !== null && workspaceId() !== null;
	const prefs = (): ScreenKeyboardPrefs => {
		const id = workspaceId();
		if (id === null || app === null) return SCREEN_KEYBOARD_DEFAULTS;
		if (set !== null && set.workspaceId === id) return set.prefs;
		return readScreenKeyboard(app.deps.local(), id);
	};
	const save = (next: ScreenKeyboardPrefs): void => {
		const id = workspaceId();
		if (id === null || app === null) return;
		writeScreenKeyboard(app.deps.local(), id, next);
		set = { workspaceId: id, prefs: next };
	};
	const on = () => offered() && prefs().on;

	return {
		get language() {
			return language() ?? '';
		},
		get offered() {
			return offered();
		},
		get on() {
			return on();
		},
		get order() {
			return prefs().order;
		},
		get rows() {
			const l = layout();
			if (l === null) return [];
			return prefs().order === 'phonetic' && l.phonetic !== undefined ? l.phonetic : l.standard;
		},
		get hasPhonetic() {
			return layout()?.phonetic !== undefined;
		},
		get shifted() {
			return layout()?.shifted ?? null;
		},
		get compose() {
			return layout()?.compose ?? null;
		},
		get inputMode() {
			return on() ? 'none' : undefined;
		},
		toggle(field) {
			if (!offered()) return;
			const next = !prefs().on;
			save({ ...prefs(), on: next });
			if (next && field) void tick().then(() => field.focus());
		},
		setOrder(order) {
			save({ ...prefs(), order });
		}
	};
}
