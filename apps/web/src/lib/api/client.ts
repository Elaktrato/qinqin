// The session (#377, docs/contracts/auth/session-cookie.json): the token's first half is an HttpOnly cookie the page
// never sees. The page keeps the second half, the session key, under SESSION_KEY: half of the credential (useless
// without the cookie, but never to be logged or put in a URL), and
// sends it as X-Qinqin-Csrf on every request to its own API; while signed out it sends "-", which asks a sign-in for
// the cookie. TOKEN_KEY is where earlier versions kept the bearer token: a token found there is used as a bearer
// until it moves to the cookie (POST /api/auth/session/cookie, Auth.loadMe).
//
// The web app bundled in the Android app (#456, lib/api/origin.ts) is the exception: it reaches its plain-http server
// cross-origin, where no cookie can carry the session, so it signs in with a bearer token kept under TOKEN_KEY, sends
// it as Authorization and never sends X-Qinqin-Csrf (CORS does not allow it; docs/contracts/app-origin/).
import { getLanguage } from '#lib/i18n/index.ts';
import { apiUrl, isBundled } from './origin';
import type { ApiAnswers } from './generated/apiTypes';
import type { AnswerFits, AnswerFitsOne, Differences } from './generated/shape';

export const SESSION_KEY = 'qinqin.sessionKey';
export const TOKEN_KEY = 'qinqin.token';
export const CSRF_HEADER = 'x-qinqin-csrf';
/** The X-Qinqin-Csrf value of a signed-out page: no session, and cookie mode for a sign-in. */
export const NO_SESSION = '-';
/**
 * The resolved interface language (`getLanguage()`, which may be a workspace's own) on every request to the app's own
 * API: the server prefers its glosses in that language where an answer picks one (docs/contracts/i18n/README.md).
 * Never on the Android app's or the add-on's cross-origin requests (CORS does not allow it).
 */
export const INTERFACE_LANGUAGE_HEADER = 'x-qinqin-interface-language';

// ApiError carries the HTTP status of a 4xx/5xx answer and its body, parsed once here: every API error is
// `{error, message}` (docs/contracts/auth/errors.json). `code` is the `error` string, `body` the parsed object;
// both are undefined for a body that is not one (a proxy's HTML page, an old server's text). `message` keeps the
// raw text for logs and the console only: screens show `errorText(err, fallback)` (lib/api/apiErrors.ts).
export class ApiError extends Error {
	status: number;
	/** The catalogue code of a `{error, message}` body. */
	code?: string;
	/** The parsed `{error, message, ...}` body (with members such as attemptsLeft or existingId). */
	body?: Readonly<Record<string, unknown>>;
	/** Seconds from a Retry-After header, when the server sent one. */
	retryAfterSeconds?: number;

	constructor(status: number, message: string, retryAfterSeconds?: number) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
		const body = parseErrorBody(message);
		if (body !== undefined) {
			this.body = body;
			this.code = body.error as string;
		}
		if (retryAfterSeconds !== undefined) this.retryAfterSeconds = retryAfterSeconds;
	}
}

function parseErrorBody(text: string): Record<string, unknown> | undefined {
	if (!text.trimStart().startsWith('{')) return undefined;
	try {
		const body = JSON.parse(text) as unknown;
		if (typeof body !== 'object' || body === null || Array.isArray(body)) return undefined;
		return typeof (body as { error?: unknown }).error === 'string' ? (body as Record<string, unknown>) : undefined;
	} catch {
		return undefined;
	}
}

export interface ApiOptions {
	method?: string;
	body?: unknown;
	/** Send the session (its key; a legacy bearer token). Defaults to true; false sends the request as signed out. */
	auth?: boolean;
	/** Aborts the request. */
	signal?: AbortSignal;
	/** Lets the request outlive the page (a save on pagehide). Bodies over 64 KiB cannot use it. */
	keepalive?: boolean;
}

/**
 * What the app context (lib/context/app.svelte.ts) hears from every request:
 * a 401, a 403 restriction, a 404 workspace_not_found, the headers of every
 * answer (the worker marks a saved copy) and a request that reached nobody.
 * The client imports no state module; the app context installs this while it
 * runs (record 0009).
 */
