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
		expect(d.glossLanguage(99)).toBe('en');
		expect(d.prefs(ws()).order).toEqual([2, 1]);
		expect(d.prefs(ws({ dictionaryOrder: [1] })).order).toEqual([1]);
	});

	it('a failed load or a late answer keeps the server order and English', async () => {
		const failed = installed(new Error('offline'));
		await failed.load();
		expect(failed.list).toEqual([]);
		expect(failed.prefs(ws()).order).toEqual([]);
		const late = installed([{ id: 2, language: 'ja', glossLanguage: 'es' }], 'es', false);
		await late.load();
		expect(late.list).toEqual([]);
	});
});
