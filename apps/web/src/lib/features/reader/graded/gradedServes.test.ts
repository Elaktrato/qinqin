import { describe, expect, it } from 'vitest';
import { gradedServes, lengthKey } from './catalogue';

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

describe('lengthKey', () => {
	it('counts words for a language written with spaces, characters for Chinese and Japanese', () => {
		expect(lengthKey('de')).toBe('reader.graded.lengthWords');
		expect(lengthKey('ru')).toBe('reader.graded.lengthWords');
		expect(lengthKey('pt')).toBe('reader.graded.lengthWords');
		for (const language of ['ms', 'es', 'lt', 'ko']) expect(lengthKey(language)).toBe('reader.graded.lengthWords');
		expect(lengthKey('zh')).toBe('reader.graded.length');
		expect(lengthKey('ja')).toBe('reader.graded.length');
	});
});
