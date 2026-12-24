// The HTTP API as the fixture and the assertions use it: from Node, never
// through the browser, so a browser that is offline does not affect it.

import { randomBytes, randomInt } from 'node:crypto';

export class Api {
	constructor(
		readonly base: string,
		readonly token: string
	) {}

	async call<T>(method: string, path: string, body?: unknown): Promise<T> {
		const res = await fetch(this.base + path, {
			method,
			headers: {
				authorization: `Bearer ${this.token}`,
				...(body === undefined || body instanceof FormData ? {} : { 'content-type': 'application/json' })
			},
			body: body === undefined ? undefined : body instanceof FormData ? body : JSON.stringify(body)
		});
		const text = await res.text();
		if (!res.ok) throw new Error(`${method} ${path}: ${res.status} ${text}`);
		return (text === '' ? null : JSON.parse(text)) as T;
	}

	get<T>(path: string): Promise<T> {
		return this.call<T>('GET', path);
	}

	post<T>(path: string, body?: unknown): Promise<T> {
		return this.call<T>('POST', path, body);
	}

	/** Every event of a workspace (GET /api/events pages, events/page.json). */
	async events(workspaceId: number): Promise<StoredEvent[]> {
		const out: StoredEvent[] = [];
		let path = `/api/events?limit=500&workspace=${workspaceId}`;
		for (;;) {
			const page = await this.get<{ events: StoredEvent[]; more: boolean; next: string | null }>(path);
			out.push(...page.events);
			if (!page.more || !page.next) return out;
			path = `/api/events?page=${encodeURIComponent(page.next)}&workspace=${workspaceId}`;
		}
	}

	/** The review events the server holds for a workspace. */
	async reviews(workspaceId: number): Promise<ReviewEvent[]> {
		return (await this.events(workspaceId)).filter((e): e is ReviewEvent => e.type === 'review');
	}
}

export interface StoredEvent {
	id: string;
	workspaceId: number;
	ts: string;
	type: string;
	payload: unknown;
}

export interface ReviewEvent extends StoredEvent {
	type: 'review';
	payload: { cardId: string; mode: string; grade: number; meta?: Record<string, unknown>; replaces?: string };
}

/** randomAddress: a random 10.x.y.z address (z from 1 to 254), so each sign-in has a rate-limit bucket of its own. */
function randomAddress(): string {
	const [a, b] = randomBytes(2);
	return `10.${a}.${b}.${1 + randomInt(254)}`;
}

/** Signs in through the API, from an address of its own (X-Forwarded-For; the server trusts loopback). */
export async function login(base: string, username: string, password: string): Promise<string> {
	const address = randomAddress();
	const res = await fetch(`${base}/api/auth/login`, {
		method: 'POST',
		headers: { 'content-type': 'application/json', 'x-forwarded-for': address },
		body: JSON.stringify({ username, password, deviceName: 'e2e' })
	});
	const body = (await res.json()) as { status?: string; token?: string };
	if (!res.ok || body.status !== 'ok' || !body.token)
		throw new Error(`login ${username}: ${res.status} ${JSON.stringify(body)}`);
	return body.token;
}

const CROCKFORD = '0123456789ABCDEFGHJKMNPQRSTVWXYZ';

/** A ULID for a given time (event ids are ULIDs). */
export function ulid(time: number): string {
	let head = '';
	let t = time;
	for (let i = 0; i < 10; i++) {
		head = CROCKFORD[t % 32] + head;
		t = Math.floor(t / 32);
	}
	let tail = '';
	for (const byte of randomBytes(16)) tail += CROCKFORD[byte % 32];
	return head + tail;
}

/**
 * A browser session (#377, docs/contracts/auth/session-cookie.json): a cookie-mode sign-in from Node. The page gets
 * the HttpOnly cookie and keeps only the session key, exactly as a sign-in in the browser leaves it. It is a session
 * of its own, so an Api of the same user keeps working.
 */
export interface BrowserSession {
	cookie: { name: string; value: string };
	key: string;
}

export async function browserSession(base: string, username: string, password: string): Promise<BrowserSession> {
	const address = randomAddress();
	const res = await fetch(`${base}/api/auth/login`, {
		method: 'POST',
		headers: { 'content-type': 'application/json', 'x-forwarded-for': address, 'x-qinqin-csrf': '-' },
		body: JSON.stringify({ username, password, deviceName: 'e2e browser' })
	});
	const body = (await res.json()) as { status?: string; session?: string };
	const line = res.headers.get('set-cookie') ?? '';
	const [pair] = line.split(';');
	const eq = pair.indexOf('=');
	if (!res.ok || !body.session || eq < 0)
		throw new Error(`browser sign-in ${username}: ${res.status} ${JSON.stringify(body)}`);
	return { cookie: { name: pair.slice(0, eq), value: pair.slice(eq + 1) }, key: body.session };
}

/** The storage state of a browser signed in with `session` at `origin` (the cookie and the session key). */
export function sessionStorageState(origin: string, session: BrowserSession) {
	return {
		cookies: [
			{
				...session.cookie,
				domain: new URL(origin).hostname,
				path: '/',
				expires: -1,
				httpOnly: true,
				secure: false,
				sameSite: 'Strict' as const
			}
		],
		// The session key first (signedInState reads it there); the mark that Setup was offered keeps Home from
		// opening it for an account not made on the sign-up page (lib/starter/setupNext.ts).
		origins: [
			{
				origin,
				localStorage: [
					{ name: 'qinqin.sessionKey', value: session.key },
					{ name: 'qinqin.setupOffered.*', value: '1' }
				]
			}
		]
	};
}

/** A cookie-mode sign-in made into a storage state, for `browser.newContext({ storageState })`. */
export async function sessionState(origin: string, username: string, password: string) {
	return sessionStorageState(origin, await browserSession(origin, username, password));
}

/** Signs a page's browser in as another user: its cookie replaces the context's, its key is set before every load. */
export async function signInPage(
	page: {
		context(): { addCookies(c: ReturnType<typeof sessionStorageState>['cookies']): Promise<void> };
		addInitScript(fn: (key: string) => void, arg: string): Promise<unknown>;
	},
	origin: string,
	username: string,
	password: string
): Promise<void> {
	const state = await sessionState(origin, username, password);
	await page.context().addCookies(state.cookies);
	await page.addInitScript(
		(key) => localStorage.setItem('qinqin.sessionKey', key),
		state.origins[0].localStorage[0].value
	);
}
