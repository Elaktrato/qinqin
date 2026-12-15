import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/yomitan/scopes-api.json';
import { answerWith, keys, members, requestOf, type Wire } from '#lib/testing/contract.ts';
import {
	dictionariesBase,
	listAdminScopedDictionaries,
	listScopedDictionaries,
	type AdminScopedDictionary,
	type DictionaryCheck,
	type ScopedDictionary
} from './dictionaries';

// docs/contracts/yomitan/scopes-api.json (compared with a live server by contract_dictionary_test.go). The two uploads
// (add, check) go through uploadWithProgress; their answers are checked here against the types they resolve to.
const SCOPED = {
	id: true,
	name: true,
	version: true,
	language: true,
	license: true,
	attribution: true,
	bytes: true,
	updatedAt: true
} as const;

describe('yomitan scopes-api.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('the lists read unchanged', async () => {
		const mine: Wire<{ dictionaries: ScopedDictionary[] }> = fx.mine.answer;
		const group: Wire<{ dictionaries: ScopedDictionary[] }> = fx.group.answer;
		const admin: Wire<{ dictionaries: AdminScopedDictionary[] }> = fx.admin.answer;
		const fetchMock = answerWith(mine, group, admin);
		expect(await listScopedDictionaries(dictionariesBase())).toEqual(mine.dictionaries);
		expect(await listScopedDictionaries(dictionariesBase(1))).toEqual(group.dictionaries);
		expect(await listAdminScopedDictionaries()).toEqual(admin.dictionaries);
		expect([0, 1, 2].map((n) => requestOf(fetchMock, n).url.pathname)).toEqual([
			'/api/account/dictionaries',
			'/api/groups/1/dictionaries',
			'/api/admin/dictionaries/scoped'
		]);
		for (const d of [...mine.dictionaries, ...group.dictionaries])
			expect(keys(d)).toEqual(members<ScopedDictionary>(SCOPED));
		const [personal, ofGroup] = admin.dictionaries;
		const base = { id: true, scope: true, name: true, language: true, bytes: true, updatedAt: true } as const;
		expect(keys(personal)).toEqual(
			members<AdminScopedDictionary>({ ...base, userId: true, username: true, groupId: false, groupName: false })
		);
		expect(keys(ofGroup)).toEqual(
			members<AdminScopedDictionary>({ ...base, userId: false, username: false, groupId: true, groupName: true })
		);
		expect(admin.dictionaries.map((d) => d.scope)).toEqual(['personal', 'group']);
	});

	it('the upload answers are the declared types', () => {
		const added: Wire<ScopedDictionary> = fx.add.answer;
		const check: Wire<DictionaryCheck> = fx.check.answer;
		expect(keys(added)).toEqual(members<ScopedDictionary>(SCOPED));
		expect(keys(check)).toEqual(
			members<DictionaryCheck>({
				format: true,
				name: true,
				version: true,
				language: true,
				fileLanguage: true,
				license: true,
				attribution: true,
				terms: true,
				kanji: true,
				bytes: true,
				fits: true
			})
		);
	});
});
