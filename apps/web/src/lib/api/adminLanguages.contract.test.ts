import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/languages/admin-api.json';
import { answerWith, keys, members, requestOf, type Wire } from '#lib/testing/contract.ts';
import { languageUsage, registerLanguage, removeLanguage } from './adminLanguages';
import type { Language } from './types';

// docs/contracts/languages/admin-api.json (compared with a live server by contract_dictionary_test.go).
describe('languages admin-api.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('registerLanguage(), languageUsage() and removeLanguage() read the answers unchanged', async () => {
		const registered: Wire<Language> = fx.register.answer;
		const fetchMock = answerWith(registered, fx.usage.answer, undefined);
		expect(await registerLanguage('eo')).toEqual(registered);
		expect(await languageUsage()).toEqual(fx.usage.answer);
		await removeLanguage('eo', { currentPassword: 'example-password' });
		expect([0, 1, 2].map((n) => `${requestOf(fetchMock, n).method} ${requestOf(fetchMock, n).url.pathname}`)).toEqual([
			'POST /api/admin/languages',
			'GET /api/admin/languages/usage',
			'DELETE /api/admin/languages/eo'
		]);
		expect(requestOf(fetchMock, 0).body).toEqual({ code: 'eo' });
		expect(keys(registered)).toEqual(members<Language>({ code: true, name: true, installed: true, kind: true }));
		for (const u of fx.usage.answer) expect(keys(u)).toEqual(['code', 'workspaces']);
	});
});
