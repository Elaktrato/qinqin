// The face header's tags (#486): one line, level first, at most three places with "+n", no duplicates.
import { describe, expect, it } from 'vitest';
import { faceTags } from './faceTags';

const labels = (out: ReturnType<typeof faceTags>) => out.shown.map((tag) => tag.label);

describe('faceTags (#486)', () => {
	it('the level deck beside its level shows once (the owner screenshot: HSK 3.0 (characters) · HSK 1)', () => {
		const out = faceTags({ level: 'HSK 3.0 (characters) HSK 1', deck: 'HSK 3.0 (characters) · HSK 1' });
		expect(labels(out)).toEqual(['HSK 3.0 (characters) HSK 1']);
		expect(out.more).toBe(0);
	});

	it('order: the level, the status of this showing, then the deck (in the accent)', () => {
		const out = faceTags({ level: 'HSK 1', deck: 'Travel', status: ['Again, look 2 of 3'] });
		expect(out.shown).toEqual([
			{ label: 'HSK 1', tone: 'neutral' },
			{ label: 'Again, look 2 of 3', tone: 'neutral' },
			{ label: 'Travel', tone: 'accent' }
		]);
		expect(out.more).toBe(0);
	});

	it('at most three places: the last becomes "+n" for the rest', () => {
		const out = faceTags({ level: 'HSK 1', deck: 'Travel', status: ['Practice', 'Again, look 2 of 3', 'New'] });
		expect(labels(out)).toEqual(['HSK 1', 'Practice']);
		expect(out.more).toBe(3);
	});

	it('a duplicate status takes no place', () => {
		const out = faceTags({ level: 'HSK 1', status: ['New', 'new'], deck: 'General' });
		expect(labels(out)).toEqual(['HSK 1', 'New', 'General']);
		expect(out.more).toBe(0);
	});

	it('no tags: nothing', () => {
		expect(faceTags({})).toEqual({ shown: [], more: 0 });
		expect(faceTags({ level: null, deck: '', status: [] })).toEqual({ shown: [], more: 0 });
	});
});
