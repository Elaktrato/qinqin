import { describe, expect, it } from 'vitest';
import { stemPieces, textBlocks } from './stem';

describe('stemPieces', () => {
	it('splits underlines, blanks and numbered blanks from the text', () => {
		expect(stemPieces('彼の__態度__は＿＿＿ ＿★＿だ[12]。')).toEqual([
			{ kind: 'text', text: '彼の' },
			{ kind: 'underline', text: '態度' },
			{ kind: 'text', text: 'は' },
			{ kind: 'blank', star: false },
			{ kind: 'text', text: ' ' },
			{ kind: 'blank', star: true },
			{ kind: 'text', text: 'だ' },
			{ kind: 'number', n: 12 },
			{ kind: 'text', text: '。' }
		]);
		expect(stemPieces('ふつうの文')).toEqual([{ kind: 'text', text: 'ふつうの文' }]);
	});
});

describe('textBlocks', () => {
	it('splits paragraphs at blank lines and keeps single line breaks', () => {
		expect(textBlocks('一行目\n二行目\n\n次の段落')).toEqual([
			{ kind: 'paragraph', lines: ['一行目', '二行目'] },
			{ kind: 'paragraph', lines: ['次の段落'] }
		]);
	});

	it('reads a table, leaving out its rule line', () => {
		expect(textBlocks('お知らせ\n| 日 | 時間 |\n|---|:---:|\n| 月 | 10時 |\n| 火 | 11時 |\n後書き')).toEqual([
			{ kind: 'paragraph', lines: ['お知らせ'] },
			{
				kind: 'table',
				head: ['日', '時間'],
				rows: [
					['月', '10時'],
					['火', '11時']
				]
			},
			{ kind: 'paragraph', lines: ['後書き'] }
		]);
	});
});
