import { SchemeCache } from '#lib/context/caches.ts';
import { newSession, testContext } from '#lib/testing/context.ts';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const { goto } = vi.hoisted(() => ({ goto: vi.fn() }));

vi.mock('$app/navigation', () => ({ goto }));

import { ApiError } from './client';
import { fetchSchemeCharacters, forgetSchemes, getSchemes } from './schemes';

// A fresh SchemeCache per test (record 0009: the session owns one).
let cache = new SchemeCache();
beforeEach(() => {
	cache = new SchemeCache();
});

function jsonResponse(body: unknown, status = 200): Response {
	return new Response(JSON.stringify(body), {
		status,
		headers: { 'content-type': 'application/json' }
	});
}

describe('fetchSchemeCharacters', () => {
	beforeEach(() => {
		cache.clear();
		vi.stubGlobal('fetch', vi.fn());
		goto.mockReset();
	});
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('requests GET /api/schemes/{id}/characters and maps levels to glyph sets in order', async () => {
		vi.mocked(fetch).mockResolvedValue(
			jsonResponse({
				levels: [
					{ id: 11, name: 'N5', chars: '日本𠮷' },
					{ id: 12, name: 'N4', chars: '' }
				]
			})
		);
		const levels = await fetchSchemeCharacters(cache, 3);
		const url = new URL(String(vi.mocked(fetch).mock.calls[0][0]), 'http://localhost');
		expect(url.pathname).toBe('/api/schemes/3/characters');
		expect(levels.map((l) => [l.levelId, l.name, [...l.chars]])).toEqual([
			[11, 'N5', ['日', '本', '𠮷']],
			[12, 'N4', []]
		]);
	});

	it('tolerates a missing or malformed body', async () => {
		vi.mocked(fetch).mockResolvedValue(
			jsonResponse({
				levels: [{ id: 1, name: '1' }, null, { id: 'x', name: 2, chars: 5 }]
			})
		);
		const levels = await fetchSchemeCharacters(cache, 1);
		expect(levels).toHaveLength(1);
		expect(levels[0].levelId).toBe(1);
		expect(levels[0].chars.size).toBe(0);
	});

	it('caches per scheme and shares a request between concurrent callers', async () => {
		vi.mocked(fetch).mockImplementation(async () => jsonResponse({ levels: [{ id: 1, name: '1', chars: '一' }] }));
		const [a, b] = await Promise.all([fetchSchemeCharacters(cache, 1), fetchSchemeCharacters(cache, 1)]);
		expect(a).toBe(b);
		expect(await fetchSchemeCharacters(cache, 1)).toBe(a);
		expect(fetch).toHaveBeenCalledTimes(1);
		await fetchSchemeCharacters(cache, 2);
		expect(fetch).toHaveBeenCalledTimes(2);
	});

	it('does not cache errors', async () => {
		vi.mocked(fetch)
			.mockResolvedValueOnce(new Response('scheme not found', { status: 404 }))
			.mockResolvedValueOnce(jsonResponse({ levels: [{ id: 1, name: '1', chars: '一' }] }));
		await expect(fetchSchemeCharacters(cache, 9)).rejects.toBeInstanceOf(ApiError);
		const levels = await fetchSchemeCharacters(cache, 9);
		expect([...levels[0].chars]).toEqual(['一']);
		expect(fetch).toHaveBeenCalledTimes(2);
	});
});

describe('getSchemes', () => {
	const HSK = { id: 1, name: 'HSK', unit: 'level', language: 'zh', levels: [] };
	const JLPT = { id: 2, name: 'JLPT', unit: 'level', language: 'ja', levels: [] };

	beforeEach(() => {
		vi.stubGlobal('fetch', vi.fn());
		goto.mockReset();
	});
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('asks once per session: a second call and concurrent callers make no request', async () => {
		const ctx = testContext();
		vi.mocked(fetch).mockImplementation(async () => jsonResponse([HSK]));
		const [a, b] = await Promise.all([
			getSchemes(ctx.session.caches.schemeList),
			getSchemes(ctx.session.caches.schemeList)
		]);
		expect(a).toBe(b);
		expect(await getSchemes(ctx.session.caches.schemeList)).toBe(a);
		expect(fetch).toHaveBeenCalledTimes(1);
		const url = new URL(String(vi.mocked(fetch).mock.calls[0][0]), 'http://localhost');
		expect(url.pathname).toBe('/api/schemes');
	});

	it('asks again after forgetSchemes (a pack was installed or removed), and drops the level characters too', async () => {
		const ctx = testContext();
		const caches = ctx.session.caches;
		vi.mocked(fetch)
			.mockResolvedValueOnce(jsonResponse([HSK]))
			.mockResolvedValueOnce(jsonResponse({ levels: [{ id: 1, name: '1', chars: '一' }] }))
			.mockResolvedValueOnce(jsonResponse([HSK, JLPT]));
		expect(await getSchemes(caches.schemeList)).toEqual([HSK]);
		await fetchSchemeCharacters(caches.schemes, 1);
		expect(caches.schemes.peek(1)).toBeDefined();

		forgetSchemes(caches);

		expect(caches.schemes.peek(1)).toBeUndefined();
		expect(await getSchemes(caches.schemeList)).toEqual([HSK, JLPT]);
		expect(fetch).toHaveBeenCalledTimes(3);
	});

	it('does not keep an error, and a new session starts empty', async () => {
		const ctx = testContext();
		vi.mocked(fetch)
			.mockResolvedValueOnce(new Response('down', { status: 503 }))
			.mockImplementation(async () => jsonResponse([HSK]));
		await expect(getSchemes(ctx.session.caches.schemeList)).rejects.toBeInstanceOf(ApiError);
		expect(await getSchemes(ctx.session.caches.schemeList)).toEqual([HSK]);
		expect(fetch).toHaveBeenCalledTimes(2);

		newSession(ctx);
		await getSchemes(ctx.session.caches.schemeList);
		expect(fetch).toHaveBeenCalledTimes(3);
	});
});
