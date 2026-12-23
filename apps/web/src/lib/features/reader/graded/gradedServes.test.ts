import { describe, expect, it } from 'vitest';
import { gradedServes } from './catalogue';

describe('gradedServes', () => {
	const sources = [
		{ id: 'graded', name: 'Graded readers', languages: ['ja', 'zh'] },
		{ id: 'gutenberg', name: 'Project Gutenberg', languages: ['zh', 'ja', 'de', 'ru', 'pt'] }
	];

	it('is true only for a language the graded readers have texts in', () => {
		expect(gradedServes(sources, 'zh')).toBe(true);
		expect(gradedServes(sources, 'de')).toBe(false);
		expect(gradedServes([], 'ja')).toBe(false);
	});
});