export interface ApiObserver {
	unauthorized?(): void;
	restricted?(): void;
	workspaceGone?(): void;
	answered?(headers: { get(name: string): string | null }): void;
	unreachable?(): void;
	/** A 503 `maintenance` (#340): its `maintenance` member, the status the banner shows. */
	maintenance?(status: unknown): void;
}

// The tab's one transport has one observer slot, set by the running app context.
let observer: ApiObserver | null = null;

/**
 * setApiObserver installs the observer (null: none) and returns its remover,
 * which clears the slot only while it still holds this observer: a stale app
 * context stopping late never removes a newer one's.
 */
export function setApiObserver(next: ApiObserver | null): () => void {
	observer = next;
	return () => {
		if (observer === next) observer = null;
	};
}

/** The API's 404 code for a workspace that does not exist (any more). */
export const WORKSPACE_GONE_CODE = 'workspace_not_found';

/** True for the 404 `workspace_not_found` (`code` is ApiError.code). */
export function isWorkspaceGoneResponse(status: number, code: string | undefined): boolean {
	return status === 404 && code === WORKSPACE_GONE_CODE;
}

/**
 * True for the 403 body of a restricted session (`password_change_required`, `mfa_enrollment_required`,
 * `terms_acceptance_required`).
 */
export function isRestrictionResponse(status: number, code: string | undefined): boolean {
	return status === 403 && code !== undefined && RESTRICTION_CODES.has(code);
}

const RESTRICTION_CODES: ReadonlySet<string> = new Set([
	'password_change_required',
	'mfa_enrollment_required',
	'terms_acceptance_required'
]);

// Only used when storage refuses the write (blocked or private mode): the
// session then lasts until the tab is closed instead of failing at once.
let memoryKey: string | null = null;
let memoryToken: string | null = null;

function read(key: string): string | null {
	try {
		return typeof localStorage === 'undefined' ? null : localStorage.getItem(key);
	} catch {
		return null;
	}
}

function remove(key: string): void {
	try {
		localStorage.removeItem(key);
	} catch {
		// Storage is unusable; nothing to clear.
	}
}

/** The session key of a cookie session, or null. */
export function getSessionKey(): string | null {
	return memoryKey ?? read(SESSION_KEY);
}

/** The bearer token of a session that has not moved to the cookie yet, or null. */
export function getLegacyToken(): string | null {
	if (getSessionKey() !== null) return null;
	return memoryToken ?? read(TOKEN_KEY);
}

/**
 * getToken names the tab's session: its key, or a legacy bearer token not yet moved to the cookie; null when signed
 * out. It is an identity (two calls agree while the session stays), not a credential to send anywhere.
 */
export function getToken(): string | null {
	return getSessionKey() ?? getLegacyToken();
}

/** setSessionKey stores the key a cookie sign-in answered; a legacy token is forgotten. */
export function setSessionKey(key: string): void {
	memoryToken = null;
	remove(TOKEN_KEY);
	try {
		localStorage.setItem(SESSION_KEY, key);
		memoryKey = null;
	} catch {
		memoryKey = key;
		remove(SESSION_KEY);
	}
}

/**
 * setToken stores a bearer token: the session of the web app bundled in the Android app (#456), or what an earlier
 * version kept (tests set one up). A browser never writes one (#377).
 */
export function setToken(token: string): void {
	memoryKey = null;
	remove(SESSION_KEY);
	try {
		localStorage.setItem(TOKEN_KEY, token);
		memoryToken = null;
	} catch {
		memoryToken = token;
		// Do not leave an older stored token behind to be sent or reloaded.
		remove(TOKEN_KEY);
	}
}

/** clearToken forgets the session (key and legacy token). The cookie is cleared by the server's answers. */
export function clearToken(): void {
	memoryKey = null;
	memoryToken = null;
	remove(SESSION_KEY);
	remove(TOKEN_KEY);
}

/**
 * partitionCredential is the string the service worker digests into the cache partition of a request made under
 * session `token` (a getToken() value): its Authorization value for a legacy bearer, else `Session <key>`
 * (lib/pwa/sw/partition.ts, requestCredential).
 */
