import { describe, expect, it } from 'vitest';
import { searchTextAfter } from './searchText';

describe('searchTextAfter (#305: the search field follows Back and Forward)', () => {
	it('keeps what is typed while the address carries what the page sent', () => {
		expect(searchTextAfter('cat', 'cat', 'cats')).toBe('cats');
	});
	it('takes the address when it changed on its own (Back, Forward, a saved filter)', () => {
		expect(searchTextAfter('dog', 'cat', 'cats')).toBe('dog');
		expect(searchTextAfter('', 'cat', 'cat')).toBe('');
	});
});
