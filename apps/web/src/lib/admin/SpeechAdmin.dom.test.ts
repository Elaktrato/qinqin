import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/speech/fetch.json';
import SpeechAdmin from './SpeechAdmin.svelte';

// Server admin → Natural voice (docs/contracts/speech/fetch.json `speech`, plan task D3): the switch saves, each language's
// state in words, the engine (or the build without it), the secret, the cost notes, the cache and Empty cache.

const running = fx.speech.answers[0].answer;
const noEngine = fx.speech.answers[1].answer;

const json = (body: unknown, status = 200) =>
	body === undefined
		? new Response(null, { status: 204 })
		: new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });

interface Call {
	method: string;
	path: string;
	body: unknown;
}

let answer: unknown;
let put: (body: { enabled: boolean }) => Response;
let calls: Call[];

beforeEach(() => {
	answer = running;
	put = (body) => json({ ...running, enabled: body.enabled });
	calls = [];
	vi.stubGlobal(
		'fetch',
		vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
			const url = new URL(String(input), 'http://localhost');
			const method = init?.method ?? 'GET';
			const body = typeof init?.body === 'string' ? JSON.parse(init.body) : undefined;
			calls.push({ method, path: url.pathname, body });
			if (url.pathname === '/api/admin/speech' && method === 'GET') return json(answer);
			if (url.pathname === '/api/admin/speech' && method === 'PUT') return put(body);
			if (url.pathname === '/api/admin/speech/cache' && method === 'DELETE') return json(undefined);
			return json({ error: 'not_found', message: 'x' }, 404);
		})
	);
});
afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

const offer = () => screen.findByRole('switch', { name: /Offer the natural voice/ });

describe('SpeechAdmin', () => {
	it('shows the switch, the engine, each language in words, the notes and the cache', async () => {
		render(SpeechAdmin);
		expect((await offer()).getAttribute('aria-checked')).toBe('true');
		expect(
			screen.getByText('Speech engine: protocol 2 · ONNX Runtime 1.30.0 · jpreprocess 0.17.0 · espeak-ng 1.52.0')
		).toBeTruthy();
		const list = screen.getByRole('list', { name: 'Languages and their voices' });
		const rows = within(list)
			.getAllByRole('listitem')
			.map((li) => li.textContent ?? '');
		expect(rows.find((r) => r.includes('Japanese'))).toContain('Installed · engine present · running');
		expect(rows.find((r) => r.includes('Chinese'))).toContain('Not installed · engine present · idle');
		expect(rows.find((r) => r.includes('German'))).toContain('Not installed · engine present · idle');
		expect(screen.getByText(/about 400 MB of memory while it is loaded/)).toBeTruthy();
		expect(screen.getByText(/about a second of CPU time/)).toBeTruthy();
		expect(screen.getByText(/up to 500 MB by default/)).toBeTruthy();
		expect(screen.getByText('Clip cache').closest('.row')?.textContent).toMatch(/Clip cache\s*7\.3\sMB/);
		expect(screen.getByRole('link', { name: /Install the voices under Packs/ }).getAttribute('href')).toBe(
			'/settings?tab=admin&section=packs'
		);
		expect(screen.queryByText(/has no speech engine/)).toBeNull();
	});

	it('the switch saves', async () => {
		render(SpeechAdmin);
		await fireEvent.click(await offer());
		await waitFor(() =>
			expect(calls.find((c) => c.method === 'PUT')).toEqual({
				method: 'PUT',
				path: '/api/admin/speech',
				body: { enabled: false }
			})
		);
		await waitFor(async () => expect((await offer()).getAttribute('aria-checked')).toBe('false'));
		expect((await screen.findByRole('status')).textContent).toBe(
			'The natural voice is no longer offered; play buttons use the device voice.'
		);
	});

	it('a refused save goes back to the stored state and says so', async () => {
		put = () => json({ error: 'internal', message: 'x' }, 500);
		render(SpeechAdmin);
		await fireEvent.click(await offer());
		await screen.findByRole('alert');
		expect((await offer()).getAttribute('aria-checked')).toBe('true');
	});

	it('a build without the engine says how to build it in', async () => {
		answer = noEngine;
		render(SpeechAdmin);
		const code = await screen.findByText('WITH_SPEECH=1', { selector: 'code' });
		expect(code.closest('p')?.textContent).toBe(
			'This server build has no speech engine (build it with WITH_SPEECH=1).'
		);
		const rows = within(screen.getByRole('list', { name: 'Languages and their voices' })).getAllByRole('listitem');
		for (const li of rows) expect(li.textContent).toContain('Not installed · engine missing · idle');
		expect(screen.queryByText(/^Speech engine:/)).toBeNull();
		// An empty cache has nothing to empty.
		expect(screen.queryByRole('button', { name: 'Empty cache' })).toBeNull();
	});

	it('an engine that fails to start, and a missing secret, are named', async () => {
		answer = { ...noEngine, engine: { ...noEngine.engine, reason: 'failed' }, secret: 'missing' };
		render(SpeechAdmin);
		expect(await screen.findByText(/its ONNX Runtime library is missing or does not work/)).toBeTruthy();
		expect(screen.getByText(/QINQIN_SECRET is not set, so the natural voice is off/)).toBeTruthy();
	});

	it('Empty cache asks first, then empties it', async () => {
		render(SpeechAdmin);
		await fireEvent.click(await screen.findByRole('button', { name: 'Empty cache' }));
		const dialog = await screen.findByRole('dialog', { name: 'Empty the clip cache?' });
		expect(calls.some((c) => c.method === 'DELETE')).toBe(false);
		answer = { ...running, cacheBytes: 0 };
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Empty cache' }));
		await waitFor(() =>
			expect(calls.some((c) => c.method === 'DELETE' && c.path === '/api/admin/speech/cache')).toBe(true)
		);
		expect(await screen.findByText('The clip cache has been emptied.')).toBeTruthy();
		await waitFor(() => expect(screen.queryByRole('button', { name: 'Empty cache' })).toBeNull());
	});
});