export function partitionCredential(token: string): string {
	return getSessionKey() === null && getLegacyToken() === token ? `Bearer ${token}` : `Session ${token}`;
}

/** The session headers of a request to the app's own API (`auth` false: as signed out). */
export function sessionHeaders(path: string, auth = true): Record<string, string> {
	if (!isOwnApiPath(path)) return {};
	if (isBundled()) {
		const token = auth ? getLegacyToken() : null;
		return token !== null ? { authorization: `Bearer ${token}` } : {};
	}
	if (!auth) return { [CSRF_HEADER]: NO_SESSION };
	const key = getSessionKey();
	if (key !== null) return { [CSRF_HEADER]: key };
	const legacy = getLegacyToken();
	return legacy !== null
		? { authorization: `Bearer ${legacy}`, [CSRF_HEADER]: NO_SESSION }
		: { [CSRF_HEADER]: NO_SESSION };
}

/** The interface-language header of a request to the app's own, same-origin API (none from the Android app). */
export function languageHeaders(path: string): Record<string, string> {
	if (!isOwnApiPath(path) || isBundled()) return {};
	const language = getLanguage();
	return language === '' ? {} : { [INTERFACE_LANGUAGE_HEADER]: language };
}

// The bearer token goes only to this app's own API: a same-origin absolute
// path. An absolute URL or a protocol-relative `//host/...` would send the
// token to another origin. The URL parser drops tabs and newlines, so
// `/<tab>/host/...` is protocol-relative too: no control character passes.
export function isOwnApiPath(path: string): boolean {
	if (!path.startsWith('/') || path.startsWith('//') || path.includes('\\')) return false;
	for (let i = 0; i < path.length; i++) {
		const c = path.charCodeAt(i);
		if (c < 0x20 || c === 0x7f) return false;
	}
	return true;
}

/**
 * notifyUnauthorized is what any 401 does: drop the session (when it is still
 * the one the request was sent with, `sentAs`) and tell the auth store. It never navigates: the layout guard (lib/routing/routeAccess.ts) is the
 * single owner of the redirect to /login. api() and the XHR upload helper
 * share it, so a session that drops mid-upload logs out too.
 */
export function notifyUnauthorized(sentAs: string | null = getToken()): void {
	// Another tab replaced the session while this request was out: its new session is not the one that failed.
	if (getToken() !== sentAs) return;
	clearToken();
	observer?.unauthorized?.();
}

/**
 * api performs a same-origin JSON request with the session headers (the
 * session key, or a legacy bearer token) unless `auth` is false. Non-2xx responses throw
 * ApiError; a 401 also clears the token and tells the auth store, and the
 * layout guard (lib/routing/routeAccess.ts) is the one place that navigates to
 * /login — on an auth or open page the user simply stays put.
 */
async function request(path: string, options: ApiOptions): Promise<Response> {
	const sentAs = getToken();
	const headers: Record<string, string> = {
		accept: 'application/json',
		...sessionHeaders(path, options.auth !== false),
		...languageHeaders(path)
	};

	const hasBody = options.body !== undefined;
	// FormData is passed through untouched: the browser must set the
	// multipart content-type itself, including the boundary.
	const isForm = typeof FormData !== 'undefined' && options.body instanceof FormData;
	if (hasBody && !isForm) {
		headers['content-type'] = 'application/json';
	}

	let response: Response;
	try {
		response = await fetch(apiUrl(path), {
			method: options.method ?? (hasBody ? 'POST' : 'GET'),
			headers,
			body: hasBody ? (isForm ? (options.body as FormData) : JSON.stringify(options.body)) : undefined,
			signal: options.signal,
			...(options.keepalive ? { keepalive: true } : {})
		});
	} catch (err) {
		// An abort is the caller's choice, not a lost connection.
		if (!(err instanceof DOMException && err.name === 'AbortError')) observer?.unreachable?.();
		throw err;
	}
	// The worker marks answers it served from its saved copy (offlineState.ts).
	observer?.answered?.(response.headers);

	if (!response.ok) {
		const text = (await response.text()).trim() || response.statusText || `HTTP ${response.status}`;
		const retry = Number.parseInt(response.headers.get('retry-after') ?? '', 10);
		const err = new ApiError(response.status, text, Number.isFinite(retry) && retry > 0 ? retry : undefined);
		notifyErrorAnswer(err, sentAs);
		throw err;
	}
	return response;
}

