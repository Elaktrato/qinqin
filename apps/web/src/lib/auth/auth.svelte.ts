// The tab's auth state (record 0009): the session (its key, docs/contracts/auth/session-cookie.json; or a legacy
// bearer token not yet moved to the cookie) and the user it belongs to, a runes class owned by the app context (lib/context/app.svelte.ts). The
// app context follows it: a session exists while a token does and ends when it
// goes, or when another user signs in under this tab.

import { UserError } from '#lib/api/userError.ts';
import { browserLanguages, resolveInterfaceLanguage, writeMirror } from '#lib/i18n/interfaceLanguage.ts';
import { hasSession, stepFor, type LoginStep, type MfaChallenge } from '#lib/account/loginFlow.ts';
import { emailLoginVerify, mfaStep, type LoginBody } from '#lib/api/mfa.ts';
import { cleanupPartitions, forgetSession, ownPartition } from '#lib/pwa/partitions.ts';
import { clearPackages } from '#lib/packages/store.ts';
import { forgetPersonalOffline } from '#lib/offline/db.ts';
import { clearReceipts } from '#lib/pwa/prepareOffline.ts';
import { browserPushEnv, forgetThisDevice } from '#lib/pwa/push.ts';
import {
	ApiError,
	SESSION_KEY,
	TOKEN_KEY,
	clearToken,
	getLegacyToken,
	getToken,
	setSessionKey,
	setToken
} from '#lib/api/client.ts';
import { isBundled } from '#lib/api/origin.ts';
import type { AppDeps } from '#lib/context/deps.ts';
import type { SessionEndReason } from '#lib/context/session.svelte.ts';

/** Why a session may not use the whole app yet; null for a full session. */
export type Restriction = 'password_change' | 'mfa_enrollment' | 'terms_acceptance';

/** What registering led to: an account (signed in), or a sign-up waiting for approval (#321). */
export type RegisterResult = { kind: 'created'; user: User } | { kind: 'pending' };

export interface User {
	id: number;
	username: string;
	admin: boolean;
	email: string | null;
	emailVerified: boolean;
	mustChangePassword: boolean;
	createdAt: string;
	/** Only `GET /api/auth/me` sends it: "" or a Restriction. */
	restriction?: '' | Restriction;
	/** Only `me`: whether the change-password form must ask for the current password. */
	needsCurrentPassword?: boolean;
	/** Only `me`: which second factors the account has. */
	mfa?: { totp: boolean; email: boolean; recoveryCodesLeft: number; passkeys?: number };
	/**
	 * Only `me`: the account's sign-in asks for an emailed code, so a sensitive change is confirmed with one too
	 * (#424, lib/account/ownCode.ts).
	 */
	emailStep?: boolean;
	/** Only `me`: the interface language setting ('' = follow the browser; absent on older servers). */
	interfaceLanguage?: string;
	/** Only `me`: the profile picture's path, or null (docs/contracts/auth/avatar.json). */
	avatarUrl?: string | null;
	/** Only `me`: false for an account made through a sign-in provider until it sets a password (#337). */
	hasPassword?: boolean;
}

export interface AuthState {
	token: string | null;
	user: User | null;
}

/** What a sign-in attempt came to: a session, or a second step to answer first. */
export type SignInResult = { kind: 'session'; user: User; step: LoginStep } | { kind: 'mfa'; mfa: MfaChallenge };

export type AuthDeps = Pick<AppDeps, 'api' | 'local' | 'session' | 'window' | 'saved'>;

/** Called with every new state; `reason` names why a session ends when it does. */
export type AuthListener = (state: AuthState, reason: SessionEndReason | undefined) => void;

const SIGNED_OUT: AuthState = { token: null, user: null };

/** The tab's auth state (record 0009): the session key and its user. */
export class Auth {
	readonly #deps: AuthDeps;
	readonly #listener: AuthListener;
	#state = $state.raw<AuthState>(SIGNED_OUT);
	// True while the user is the saved `me` restore() took, until `me` itself (or any other state) replaces it.
	#restored = $state(false);

	constructor(deps: AuthDeps, listener: AuthListener) {
		this.#deps = deps;
		this.#listener = listener;
	}

	get state(): AuthState {
		return this.#state;
	}

	get token(): string | null {
		return this.#state.token;
	}

	get user(): User | null {
		return this.#state.user;
	}

