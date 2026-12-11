// The whole app is a client-side SPA served by the Go binary: no server
// rendering, no prerendering, so every route is an entry into the router.
// Auth is client-only too: the layout hydrates the session (`qinqin.sessionKey`,
// a legacy `qinqin.token`) from localStorage in onMount, which only runs with SSR off.
export const ssr = false;
export const prerender = false;

import { getLanguage, loadCatalogue } from '#lib/i18n/index.ts';
import { applyDocumentLanguage, beginStart, startupLanguage } from '#lib/i18n/interfaceLanguage.ts';
import { getToken } from '#lib/api/client.ts';
import { rememberedWorkspace } from '#lib/workspace/workspaces.svelte.ts';
import { applyStartupTheme } from '#lib/theme/apply.ts';

function storage(): Storage | null {
	try {
		return typeof localStorage === 'undefined' ? null : localStorage;
	} catch {
		return null;
	}
}

function sessionStorageOrNull(): Storage | null {
	try {
		return typeof sessionStorage === 'undefined' ? null : sessionStorage;
	} catch {
		return null;
	}
}

/**
 * Before the app mounts: the interface catalogue (signed out the browser's languages; signed in the mirrored
 * language of the remembered workspace, else of the account, so the first paint and an offline start need no
 * request) and `<html lang>`/`dir`. When `me` and the workspaces bring another language, the layout reloads once
 * (lib/i18n/interfaceLanguage.ts followInterfaceLanguage).
 */
export async function load(): Promise<Record<string, never>> {
	// The theme first: the last tokens of this device or the compiled-in
	// qinqin Day/Night (app.html already painted the stored ones before any module).
	applyStartupTheme();
	const store = storage();
	// Signed in: a session (#377: the session key of a cookie session, or a legacy bearer token not moved yet). Read
	// as signed out, a start would always open in the browser's language (#484).
	const signedIn = getToken() !== null;
	const browser = typeof navigator === 'undefined' ? [] : (navigator.languages ?? [navigator.language]);
	await loadCatalogue(startupLanguage({ signedIn, storage: store, browser, workspace: rememberedWorkspace(store) }));
	if (typeof document !== 'undefined') applyDocumentLanguage(document.documentElement, getLanguage());
	beginStart(sessionStorageOrNull());
	return {};
}
