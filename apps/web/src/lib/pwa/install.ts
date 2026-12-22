// Installing the app: iOS and standalone detection, byte formatting, and the
// one-time storage persistence request (the install prompt itself is the app
// context's InstallPrompt, installPrompt.svelte.ts).

import { isShell } from '../native';

/** isIos: iPhone/iPad, including the iPad that reports itself as a Mac (touch points). */
export function isIos(userAgent: string, maxTouchPoints: number): boolean {
	if (/iPhone|iPad|iPod/.test(userAgent)) return true;
	return /Macintosh/.test(userAgent) && maxTouchPoints > 1;
}

/** Whether the app runs installed (display-mode standalone, or iOS's navigator.standalone). */
export function isStandalone(env: {
	matchMedia: ((query: string) => { matches: boolean }) | undefined;
	standalone: boolean | undefined;
}): boolean {
	if (env.standalone === true) return true;
	try {
		return env.matchMedia?.('(display-mode: standalone)').matches === true;
	} catch {
		return false;
	}
}

/** scaled: bytes in the largest unit (KB to TB) that keeps the value below 1024. */
function scaled(bytes: number): { value: number; unit: string } {
	const units = ['KB', 'MB', 'GB', 'TB'];
	let value = bytes / 1024;
	let unit = 0;
	while (value >= 1024 && unit < units.length - 1) {
		value /= 1024;
		unit++;
	}
	return { value, unit: units[unit] };
}

/** A byte count with a binary unit (B, then one decimal of KB, MB, ...). */
export function formatBytes(bytes: number): string {
	if (bytes < 1024) return `${Math.round(bytes)} B`;
	const { value, unit } = scaled(bytes);
	return `${value.toFixed(1)} ${unit}`;
}

/**
 * formatApproxBytes formats an estimate ("about …"): as formatBytes, but whole units from 10 up (136 MB, not
 * 135.5 MB), so the number claims no more precision than it has.
 */
export function formatApproxBytes(bytes: number): string {
	if (bytes < 1024) return formatBytes(bytes);
	const { value, unit } = scaled(bytes);
	return value < 10 ? `${value.toFixed(1)} ${unit}` : `${Math.round(value)} ${unit}`;
}

const PERSIST_KEY = 'qinqin.pwa.persist';

/**
 * requestPersistOnce asks the browser not to evict this origin's storage,
 * once, when the app runs installed (browsers grant it far more readily then).
 * The Android shell counts as installed (#35): it is the app, and the WebView
 * may grant or refuse; nothing depends on the answer.
 */
export async function requestPersistOnce(env: {
	standalone: boolean;
	persist: (() => Promise<boolean>) | undefined;
	storage: Pick<Storage, 'getItem' | 'setItem'> | null;
}): Promise<void> {
	if (!env.standalone || env.persist === undefined) return;
	try {
		if (env.storage?.getItem(PERSIST_KEY) !== null && env.storage?.getItem(PERSIST_KEY) !== undefined) return;
		env.storage?.setItem(PERSIST_KEY, '1');
		await env.persist();
	} catch {
		// Not granted or not available: nothing depends on it.
	}
}

/** The browser-facing wrappers the app shell uses. */
export function currentStandalone(): boolean {
	if (typeof window === 'undefined') return false;
	return isStandalone({
		matchMedia: window.matchMedia?.bind(window),
		standalone: (navigator as { standalone?: boolean }).standalone
	});
}

/** Whether this browser runs on iOS or iPadOS. */
export function currentIos(): boolean {
	return typeof navigator !== 'undefined' && isIos(navigator.userAgent, navigator.maxTouchPoints ?? 0);
}

/**
 * requestPersistOnce for this browser: asks once for persistent storage when the app runs installed (the Android
 * shell counts).
 */
export function persistOnceNow(): Promise<void> {
	if (typeof navigator === 'undefined') return Promise.resolve();
	let storage: Storage | null;
	try {
		storage = localStorage;
	} catch {
		storage = null;
	}
	return requestPersistOnce({
		standalone: currentStandalone() || isShell(),
		persist: navigator.storage?.persist?.bind(navigator.storage),
		storage
	});
}