/**
 * notifyErrorAnswer is what every error answer of the API does, fetched or uploaded by XHR: a 401 drops the token,
 * a 404 workspace_not_found tells the workspace store, a restriction code tells the auth store.
 */
export function notifyErrorAnswer(err: ApiError, sentAs: string | null = getToken()): void {
	if (err.status === 401) notifyUnauthorized(sentAs);
	if (isWorkspaceGoneResponse(err.status, err.code)) observer?.workspaceGone?.();
	if (isRestrictionResponse(err.status, err.code)) observer?.restricted?.();
	if (isMaintenanceResponse(err.status, err.code)) observer?.maintenance?.(err.body?.maintenance);
}

/** True for the 503 `maintenance` (#340): the server refused a write while in maintenance; nothing was stored. */
export function isMaintenanceResponse(status: number, code: string | undefined): boolean {
	return status === 503 && code === 'maintenance';
}

/** A route of the server's route table, by its pattern ('GET /api/lookup'): what api() may name (#458). */
export type ApiRoute = keyof ApiAnswers;

/**
 * The routes whose answer is one of several by what the request asks: the text import answers a preview, the book or
 * the lines (`preview`, `lines` in the form); the Anki routes share one handler; an invite with a group answers the
 * group's links; emailed codes turned on answer a confirmation, turned off the setting. A call names the route and reads the
 * alternative its request asks for (AnswerFitsOne); every other route's call reads every alternative.
 */
export type AnswerByRequest =
	| 'POST /api/account/mfa/email'
	| 'POST /api/admin/invites'
	| 'POST /api/import/anki'
	| 'POST /api/import/anki/preview'
	| 'POST /api/library/import';

/**
 * The path argument of api(): a string, and when the call names its route, only while the answer type has the
 * shape of the Go answer (generated/apiTypes.ts). A mismatch names the members that differ in the type error.
 */
export type ApiPath<T, R extends ApiRoute | undefined> = R extends ApiRoute
	? (R extends AnswerByRequest ? AnswerFitsOne<T, ApiAnswers[R]> : AnswerFits<T, ApiAnswers[R]>) extends true
		? string
		: { 'the answer type differs from the Go answer': Differences<T, ApiAnswers[R]> }
	: string;

/**
 * api fetches path and parses its JSON answer as T. The second type argument names the route the call reaches
 * (`api<Answer, 'GET /api/lookup'>(...)`); the type check then holds T to the Go handler's answer, so a Go
 * change fails the build instead of the client (#458).
 */
export async function api<T, R extends ApiRoute | undefined = undefined>(
	path: ApiPath<T, R>,
	options: ApiOptions = {}
): Promise<T> {
	const response = await request(path as string, options);
	if (response.status === 204) {
		return undefined as T;
	}

	const text = await response.text();
	return (text ? JSON.parse(text) : undefined) as T;
}

/**
 * apiBlob is api() for a binary body (a photo): the same session,
 * 401 and workspace-gone handling, but the response comes back as a Blob.
 */
export async function apiBlob(path: string, options: ApiOptions = {}): Promise<Blob> {
	const response = await request(path, options);
	return response.blob();
}

/** What a screen may read of an API error: its code and the attempts left of a one-time code. */
export interface ApiErrorInfo {
	error: string;
	attemptsLeft?: number;
}

/**
 * apiErrorBody is the code (and attemptsLeft) of an ApiError's `{error, message}` body; null for any other error
 * or a body that is not one. The English `message` is not handed out: screens show the code's text (#168).
 */
export function apiErrorBody(err: unknown): ApiErrorInfo | null {
	if (!(err instanceof ApiError) || err.body === undefined || err.code === undefined) return null;
	const out: ApiErrorInfo = { error: err.code };
	if (typeof err.body.attemptsLeft === 'number') out.attemptsLeft = err.body.attemptsLeft;
	return out;
}
