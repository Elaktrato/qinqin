// The suite's fixtures: a server per worker, an admin per worker, a fresh
// learner per test (its own user, so tests never share study data), and a
// browser signed in as that learner unless a test opts out.

import { test as base, expect, type Page } from '@playwright/test';
import { randomBytes } from 'node:crypto';
import { Api, login, sessionState } from './api';
import { ADMIN } from './build';
import { startServer, type RunningServer } from './server';

export interface Learner {
	username: string;
	password: string;
	api: Api;
	/** Workspace id per language (the fixture installs ja and zh). */
	workspaces: Record<string, number>;
	/** The id of the entry written `written` in `language` (exact match). */
	entryId: (language: string, written: string) => Promise<number>;
	/** The browser's own session of this learner (#377: the cookie and the session key), apart from `api`'s. */
	browserState: Awaited<ReturnType<typeof sessionState>>;
}

interface WorkerFixtures {
	server: RunningServer;
	admin: Api;
}

interface TestFixtures {
	learner: Learner;
	/** false: the browser starts signed out (the sign-in tests). */
	signedIn: boolean;
	/**
	 * Every content security policy and Trusted Types violation the test's pages reported (#326), one line each. A
	 * test fails on any unless it sets `expectCspViolations` (the spec that proves the listener works).
	 */
	cspViolations: string[];
	expectCspViolations: boolean;
}

export const test = base.extend<TestFixtures, WorkerFixtures>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `w${workerInfo.workerIndex}`);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	],
	admin: [
		async ({ server }, use) => {
			await use(new Api(server.url, await login(server.url, ADMIN.username, ADMIN.password)));
		},
		{ scope: 'worker' }
	],
	baseURL: async ({ server }, use) => {
		await use(server.url);
	},
	signedIn: [true, { option: true }],
	learner: async ({ server, admin }, use, testInfo) => {
		const username = `learner-${testInfo.workerIndex}-${randomBytes(4).toString('hex')}`;
		const password = `e2e-${randomBytes(8).toString('hex')}-Pw1!`;
		await admin.post('/api/auth/register', { username, password });
		const api = new Api(server.url, await login(server.url, username, password));
		// The first read creates one workspace per installed language.
		const list = await api.get<{ id: number; language: string }[]>('/api/workspaces');
		const workspaces = Object.fromEntries(list.map((w) => [w.language, w.id]));
		const entryId = async (language: string, written: string) => {
			const hits = await api.get<{ id: number; written: string }[]>(
				`/api/search?q=${encodeURIComponent(written)}&lang=${language}`
			);
			const hit = hits.find((h) => h.written === written);
			if (!hit) throw new Error(`no ${language} entry ${written} in the fixture packs`);
			return hit.id;
		};
		const browserState = await sessionState(server.url, username, password);
		await use({ username, password, api, workspaces, entryId, browserState });
	},
	storageState: async ({ signedIn, learner, baseURL }, use) => {
		await use(signedIn ? signedInState(baseURL!, learner) : { cookies: [], origins: [] });
	},
	cspViolations: async ({}, use) => {
		await use([]);
	},
	expectCspViolations: [false, { option: true }],
	// No network but the local server: a request anywhere else is aborted and fails the test. Every page reports its
	// content security policy and Trusted Types violations (#326, docs/contracts/headers/), and so does the console
	// (a refused script, style or policy header): any of them fails the test.
	context: async ({ context, cspViolations, expectCspViolations }, use) => {
		const foreign: string[] = [];
		await context.route(NOT_LOOPBACK, (route) => {
			foreign.push(`${route.request().method()} ${route.request().url()}`);
			return route.abort('blockedbyclient');
		});
		// Fresh test accounts land on Home: Home would open Setup for an account not made on the sign-up page
		// (lib/starter/setupNext.ts); the register spec still goes through Setup by the sign-up page's mark.
		await context.addInitScript(() => {
			try {
				localStorage.setItem('qinqin.setupOffered.*', '1');
			} catch {
				// An opaque origin (about:blank) has no storage.
			}
		});
		await context.exposeBinding('__qqCspViolation', (_source, line: string) => void cspViolations.push(line));
		await context.addInitScript(() => {
			const report = (window as unknown as { __qqCspViolation: (line: string) => Promise<void> })
				.__qqCspViolation;
			window.addEventListener(
				'securitypolicyviolation',
				(e) => {
					const where = e.sourceFile ? ` (${e.sourceFile}:${e.lineNumber})` : '';
					void report(
						`${e.effectiveDirective} refused ${e.blockedURI || 'inline'} on ${location.pathname}${where} ${e.sample}`.trim()
					);
				},
				true
			);
		});
		context.on('console', (msg) => {
			if (msg.type() === 'error' && CSP_CONSOLE.test(msg.text())) cspViolations.push(`console: ${msg.text()}`);
		});
		await use(context);
		expect(foreign, 'requests to hosts other than the local server').toEqual([]);
		if (!expectCspViolations) expect(cspViolations, 'content security policy violations').toEqual([]);
	}
});

/** A console error about the content security policy, Trusted Types or the permissions policy. */
const CSP_CONSOLE = /Content Security Policy|Trusted ?Type|Permissions-Policy|permissions policy/i;

/** Any http(s) URL whose host is not the loopback server. */
// A name under localhost is this machine too (Chromium resolves it there): the bundled Android web app's (#456).
const NOT_LOOPBACK = /^https?:\/\/(?!(127\.0\.0\.1|(?:[a-z0-9-]+\.)?localhost|\[::1\])(:\d+)?\/)/;

/**
 * The browser storage of a signed-in learner: the session cookie and the session key (#377), a session of its own
 * (the learner's `api` token keeps working whatever the browser does).
 */
export function signedInState(_origin: string, learner: Learner) {
	return learner.browserState;
}

export { expect };

/**
 * Pins Math.random in the page to a seeded generator, so a study session's
 * shuffle and type mix (seeded from Math.random at Start) are the same on
 * every run. Event ids use crypto.getRandomValues and stay unique.
 */
export async function seedRandom(page: Page, seed: number): Promise<void> {
	await page.addInitScript((s) => {
		let a = s >>> 0;
		Math.random = () => {
			a = (a + 0x6d2b79f5) >>> 0;
			let t = a;
			t = Math.imul(t ^ (t >>> 15), t | 1);
			t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
			return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
		};
	}, seed);
}
