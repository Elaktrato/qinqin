// Home's own setup, held for the session (#290): the stored layout and the
// widget options are read once, answered from memory on the next visit and
// refreshed behind it; a save on this device updates the held copy. A device
// copy per user (localStorage `qinqin.home.v1.<user>`) gives a warm start
// after a reload or in the Android app (the layout, the options and, #485, the
// last value of the Home widgets that keep one); it is only ever read for its own user
// and is removed at sign-out (context/session.svelte.ts). An answer that lands
// after the session ended is not kept (record 0009).

import type { Session } from '#lib/context/session.svelte.ts';
import { loadLayout, parseLayout, serializeLayout } from './layout';
import {
	loadWidgetOptions,
	parseWidgetOptions,
	withHeatmapLayout,
	type HeatmapLayout,
	type WidgetOptions
} from './options';

export const HOME_COPY_PREFIX = 'qinqin.home.v1.';

/** How many scopes (workspaces) a widget keeps on the device: the most recently shown ones. */
export const KEPT_SCOPES = 8;

interface KeptScope {
	scope: string;
	value: unknown;
}

interface DeviceCopy {
	layout?: unknown;
	options?: unknown;
	/**
	 * The last values of each widget kept on the device (#485), newest first, one per scope (workspace): a start
	 * shows the one of the workspace it opens, and switching to another workspace shows that one's at once.
	 */
	held?: Record<string, KeptScope[]>;
}

function copyKey(session: Session): string | null {
	return session.user === null ? null : `${HOME_COPY_PREFIX}${session.user}`;
}

function readCopy(session: Session): DeviceCopy | null {
	const key = copyKey(session);
	if (key === null) return null;
	try {
		const raw = session.deps.local()?.getItem(key);
		const parsed: unknown = raw == null ? null : JSON.parse(raw);
		return typeof parsed === 'object' && parsed !== null && !Array.isArray(parsed) ? (parsed as DeviceCopy) : null;
	} catch {
		return null;
	}
}

function writeCopy(session: Session, change: DeviceCopy): void {
	const key = copyKey(session);
	if (key === null || !session.alive) return;
	try {
		session.deps.local()?.setItem(key, JSON.stringify({ ...readCopy(session), ...change }));
	} catch {
		// Storage full or denied: the session's copy still holds it.
	}
}

/** heldLayout: the layout this session (or this user's device copy) holds, or null when none was read yet. */
export function heldLayout(session: Session): { ids: string[] | null } | null {
	const home = session.caches.home;
	if (home.layout === null) {
		const copy = readCopy(session);
		// The copy stores the row as written (null: no stored layout, the default).
		if (copy !== null && 'layout' in copy)
			home.layout = { ids: copy.layout === null ? null : parseLayout(copy.layout) };
	}
	return home.layout;
}

/** heldOptions: the widget options this session (or this user's device copy) holds, or null. */
export function heldOptions(session: Session): WidgetOptions | null {
	const home = session.caches.home;
	if (home.options === null) {
		const copy = readCopy(session);
		if (copy !== null && 'options' in copy) home.options = parseWidgetOptions(copy.options);
	}
	return home.options;
}

/** refreshLayout reads the stored layout and holds it. Errors reject and keep what is held. */
export async function refreshLayout(session: Session): Promise<string[] | null> {
	const ids = await loadLayout();
	rememberLayout(session, ids);
	return ids;
}

/** refreshOptions reads the widget options and holds them. Errors reject and keep what is held. */
export async function refreshOptions(session: Session): Promise<WidgetOptions> {
	const options = await loadWidgetOptions();
	if (session.alive) {
		session.caches.home.options = options;
		writeCopy(session, { options: options.row });
	}
	return options;
}

/** rememberLayout holds a layout this device saved (or read): null is the default. */
export function rememberLayout(session: Session, ids: readonly string[] | null): void {
	if (!session.alive) return;
	session.caches.home.layout = { ids: ids === null ? null : [...ids] };
	writeCopy(session, { layout: ids === null ? null : serializeLayout(ids) });
}

/** rememberHeatmapLayout holds the heatmap layout this device saved. */
export function rememberHeatmapLayout(session: Session, layout: HeatmapLayout): void {
	if (!session.alive) return;
	const row = withHeatmapLayout(heldOptions(session)?.row ?? null, layout);
	session.caches.home.options = parseWidgetOptions(row);
	writeCopy(session, { options: row });
}

/** The kept scopes of one widget, newest first (an older copy held one scope as a plain object). */
function keptScopes(copy: DeviceCopy | null, widget: string): KeptScope[] {
	const raw: unknown = copy?.held?.[widget];
	const list: unknown[] = Array.isArray(raw) ? raw : raw === undefined || raw === null ? [] : [raw];
	return list.filter(
		(k): k is KeptScope => typeof k === 'object' && k !== null && typeof (k as KeptScope).scope === 'string'
	);
}

/**
 * keptValue: the value `widget` last showed for `scope` on this device for this user (#485), or undefined. Only for
 * the widgets that keep one (widgetLoad.svelte.ts KEPT_ON_DEVICE): a start, or a switch to another workspace, shows it
 * before their first answer.
 */
export function keptValue(session: Session, widget: string, scope: string): unknown {
	return keptScopes(readCopy(session), widget).find((k) => k.scope === scope)?.value;
}

/** keepValue keeps the value `widget` shows for `scope` on the device (the last KEPT_SCOPES scopes per widget). */
export function keepValue(session: Session, widget: string, scope: string, value: unknown): void {
	const copy = readCopy(session);
	const held = typeof copy?.held === 'object' && copy.held !== null ? copy.held : {};
	const others = keptScopes(copy, widget).filter((k) => k.scope !== scope);
	writeCopy(session, { held: { ...held, [widget]: [{ scope, value }, ...others].slice(0, KEPT_SCOPES) } });
}

/** forgetHomeCopies removes every device copy (the sign-out). */
export function forgetHomeCopies(storage: Storage | null): void {
	if (storage === null) return;
	try {
		const keys: string[] = [];
		for (let i = 0; i < storage.length; i++) {
			const key = storage.key(i);
			if (key?.startsWith(HOME_COPY_PREFIX)) keys.push(key);
		}
		for (const key of keys) storage.removeItem(key);
	} catch {
		// Nothing to remove.
	}
}
