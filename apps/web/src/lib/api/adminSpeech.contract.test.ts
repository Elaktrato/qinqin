import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/speech/fetch.json';
import { answerWith, keys, members, requestOf, type Wire } from '#lib/testing/contract.ts';
import {
	cancelFetch,
	clearSpeechCache,
	fetchProgress,
	getSpeechAdmin,
	isFetchState,
	listAvailable,
	putSpeechAdmin,
	startFetch,
	waitForFetch,
	type AvailablePack,
	type AvailablePacks,
	type FetchProgress,
	type SpeechAdmin,
	type SpeechAdminLanguage,
	type SpeechEngineInfo
} from './adminSpeech';

// docs/contracts/speech/fetch.json (#419): Available to install, a fetch's progress and Server admin → Natural voice, as the
// admin client reads them. The server's test (server/internal/api, the admin fetch and speech routes) answers the same
// fixture.

const PACK = {
	id: true,
	type: true,
	language: true,
	name: true,
	version: true,
	bytes: true,
	license: true,
	attribution: true,
	installed: true,
	filesMissing: true,
	state: true
} as const;
const ENGINE = {
	available: true,
	reason: true,
	protocol: true,
	ortVersion: true,
	jpreprocess: true,
	espeak: true
} as const;
const LANGUAGE = { lang: true, installed: true, engine: true, process: true } as const;

afterEach(() => vi.unstubAllGlobals());

describe('fetch.json: Available to install', () => {
	it('listAvailable() reads both answers unchanged', async () => {
		const some: Wire<AvailablePacks> = fx.available.answers[0].answer;
		const none: Wire<AvailablePacks> = fx.available.answers[1].answer;
		const fetchMock = answerWith(some, none);
		expect(await listAvailable()).toEqual(some);
		expect(await listAvailable()).toEqual(none);
		expect(requestOf(fetchMock).url.pathname).toBe('/api/admin/packs/available');
		expect(keys(some)).toEqual([...fx.available.keys].sort());
		for (const p of some.packs) {
			expect(keys(p)).toEqual(members<AvailablePack>(PACK));
			expect(keys(p)).toEqual([...fx.available.packKeys].sort());
			expect(isFetchState(p.state)).toBe(true);
		}
		// The download size is the recipe's files plus its archives.
		for (const r of fx.recipe.valid) {
			const listed = some.packs.find((p) => p.id === r.id);
			const sizes = [...(r.files as { bytes: number }[]), ...(r.archives as { bytes: number }[])];
			const files = sizes.reduce((n, f) => n + f.bytes, 0);
			expect(listed?.bytes, r.id).toBe(files);
			expect(listed?.license, r.id).toBe(r.license);
		}
	});

	it('an answer that is not a list (an older server) lists nothing', async () => {
		answerWith([]);
		expect(await listAvailable()).toEqual({ enabled: false, packs: [] });
	});

	it('startFetch() sends the licence string only, and reads the 202 progress', async () => {
		const c = fx.start.cases.find((x) => x.status === 202)!;
		const started: Wire<FetchProgress> = c.answer!;
		const fetchMock = answerWith(started);
		expect(await startFetch(c.id, c.body.license)).toEqual(started);
		expect(requestOf(fetchMock)).toMatchObject({ method: 'POST', body: { license: 'Apache-2.0' } });
		expect(keys(requestOf(fetchMock).body as object)).toEqual(['license']);
		expect(requestOf(fetchMock).url.pathname).toBe('/api/admin/packs/available/kokoro-zh');
	});

	it('fetchProgress() reads every progress answer; cancelFetch() is DELETE', async () => {
		for (const a of fx.progress.answers) {
			const p: Wire<FetchProgress> = a.answer;
			answerWith(p);
			expect(await fetchProgress('kokoro-zh')).toEqual(p);
			expect(keys(p)).toEqual(
				members<FetchProgress>({ state: true, done: true, total: true, error: 'error' in p })
			);
			expect(fx.progress.states).toContain(p.state);
		}
		expect([...fx.progress.states]).toEqual(['idle', 'fetching', 'verifying', 'installing', 'done', 'failed']);
		const fetchMock = answerWith(undefined);
		await cancelFetch('kokoro-zh');
		expect(requestOf(fetchMock)).toMatchObject({ method: 'DELETE' });
		expect(requestOf(fetchMock).url.pathname).toBe('/api/admin/packs/available/kokoro-zh');
	});

	it('waitForFetch() polls while the fetch runs and answers its end', async () => {
		const [fetching, done] = [fx.progress.answers[0].answer, fx.progress.answers[1].answer];
		answerWith(fetching, { ...fetching, state: 'verifying' }, { ...fetching, state: 'installing' }, done);
		const seen: string[] = [];
		const end = await waitForFetch('kokoro-zh', {
			sleep: async () => undefined,
			onProgress: (p) => seen.push(p.state)
		});
		expect(end).toEqual(done);
		expect(seen).toEqual(['fetching', 'verifying', 'installing']);
	});
});

describe('fetch.json: Server admin → Natural voice', () => {
	it('getSpeechAdmin() reads both answers unchanged', async () => {
		for (const a of fx.speech.answers) {
			const s: Wire<SpeechAdmin> = a.answer;
			answerWith(s);
			expect(await getSpeechAdmin()).toEqual(s);
			expect(keys(s)).toEqual(
				members<SpeechAdmin>({ enabled: true, engine: true, secret: true, languages: true, cacheBytes: true })
			);
			expect(keys(s)).toEqual([...fx.speech.keys].sort());
			expect(keys(s.engine)).toEqual(members<SpeechEngineInfo>(ENGINE));
			expect(['ok', 'missing', 'invalid']).toContain(s.secret);
			for (const l of s.languages) {
				expect(keys(l)).toEqual(members<SpeechAdminLanguage>(LANGUAGE));
				expect(keys(l)).toEqual([...fx.speech.languageKeys].sort());
				expect(['running', 'idle']).toContain(l.process);
			}
			if (!s.engine.available) expect(['missing', 'failed', 'protocol']).toContain(s.engine.reason);
		}
	});

	it('putSpeechAdmin() sends {enabled} and reads the state; clearSpeechCache() is DELETE of the cache', async () => {
		const running: Wire<SpeechAdmin> = fx.speech.answers[0].answer;
		const fetchMock = answerWith({ ...running, enabled: false }, undefined);
		const c = fx.speech.put.find((x) => x.status === 200)!;
		expect((await putSpeechAdmin(c.body.enabled as boolean)).enabled).toBe(false);
		expect(requestOf(fetchMock, 0)).toMatchObject({ method: 'PUT', body: { enabled: false } });
		expect(requestOf(fetchMock, 0).url.pathname).toBe('/api/admin/speech');
		await clearSpeechCache();
		expect(requestOf(fetchMock, 1)).toMatchObject({ method: 'DELETE' });
		expect(requestOf(fetchMock, 1).url.pathname).toBe('/api/admin/speech/cache');
	});
});
