import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/library-sharing/api.json';
import {
	isLinkedCopy,
	LIBRARY_SHARE_LIMITS,
	LINKED_SOURCE,
	type AuthoredHighlight,
	type BookShare,
	type GroupHighlights,
	type ListedBook
} from './libraryShare';

// docs/contracts/library-sharing/api.json (compared with a live server by contract_library_share_test.go): every
// answer has exactly the members the client's types read.
const keys = (o: object) => Object.keys(o).sort();
const sorted = (k: string[]) => [...k].sort();

describe('library-sharing api.json', () => {
	it('the share, the list and the group highlights', () => {
		expect(keys(fx.share.answer.share)).toEqual(sorted(['bookId', 'groups'] satisfies (keyof BookShare)[]));
		for (const l of [...fx.list.answer.withMe, ...fx.list.answer.mine])
			expect(keys(l)).toEqual(
				sorted([
					'bookId',
					'title',
					'author',
					'language',
					'chapterCount',
					'attribution',
					'licenseNote',
					'owner',
					'mine',
					'groups',
					'copies',
					'sharedAt'
				] satisfies (keyof ListedBook)[])
			);
		expect(keys(fx.highlights.answer)).toEqual(
			sorted(['enabled', 'show', 'highlights'] satisfies (keyof GroupHighlights)[])
		);
		for (const h of fx.highlights.answer.highlights)
			expect(keys(h)).toEqual(
				sorted([
					'author',
					'chapter',
					'paragraph',
					'start',
					'end',
					'text',
					'color',
					'note'
				] satisfies (keyof AuthoredHighlight)[])
			);
	});
	it('the linked source and the limits', () => {
		expect(LINKED_SOURCE).toBe(fx.linkedSource);
		expect(isLinkedCopy({ source: fx.linkedSource })).toBe(true);
		expect(isLinkedCopy({ source: 'upload' })).toBe(false);
		expect(LIBRARY_SHARE_LIMITS.maxGroups).toBe(fx.limits.maxGroups);
	});
});
