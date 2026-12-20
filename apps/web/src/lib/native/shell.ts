// The native shell (docs/architecture/0010-android-shell-and-native-bridge.md): the Android app loads this web
// app from the person's own server inside a Capacitor WebView. This folder is the ONLY place the web app knows
// about it, and every function here does nothing in a normal browser.
//
// The shell injects `window.Capacitor` and its plugins into this page (only for the server's own origin).
// Nothing is imported from @capacitor/*: the same build runs in browsers and in the shell, so the plugins are
// reached through the injected global, typed by the small interfaces below.

import type { WidgetCounts } from './widget';

export interface PluginListener {
	remove(): Promise<void>;
}

interface CapacitorGlobal {
	isNativePlatform?: () => boolean;
	getPlatform?: () => string;
	/** Whether the shell registered a native plugin of this name (an optional one: the updater, #731). */
	isPluginAvailable?: (name: string) => boolean;
	Plugins?: Record<string, unknown>;
	registerPlugin?: (name: string) => unknown;
}

/** capacitorGlobal: the injected global, or null outside the shell's pages. */
export function capacitorGlobal(): CapacitorGlobal | null {
	return capacitor();
}

function capacitor(): CapacitorGlobal | null {
	if (typeof window === 'undefined') return null;
	const cap = (window as unknown as { Capacitor?: CapacitorGlobal }).Capacitor;
	return cap ?? null;
}

/** isShell: true only inside the Android app (Capacitor's native platform). */
export function isShell(): boolean {
	try {
		return capacitor()?.isNativePlatform?.() === true;
	} catch {
		return false;
	}
}

/** plugin returns a shell plugin by name (the injected proxy), or null outside the shell. */
export function plugin<T>(name: string): T | null {
	if (!isShell()) return null;
	const cap = capacitor();
	const known = cap?.Plugins?.[name];
	if (known !== undefined) return known as T;
	return (cap?.registerPlugin?.(name) as T | undefined) ?? null;
}

/** What the shell's own plugin (QinqinShell, apps/android) offers the web app. */
export interface ShellPlugin {
	clearServer(): Promise<void>;
	setBars(options: { background: string; darkIcons: boolean }): Promise<void>;
	keepAwake(options: { on: boolean }): Promise<void>;
	vibrate(options: { ms: number }): Promise<{ vibrated: boolean }>;
	/** The home-screen widget's counts (#468, widget.ts). */
	setWidget(counts: WidgetCounts): Promise<void>;
	clearWidget(): Promise<void>;
	/** Raises the keyboard for the focused field of the page. */
	showKeyboard(): Promise<void>;
	/**
	 * The saved server of the web app bundled in the APK (#456): its origin while the page is the bundled web app on
	 * a plain-http server, else null. A shell before #456 has no such method (the call rejects).
	 */
	bundledServer(): Promise<{ server?: string | null; newerServer?: boolean }>;
	/** How many items wait in this origin's outbox (#456, handover.ts). */
	reportOutbox(options: { count?: number; files?: number }): Promise<void>;
}

export interface AppPlugin {
	addListener(event: 'backButton', listener: (event: { canGoBack: boolean }) => void): Promise<PluginListener>;
	minimizeApp(): Promise<void>;
	exitApp(): Promise<void>;
}

export const shellPlugin = (): ShellPlugin | null => plugin<ShellPlugin>('QinqinShell');
export const appPlugin = (): AppPlugin | null => plugin<AppPlugin>('App');
