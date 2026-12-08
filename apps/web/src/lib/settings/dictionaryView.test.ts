import { describe, expect, it } from 'vitest';
import { dictionaryScopeLabel } from './dictionaryView';

// Who a dictionary is installed for, as its row and page say it (#366 SettingsData, DictionaryDetail).
describe('dictionaryScopeLabel', () => {
	it('everyone, a group by name, or only you', () => {
		expect(dictionaryScopeLabel({ scope: 'server' })).toBe('Everyone');
		expect(dictionaryScopeLabel({})).toBe('Everyone');
		expect(dictionaryScopeLabel({ scope: 'group', groupName: 'Book club' })).toBe('Book club');
		expect(dictionaryScopeLabel({ scope: 'group' })).toBe('A group');
		expect(dictionaryScopeLabel({ scope: 'personal' })).toBe('Only you');
	});
});
