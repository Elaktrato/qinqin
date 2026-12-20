// The Android app's updater (#731): the shell asks GitHub for the newest release (at most once a day, only while
// "Check for app updates" is on), downloads it, checks it and lets Android ask the person to install it. The shell
// decides all of that (QinqinUpdate, apps/android/android/app/src/updater/); this door only reads its status and passes
// the person's taps on. Everything answers null in a browser, in an older app and in a store build (no plugin).
import { isShell } from './shell';

export type AppUpdatePhase = 'idle' | 'checking' | 'downloading' | 'installing';
/** What went wrong with the last Update: the shell's codes (Updater.java). */
export type AppUpdateError = 'network' | 'sha' | 'certificate' | 'apk' | 'space' | 'install' | 'cancelled';

export interface AppUpdateRelease {
	/** The version without its v. */
	version: string;
	/** The release notes, plain text, at most 16 KiB. */
	notes: string;
	/** The release's page on GitHub. */
	page: string;
}

export interface AppUpdateStatus {
	/** "Check for app updates". */
	enabled: boolean;
	/** The installed app's version. */
	installed: string | null;
	/** When an answer was last read (epoch ms), null when never. */
	checkedAt: number | null;
	/** The newer release the last answer named, or null. */
	available: AppUpdateRelease | null;
	/** Whether the notice shows: an update the person did not put off with Later. */
	notice: boolean;
	phase: AppUpdatePhase;
	/** The download's progress, 0 to 100. */
	progress: number;
	error: AppUpdateError | null;
	/** Whether Android lets qinqin install apps ("Install unknown apps"). */
	canInstall: boolean;
}

interface UpdatePlugin {
	status(): Promise<unknown>;
	check(options: { force: boolean }): Promise<unknown>;
	setEnabled(options: { on: boolean }): Promise<unknown>;
	dismiss(options: { version: string }): Promise<unknown>;
	update(): Promise<unknown>;
	allowInstalls(): Promise<void>;
}

/** What the rest of the web app uses (lib/pwa/appUpdate.svelte.ts); tests pass their own. */
export interface AppUpdateDoor {
	status(): Promise<AppUpdateStatus | null>;
	check(force?: boolean): Promise<AppUpdateStatus | null>;
	setEnabled(on: boolean): Promise<AppUpdateStatus | null>;
	dismiss(version: string): Promise<AppUpdateStatus | null>;
	update(): Promise<AppUpdateStatus | null>;
	allowInstalls(): Promise<void>;
}

const PLUGIN = 'QinqinUpdate';
const RELEASES = 'https://github.com/Elaktrato/qinqin/releases/';
const PHASES: readonly AppUpdatePhase[] = ['idle', 'checking', 'downloading', 'installing'];
const ERRORS: readonly AppUpdateError[] = ['network', 'sha', 'certificate', 'apk', 'space', 'install', 'cancelled'];
const MAX_NOTES = 16_384;
const VERSION = /^\d+\.\d+\.\d+$/;

interface CapacitorWithPlugins {
	/** Whether the shell registered a native plugin of this name (the updater is optional). */
	isPluginAvailable?: (name: string) => boolean;
	Plugins?: Record<string, unknown>;
}

function updatePlugin(): UpdatePlugin | null {
	if (!isShell()) return null;
	const cap = (window as unknown as { Capacitor?: CapacitorWithPlugins }).Capacitor;
	const listed = cap?.Plugins?.[PLUGIN];
	const available = cap?.isPluginAvailable?.(PLUGIN) ?? listed !== undefined;
	return available && listed !== undefined ? (listed as UpdatePlugin) : null;
}

function isRecord(v: unknown): v is Record<string, unknown> {
	return typeof v === 'object' && v !== null && !Array.isArray(v);
}

function release(v: unknown): AppUpdateRelease | null {
	if (!isRecord(v) || typeof v.version !== 'string' || !VERSION.test(v.version)) return null;
	const page =
		typeof v.page === 'string' && v.page.startsWith(RELEASES) && !/[\s"<>\\]/.test(v.page)
			? v.page
			: `${RELEASES}tag/v${v.version}`;
	const notes = typeof v.notes === 'string' ? v.notes.slice(0, MAX_NOTES) : '';
	return { version: v.version, notes, page };
}

/** parseAppUpdateStatus reads the shell's answer; null for a build that never checks, or no status at all. */
export function parseAppUpdateStatus(raw: unknown): AppUpdateStatus | null {
	if (!isRecord(raw) || raw.active !== true) return null;
	const available = release(raw.available);
	const progress = typeof raw.progress === 'number' && Number.isFinite(raw.progress) ? raw.progress : 0;
	return {
		enabled: raw.enabled !== false,
		installed: typeof raw.installed === 'string' ? raw.installed : null,
		checkedAt: typeof raw.checkedAt === 'number' && Number.isFinite(raw.checkedAt) ? raw.checkedAt : null,
		available,
		notice: available !== null && raw.notice === true,
		phase: PHASES.includes(raw.phase as AppUpdatePhase) ? (raw.phase as AppUpdatePhase) : 'idle',
		progress: Math.max(0, Math.min(100, Math.round(progress))),
		error: ERRORS.includes(raw.error as AppUpdateError) ? (raw.error as AppUpdateError) : null,
		canInstall: raw.canInstall === true
	};
}

async function ask(run: (p: UpdatePlugin) => Promise<unknown>): Promise<AppUpdateStatus | null> {
	const p = updatePlugin();
	if (p === null) return null;
	try {
		return parseAppUpdateStatus(await run(p));
	} catch {
		return null;
	}
}

/** The updater's status now. */
export const appUpdateStatus = (): Promise<AppUpdateStatus | null> => ask((p) => p.status());
/** Asks GitHub when it is due (the shell decides); `force` counts only in the emulator's test build. */
export const checkAppUpdate = (force = false): Promise<AppUpdateStatus | null> => ask((p) => p.check({ force }));
/** "Check for app updates" on or off. Off, the app sends nothing. */
export const setAppUpdateChecks = (on: boolean): Promise<AppUpdateStatus | null> => ask((p) => p.setEnabled({ on }));
/** "Later": the notice stays hidden until a newer version. */
export const dismissAppUpdate = (version: string): Promise<AppUpdateStatus | null> =>
	ask((p) => p.dismiss({ version }));
/** Update: download, check, and Android's install prompt. */
export const startAppUpdate = (): Promise<AppUpdateStatus | null> => ask((p) => p.update());

/** Opens Android's "Install unknown apps" setting for qinqin. */
export async function allowAppInstalls(): Promise<void> {
	try {
		await updatePlugin()?.allowInstalls();
	} catch {
		// nothing to open
	}
}

/** appUpdateDoor: the door, or null where there is no updater (a browser, an older app, a store build). */
export function appUpdateDoor(): AppUpdateDoor | null {
	if (updatePlugin() === null) return null;
	return {
		status: appUpdateStatus,
		check: checkAppUpdate,
		setEnabled: setAppUpdateChecks,
		dismiss: dismissAppUpdate,
		update: startAppUpdate,
		allowInstalls: allowAppInstalls
	};
}
