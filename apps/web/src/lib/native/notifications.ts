// Local notifications: the API the reminders (#137-#139) build on. Permission (Android 13), schedule and cancel
// by id with a title, a body, a time, a channel and an in-app route a tap opens. Implemented by the shell's own
// plugin (AlarmManager + NotificationCompat, no Google services); nothing happens in a browser.
// Android may deliver a scheduled notification minutes late (inexact alarms, plan 2026-11-25-native-features).
import { routeHref } from './incoming';
import { plugin } from './shell';

/** One notification as the plugin takes it. */
interface NativeNotification {
	id: number;
	title: string;
	body?: string;
	at: number;
	channel: { id: string; name: string };
	route?: string;
}

export interface NotificationsPlugin {
	permission(): Promise<{ state: string }>;
	requestPermission(): Promise<{ state: string }>;
	schedule(options: NativeNotification): Promise<void>;
	/**
	 * The whole planned set (#594): only the alarms that changed are cancelled or armed; a notification already shown
	 * is dismissed unless `items` still has its id (it has fired, `items` holds future slots: in practice all go).
	 * Missing in an app from before it (Capacitor answers UNIMPLEMENTED).
	 */
	replaceAll(options: {
		items: NativeNotification[];
	}): Promise<{ armed: number; removed: number; kept: number; dismissed: number }>;
	cancel(options: { id: number }): Promise<void>;
	cancelAll(): Promise<void>;
	pending(): Promise<{ ids: number[] }>;
}

export type NotificationPermission = 'granted' | 'denied' | 'prompt' | 'unsupported';

export interface LocalNotification {
	/** A non-negative integer you choose; scheduling the same id again replaces the earlier one. */
	id: number;
	title: string;
	body?: string;
	/** When to show it (a future time). */
	at: Date | number;
	/** The Android channel (the person can mute it in system settings): a short id and a name in the interface language. */
	channel: { id: string; name: string };
	/** An in-app path a tap opens (`/study`). */
	route?: string;
}

const shell = (): NotificationsPlugin | null => plugin<NotificationsPlugin>('QinqinNotifications');

/** notificationsAvailable: whether this device can show local notifications from the app (the Android shell). */
export function notificationsAvailable(): boolean {
	return shell() !== null;
}

function asState(s: string): NotificationPermission {
	return s === 'granted' || s === 'denied' || s === 'prompt' ? s : 'denied';
}

/** The shell's notification permission; 'unsupported' in a browser or when asking fails. */
export async function notificationPermission(): Promise<NotificationPermission> {
	const s = shell();
	if (s === null) return 'unsupported';
	try {
		return asState((await s.permission()).state);
	} catch {
		return 'unsupported';
	}
}

/** requestNotificationPermission shows Android's permission dialog (once; later it only reports). */
export async function requestNotificationPermission(): Promise<NotificationPermission> {
	const s = shell();
	if (s === null) return 'unsupported';
	try {
		return asState((await s.requestPermission()).state);
	} catch {
		return 'unsupported';
	}
}

/** The plugin's form of a notification; null when it would be refused (invalid, in the past). */
function nativeOf(n: LocalNotification, now: number): NativeNotification | null {
	const at = n.at instanceof Date ? n.at.getTime() : n.at;
	const route = n.route === undefined ? undefined : routeHref(n.route);
	if (
		!Number.isSafeInteger(n.id) ||
		n.id < 0 ||
		n.id > 2147483647 ||
		n.title.trim() === '' ||
		!Number.isFinite(at) ||
		at <= now ||
		!/^[A-Za-z0-9_.-]{1,40}$/.test(n.channel.id) ||
		route === null
	) {
		return null;
	}
	return {
		id: n.id,
		title: n.title,
		...(n.body ? { body: n.body } : {}),
		at,
		channel: n.channel,
		...(route ? { route } : {})
	};
}

/** scheduleNotification schedules one; false when it was refused (invalid, in the past, no shell). */
export async function scheduleNotification(n: LocalNotification): Promise<boolean> {
	const s = shell();
	if (s === null) return false;
	const native = nativeOf(n, Date.now());
	if (native === null) return false;
	try {
		await s.schedule(native);
		return true;
	} catch {
		return false;
	}
}

/** The answer of a call an older app does not have: Capacitor rejects it with the code UNIMPLEMENTED. */
function unimplemented(err: unknown): boolean {
	return (err as { code?: unknown } | null)?.code === 'UNIMPLEMENTED';
}

/**
 * replaceAllNotifications makes `list` the whole set of scheduled notifications in one call (#594): the shell
 * cancels and arms only what changed, and dismisses every shown notification whose id `list` does not have (record
 * 0011: nothing rather than old counts). Invalid and past entries are
 * left out, as scheduleNotification refuses them. 'unsupported' outside the shell and in an app from before the
 * call (the caller cancels and schedules one by one instead); 'failed' when the shell refused it.
 */
export async function replaceAllNotifications(
	list: LocalNotification[]
): Promise<'replaced' | 'unsupported' | 'failed'> {
	const s = shell();
	if (s === null || typeof s.replaceAll !== 'function') return 'unsupported';
	const now = Date.now();
	const items = list.map((n) => nativeOf(n, now)).filter((n): n is NativeNotification => n !== null);
	try {
		await s.replaceAll({ items });
		return 'replaced';
	} catch (err) {
		return unimplemented(err) ? 'unsupported' : 'failed';
	}
}

/** Cancels a scheduled notification; does nothing in a browser and never throws. */
export async function cancelNotification(id: number): Promise<void> {
	await Promise.resolve(shell()?.cancel({ id })).catch(() => undefined);
}

/** Cancels every scheduled notification; does nothing in a browser and never throws. */
export async function cancelAllNotifications(): Promise<void> {
	await Promise.resolve(shell()?.cancelAll()).catch(() => undefined);
}

/** pendingNotifications: the ids scheduled and not yet shown. */
export async function pendingNotifications(): Promise<number[]> {
	try {
		return (await shell()?.pending())?.ids ?? [];
	} catch {
		return [];
	}
}
