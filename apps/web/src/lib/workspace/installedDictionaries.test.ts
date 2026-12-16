import { describe, expect, it, vi } from 'vitest';
import type { Api } from '#lib/context/deps.ts';
import type { Workspace } from '#lib/api/types.ts';
import { InstalledDictionaries } from './installedDictionaries.svelte';

const ws = (settings: Record<string, unknown> = {}) => ({ id: 1, language: 'ja', settings }) as unknown as Workspace;

function installed(answer: unknown, language = 'es', alive = true) {
	const api = vi.fn(async () => {
		if (answer instanceof Error) throw answer;
		return answer;
	}) as unknown as Api;
	return new InstalledDictionaries({ api, alive: () => alive, language: () => language });
}

describe('InstalledDictionaries', () => {
	it("reads each dictionary's meaning language and orders the interface language's first", async () => {
		const d = installed([
			{ id: 1, name: 'JMdict', language: 'ja' },
			{ id: 2, name: 'JMdict (es)', language: 'ja', glossLanguage: 'es' }
		]);
		await d.load();
		expect(d.glossLanguage(1)).toBe('en');
		expect(d.glossLanguage(2)).toBe('es');
		// Not known (not installed, or not loaded yet): no language, so a gloss carries no `lang`.
		expect(d.glossLanguage(99)).toBeUndefined();
		// The study language is kept too (Setup's meaning choice reads it).
		expect(d.list).toEqual([
			{ id: 1, language: 'ja', glossLanguage: 'en' },
			{ id: 2, language: 'ja', glossLanguage: 'es' }
		]);
		expect(d.loaded).toBe(true);
		expect(d.prefs(ws()).order).toEqual([2, 1]);
		expect(d.prefs(ws({ dictionaryOrder: [1] })).order).toEqual([1]);
	});

	it('a failed load or a late answer keeps the server order, the meaning languages unknown', async () => {
		const failed = installed(new Error('offline'));
		await failed.load();
		expect(failed.list).toEqual([]);
		expect(failed.loaded).toBe(false);
		expect(failed.glossLanguage(2)).toBeUndefined();
		expect(failed.prefs(ws()).order).toEqual([]);
		const late = installed([{ id: 2, language: 'ja', glossLanguage: 'es' }], 'es', false);
		await late.load();
		expect(late.list).toEqual([]);
	});

	it('ready waits for the load in flight, and answers at once once loaded', async () => {
		let answer: (list: unknown) => void = () => undefined;
		const api = vi.fn(() => new Promise((resolve) => (answer = resolve))) as unknown as Api;
		const d = new InstalledDictionaries({ api, alive: () => true, language: () => 'es' });
		const loading = d.load();
		let ready = false;
		const waiting = d.ready().then(() => (ready = true));
		expect(api).toHaveBeenCalledTimes(1);
		answer([{ id: 2, language: 'ja', glossLanguage: 'es' }]);
		await Promise.all([loading, waiting]);
		expect(ready).toBe(true);
		expect(d.prefs(ws()).order).toEqual([2]);
		await d.ready();
		expect(api).toHaveBeenCalledTimes(1);
	});

	it('ready loads when nothing was asked yet', async () => {
		const d = installed([{ id: 3, language: 'zh', glossLanguage: 'de' }], 'de');
		await d.ready();
		expect(d.glossLanguage(3)).toBe('de');
	});
});
