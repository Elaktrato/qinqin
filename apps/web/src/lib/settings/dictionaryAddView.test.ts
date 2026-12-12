import { describe, expect, it } from 'vitest';
import type { GroupView } from '#lib/api/groups.ts';
import { installScopes, readBackRows } from './dictionaryAddView.ts';

// Add a dictionary (#366 part 2, DictionaryAdd): who it can be installed for, and the file read back.
const group = (
	id: number,
	name: string,
	role: GroupView['role'],
	status: GroupView['status'] = 'active'
): GroupView => ({
	id,
	name,
	description: '',
	locked: false,
	memberCount: 3,
	admins: [],
	role,
	status,
	joinedAt: null
});

describe('installScopes', () => {
	it('me when allowed, then each active group the person is a group admin of', () => {
		const scopes = installScopes(true, [
			group(4, 'Book club', 'groupAdmin'),
			group(5, 'Class', 'member'),
			group(6, 'New', 'groupAdmin', 'pending')
		]);
		expect(scopes.map((s) => [s.value, s.label, s.base])).toEqual([
			['me', 'Me', '/api/account/dictionaries'],
			['group-4', 'Book club', '/api/groups/4/dictionaries']
		]);
	});

	it('only the groups when one’s own are not allowed; none at all is empty', () => {
		expect(installScopes(false, [group(4, 'Book club', 'groupAdmin')]).map((s) => s.value)).toEqual(['group-4']);
		expect(installScopes(false, [group(5, 'Class', 'member')])).toEqual([]);
	});
});

describe('readBackRows', () => {
	const back = {
		format: 'yomitan',
		name: 'CN grammar notes',
		version: '3',
		language: 'zh',
		fileLanguage: 'zh',
		license: 'Your own copy',
		attribution: 'CC BY-SA 4.0',
		terms: 4200,
		kanji: 10,
		bytes: 1000,
		fits: true
	};

	it('format with what it holds, name, language with the entry count, licence', () => {
		expect(readBackRows(back)).toEqual([
			{ label: 'Format', value: 'Yomitan / Yomichan · terms and kanji' },
			{ label: 'Name', value: 'CN grammar notes' },
			{ label: 'Language', value: 'Chinese · 4,210 entries' },
			{ label: 'Licence', value: 'CC BY-SA 4.0' }
		]);
	});

	it('terms only, kanji only', () => {
		expect(readBackRows({ ...back, kanji: 0 })[0].value).toBe('Yomitan / Yomichan · terms');
		expect(readBackRows({ ...back, terms: 0, kanji: 1 })[2].value).toBe('Chinese · 1 entry');
		expect(readBackRows({ ...back, terms: 0 })[0].value).toBe('Yomitan / Yomichan · kanji');
	});
});
