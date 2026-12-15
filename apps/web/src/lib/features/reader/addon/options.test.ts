import { describe, expect, it, vi } from 'vitest';
import { checkServer, pickWorkspace } from './options';

// The options page's sign-in check (#58): a token is checked with GET /api/workspaces (GET /api/auth/me is
// session-only, docs/contracts/addon/README.md).
const ws = (id: number, language: string, name = '') => ({
	id,
	language,
	name,
	settings: {},
	updatedAt: '2026-11-01T00:00:00Z'
});
const answer = (status: number, body: unknown) =>
	new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });

describe('checkServer', () => {
	it('lists the workspaces of a good token', async () => {
		const f = vi.fn(async () => answer(200, [ws(3, 'zh'), ws(5, 'ja', 'Reading')]));
		const out = await checkServer(f as unknown as typeof fetch, 'https://q.example', 'qq_pat_x');
		expect(out).toEqual({ ok: true, workspaces: [ws(3, 'zh'), ws(5, 'ja', 'Reading')] });
		const [url, init] = f.mock.calls[0] as unknown as [string, RequestInit];
		expect(url).toBe('https://q.example/api/workspaces');
		expect(new Headers(init.headers).get('authorization')).toBe('Bearer qq_pat_x');
		expect(init.credentials).toBe('omit');
	});
	it.each([
		[401, { error: 'unauthorized', message: 'x' }, 'token'],
		[403, { error: 'token_workspace', message: 'x' }, 'tokenWorkspace'],
		[403, { error: 'token_not_allowed', message: 'x' }, 'other'],
		[500, { error: 'internal', message: 'x' }, 'other'],
		[200, { not: 'a list' }, 'other']
	])('a %i %j is %s', async (status, body, problem) => {
		const f = vi.fn(async () => answer(status, body));
		expect(await checkServer(f as unknown as typeof fetch, 'https://q.example', 'qq_pat_x')).toEqual({
			ok: false,
			problem
		});
	});
	it('a request that reaches nobody (or CORS refused) is unreachable', async () => {
		const f = vi.fn(async () => {
			throw new TypeError('Failed to fetch');
		});
		expect(await checkServer(f as unknown as typeof fetch, 'https://q.example', 'qq_pat_x')).toEqual({
			ok: false,
			problem: 'unreachable'
		});
	});
	it('checks the inputs before any request', async () => {
		const f = vi.fn();
		expect(await checkServer(f as unknown as typeof fetch, 'ftp://q.example', 'qq_pat_x')).toEqual({
			ok: false,
			problem: 'server'
		});
		expect(await checkServer(f as unknown as typeof fetch, 'https://q.example', '  ')).toEqual({
			ok: false,
			problem: 'token'
		});
		expect(f).not.toHaveBeenCalled();
	});
});

describe('pickWorkspace', () => {
	it('keeps the chosen workspace while it exists, else the first one', () => {
		const list = [ws(3, 'zh'), ws(5, 'ja')];
		expect(pickWorkspace(list, 5)).toBe(5);
		expect(pickWorkspace(list, 9)).toBe(3);
		expect(pickWorkspace(list, null)).toBe(3);
		expect(pickWorkspace([], 3)).toBeNull();
	});
});