	/**
	 * Whether the user is still the saved copy of `me` the start took (restore, #485), not the server's answer: its
	 * settings may be older than a change made just before a reload (the interface language), so nothing that reloads
	 * the page decides on it.
	 */
	get restored(): boolean {
		return this.#restored;
	}

	/** The restriction of the current session (from `me`), or null. */
	get restriction(): Restriction | null {
		return this.#state.user?.restriction || null;
	}

	/**
	 * set replaces the state as `me` (or a sign-out) left it; the app context
	 * follows. A user other than the session's ends it (`switched`).
	 */
	set(next: AuthState, reason?: SessionEndReason): void {
		this.#state = next;
		this.#restored = false;
		this.#listener(next, reason);
	}

	/** expire: a 401 ended the session (the client already dropped the token). */
	expire(): void {
		// The session ended without a sign-out: on a shared browser the old account's pushes must not go on. The
		// server DELETE needs the token that is gone (best effort: it may answer 401), but the browser's own
		// subscription is dropped and the remembered id forgotten, so the server's row is pruned at its next push.
		forgetThisDevice({ api: this.#deps.api, env: browserPushEnv(), user: this.user?.id ?? null });
		this.set(SIGNED_OUT, 'expired');
		this.#forgetOfflineCopies();
	}

	/**
	 * restricted: a 403 named a restriction, so the session changed under us
	 * (an admin forced a password change): reload `me` so the layout guard moves
	 * it. Already known to be restricted: nothing to learn. The current token is
	 * passed as `known`, so the user is not blanked while `me` is in flight.
	 */
	restricted(): void {
		const current = this.#state.token;
		if (current === null || this.restriction !== null) return;
		void this.loadMe(current).catch(() => undefined);
	}

	/**
	 * followTabs: another tab signed in, out or as someone else. localStorage
	 * holds the one session key (the cookie is shared too), so this tab follows at once (a stale tab would
	 * otherwise act, and send queued reviews, as the user it last knew).
	 * Returns the unsubscribe.
	 */
	followTabs(): () => void {
		const target = this.#deps.window;
		if (target === null) return () => undefined;
		const onStorage = (event: Event): void => {
			const key = (event as StorageEvent).key;
			if (key !== SESSION_KEY && key !== TOKEN_KEY && key !== null) return;
			const stored = getToken();
			if (stored === this.#state.token) return;
			if (stored === null) {
				this.set(SIGNED_OUT);
				return;
			}
			void this.loadMe().catch(() => undefined);
		};
		target.addEventListener('storage', onStorage);
		return () => target.removeEventListener('storage', onStorage);
	}

	/**
	 * restore: the start (#485). The user this session's saved `me` names (the worker's copy, in the session's own
	 * partition) is taken at once, so the app shows without waiting for the network; loadMe then replaces it. False
	 * when nothing could be taken: no session, a user already known, a legacy token still to move to the cookie, or no
	 * saved copy (the caller waits for loadMe as before).
	 */
	async restore(): Promise<boolean> {
		const saved = this.#deps.saved;
		// A legacy token is about to move to the cookie; the bundled web app's bearer (#456) is its session.
		if (saved == null || (getLegacyToken() !== null && !isBundled())) return false;
		const stored = getToken();
		if (!stored || this.#state.user !== null) return false;
		const me = await saved.read<User>('/api/auth/me');
		if (!isUser(me) || getToken() !== stored || this.#state.user !== null) return false;
		this.set({ token: stored, user: me });
		this.#restored = true;
		return true;
	}

	/**
	 * loadMe hydrates the user for the stored token (or `known`, a token the
	 * caller just received). With no token it stays signed out without calling
	 * the API.
	 */
	async loadMe(known?: string): Promise<User | null> {
		// A bearer token of an earlier version moves to the cookie first (#377).
		// The bundled web app (#456) keeps its bearer: no cookie reaches its server cross-origin.
		if (known === undefined && getLegacyToken() !== null && !isBundled()) await this.#moveToCookie();
		// A session the caller just received wins over storage, which may be blocked.
		const stored = known ?? getToken();
		if (!stored) {
			this.set(SIGNED_OUT);
			// Booting without a session: nothing saved may linger for the next sign-in.
			this.#forgetOfflineCopies();
			return null;
		}
		// Boot: hydrate the token before the round-trip so a transient network
		// failure does not bounce a signed-in user back to /login. A token the
		// caller just received (login) is not announced until `me` has answered,
		// so a failing `me` cannot flip the guard away from the page that shows
		// the error. Signed in already (a reload of `me`, or another tab's new
		// token), the user is never blanked: the session stays until `me` names
		// another user (record 0009).
		if (known === undefined && this.#state.user === null) this.set({ token: stored, user: null });

		const me = await this.#deps.api<User, 'GET /api/auth/me'>('/api/auth/me');
		this.set({ token: stored, user: me });
		this.#followAccountLanguage(me);
		// Offline copies of any other credential (another user on this device, an
		// earlier login of this one) are not this session's: remove them.
		void ownPartition(stored).then(
			(own) => cleanupPartitions(undefined, own),
			() => undefined
		);
		return me;
	}

	/**
	 * signIn exchanges credentials for a session (the cookie; its key stored
	 * under `qinqin.sessionKey`) and loads its user, or, for a user with a second factor,
	 * returns the challenge to answer: no token exists before that step. Status
	 * `password_change_required` and `mfa_enrollment_required` are signed-in
	 * sessions too: `me` reports the restriction and the layout guard sends the
	 * user to the page they may use.
	 */
	async signIn(username: string, password: string): Promise<SignInResult> {
		return this.#settle(
			await this.#deps.api<LoginBody, 'POST /api/auth/login'>('/api/auth/login', {
				method: 'POST',
				body: { username, password }
			})
		);
	}

	/** completeMfa answers the second step; the result may itself be a session only. */
	async completeMfa(challenge: string, method: string, code: string): Promise<SignInResult> {
		return this.#settle(await mfaStep(challenge, method, code));
	}

	/** completeLogin settles a login-shaped answer from elsewhere (a passkey ceremony, #156). */
	async completeLogin(response: LoginBody): Promise<SignInResult> {
		return this.#settle(response);
	}

	/** completeEmailLogin answers an emailed sign-in code (may lead to a second step). */
	async completeEmailLogin(challenge: string, code: string): Promise<SignInResult> {
		return this.#settle(await emailLoginVerify(challenge, code));
	}

	/**
	 * login is signIn for callers that cannot show a second step (the first
	 * sign-in right after registering): a challenge is an error there.
	 */
	async login(username: string, password: string): Promise<User> {
		const result = await this.signIn(username, password);
		if (result.kind === 'mfa') throw new UserError('auth.error.secondStepNeeded');
		return result.user;
	}

	/**
	 * #signInWithKey stores the session the server just issued (a cookie sign-in: the cookie is set, the page keeps
	 * the session key, #377; `bearer`: the bundled web app's token, #456) and loads its user. A session without a user is no session: when `me` fails it is
	 * forgotten (a 401 already did) so the page can show the error.
	 */
	async #signInWithKey(token: string, bearer = false): Promise<User> {
		if (bearer) setToken(token);
		else setSessionKey(token);
		try {
			const me = await this.loadMe(token);
			if (!me) throw new Error('login did not return a user');
			return me;
		} catch (err) {
			clearToken();
			if (this.#state.token !== null || this.#state.user !== null) this.set(SIGNED_OUT);
			throw err;
		}
	}

	/**
	 * register creates the account and signs it in. In the approval mode
	 * (#321) the server answers 202 `{status: "pending"}` instead: no account
	 * exists yet, so nothing is signed in and the page shows that the sign-up
	 * waits. `website` is the form's hidden honeypot field, sent only when
	 * something filled it.
	 */
	async register(
		username: string,
		password: string,
		extra: { email?: string; invite?: string; website?: string; acceptTerms?: number } = {}
	): Promise<RegisterResult> {
		const body: Record<string, string | number> = { username, password };
		if (extra.email) body.email = extra.email;
		if (extra.invite) body.invite = extra.invite;
		if (extra.website) body.website = extra.website;
		// The version of the terms of use accepted on the form (#339).
		if (extra.acceptTerms) body.acceptTerms = extra.acceptTerms;
		const created = await this.#deps.api<User | { status?: unknown }, 'POST /api/auth/register'>(
			'/api/auth/register',
			{
				method: 'POST',
				body
			}
		);
		if (created && (created as { status?: unknown }).status === 'pending') return { kind: 'pending' };
		await this.login(username, password);
		return { kind: 'created', user: created as User };
	}

	/**
	 * logout ends the session on the server (best effort), then forgets the token
	 * and the user; the app context disposes the session (`signOut`). The layout
	 * guard notices the signed-out session and leaves any protected page, so
	 * there is no navigation here to fail or double up.
	 */
	logout(): void {
		// This device's web push subscription goes with the session (#139): best effort, and started here so the
		// request still carries the token cleared next.
		forgetThisDevice({ api: this.#deps.api, env: browserPushEnv(), user: this.user?.id ?? null });
		// Best effort, and sent before the token is cleared (the request carries it).
		const token = getToken();
		if (token !== null) {
			this.#deps
				.api<void, 'POST /api/auth/logout'>('/api/auth/logout', { method: 'POST', body: {} })
				.catch(() => undefined);
		}
		// Named before the token is cleared: the partition is marked as signed out (#424).
		const partition = token === null ? null : ownPartition(token).catch(() => '');
		clearToken();
		this.set(SIGNED_OUT, 'signOut');
		// Device state that is not kept per user: offline API copies and receipts.
		this.#forgetOfflineCopies(partition);
	}

	/** Turns a login-shaped answer into a stored session or a second step. */
	async #settle(response: LoginBody): Promise<SignInResult> {
		const step = stepFor(response.status, response);
		// A status this client does not know must not store a session.
		if (step.kind === 'mfa') return { kind: 'mfa', mfa: step.mfa };
		if (!hasSession(step)) throw new UserError('auth.error.stepUnsupported');
		// The bundled web app (#456) signs in with a bearer token: its requests are cross-site and carry no session
		// key, so the server answers the token (docs/contracts/app-origin/).
		if (isBundled()) {
			if (!response.token) throw new UserError('auth.error.stepUnsupported');
			return { kind: 'session', user: await this.#signInWithKey(response.token, true), step };
		}
		// The web app signs in in cookie mode only (#377): it never stores a bearer token a sign-in answers.
		if (!response.session) throw new UserError('auth.error.stepUnsupported');
		return { kind: 'session', user: await this.#signInWithKey(response.session), step };
	}

	/**
	 * Moves a legacy bearer session to the HttpOnly cookie (POST /api/auth/session/cookie): the server replaces the
	 * token and answers the session key, which replaces the token in storage. A 401 has already signed out (or, when
	 * another tab moved it first, left that tab's key in place); any other failure keeps the bearer for now. Tabs
	 * take turns (a browser-wide lock where there is one): a tab that finds the token already moved sends nothing.
	 */
	async #moveToCookie(): Promise<void> {
		const move = async () => {
			if (getLegacyToken() === null) return;
			try {
				const out = await this.#deps.api<{ session?: unknown }, 'POST /api/auth/session/cookie'>(
					'/api/auth/session/cookie',
					{
						method: 'POST',
						body: {}
					}
				);
				if (typeof out?.session === 'string' && out.session !== '') setSessionKey(out.session);
			} catch (err) {
				if (!(err instanceof ApiError) || err.status !== 401)
					console.warn('session: the move to the cookie waits', err);
			}
		};
		const locks = typeof navigator === 'undefined' ? undefined : navigator.locks;
		if (locks?.request) await locks.request('qinqin-session-move', move);
		else await move();
	}

	/**
	 * Offline copies of the API (all partitions), the kept packages (#274), the "prepared" receipts, and the personal
	 * part of the offline dictionaries (#455, owner ruling 1: group and personal dictionaries and the overlay go, the
	 * server-wide dictionaries stay for this instance). Best effort.
	 */
	#forgetOfflineCopies(partition: Promise<string> | null = null): void {
		void forgetSession(undefined, partition);
		void clearPackages();
		void forgetPersonalOffline();
		try {
			clearReceipts(this.#deps.local());
		} catch {
			// Storage denied.
		}
	}

	/**
	 * The account's interface language, mirrored for the next start outside a workspace. Whether the page reloads into
	 * another language is decided once the workspace is known too (routes/+layout.svelte, followInterfaceLanguage).
	 */
	#followAccountLanguage(me: User): void {
		writeMirror(this.#deps.local(), resolveInterfaceLanguage(me.interfaceLanguage ?? '', browserLanguages()));
	}
}

/** isUser: a saved `me` is used only when it has the shape of one. */
function isUser(value: unknown): value is User {
	if (typeof value !== 'object' || value === null) return false;
	const { id, username } = value as Record<string, unknown>;
	return typeof id === 'number' && Number.isInteger(id) && id > 0 && typeof username === 'string';
}
