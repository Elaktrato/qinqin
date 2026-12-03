import { describe, expect, it } from 'vitest';
import { cramSelection } from './cram';

describe('cramSelection (#305 + #303: Cram these cards)', () => {
	it('crams exactly the selected cards, in the order shown, and returns to the browser', () => {
		const config = cramSelection(['c-vocab-2', 'c-writing-7', 'c-vocab-2'], '/flashcards/cards?tag=leech', 7);
		expect(config.cardIds).toEqual(['c-vocab-2', 'c-writing-7']);
		expect(config.practice).toEqual({ type: 'cram', source: 'cards', size: null });
		expect(config.from).toBe('/flashcards/cards?tag=leech');
		expect(config.seed).toBe(7);
	});
});
