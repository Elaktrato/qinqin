import { describe, expect, it } from 'vitest';
import type { SegmentMatch } from '#lib/api/types.ts';
import type { Piece } from '../smartReadings';
import { lineParts } from './lineParts';

const match = (start: number, end: number): SegmentMatch =>
	({ surface: '', start, end, lemma: '', reason: '', entries: [{ id: start + 1 }] }) as unknown as SegmentMatch;
const piece = (start: number, end: number, rt: string, concealed = false): Piece => ({
	start,
	end,
	rt,
	concealed,
	source: 'dict'
});

describe('lineParts', () => {
	it('cuts a line into words (tappable) and the text between them', () => {
		const parts = lineParts('我是学生。', [match(0, 1), match(1, 2), match(2, 4)], []);
		expect(parts.map((p) => [p.start, p.word, p.text])).toEqual([
			[0, true, '我'],
			[1, true, '是'],
			[2, true, '学生'],
			[4, false, '。']
		]);
		expect(parts[2].segments).toEqual([{ text: '学生' }]);
	});

	it('puts each reading over its part of a word, as the Reader does', () => {
		const parts = lineParts('食べ物です', [match(0, 3), match(3, 5)], [piece(0, 1, 'た'), piece(2, 3, 'もの')]);
		expect(parts[0].segments).toEqual([{ text: '食', rt: 'た' }, { text: 'べ' }, { text: '物', rt: 'もの' }]);
		expect(parts[1].segments).toEqual([{ text: 'です' }]);
	});

	it('leaves out a concealed reading (a known word in smart mode) and one across a word edge', () => {
		const parts = lineParts('你好吗', [match(0, 2), match(2, 3)], [piece(0, 2, 'nǐ hǎo', true), piece(1, 3, 'x')]);
		expect(parts[0].segments).toEqual([{ text: '你好' }]);
		expect(parts[1].segments).toEqual([{ text: '吗' }]);
	});

	it('is the plain line until the words are known, with code-point offsets', () => {
		expect(lineParts('𠮷野家', [], [])).toEqual([
			{ start: 0, word: false, text: '𠮷野家', segments: [{ text: '𠮷野家' }] }
		]);
		expect(lineParts('', [], [])).toEqual([]);
	});
});
