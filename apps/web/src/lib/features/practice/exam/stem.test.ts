import { describe, expect, it } from 'vitest';
import { plainText, printsGaps, rubyReading, stemPieces, textBlocks } from './stem';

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

	it('splits a gap of spaces between full-width brackets, not brackets with text', () => {
		expect(stemPieces('Ich （　　） aus Polen.（ ）（ja）')).toEqual([
			{ kind: 'text', text: 'Ich ' },
			{ kind: 'gap', text: '（　　）' },
			{ kind: 'text', text: ' aus Polen.' },
			{ kind: 'gap', text: '（ ）' },
			{ kind: 'text', text: '（ja）' }
		]);
	});
});

describe('pinyin over each word', () => {
	it('reads {word|reading} groups as ruby pieces beside the rest', () => {
		expect(stemPieces('{你|nǐ}{喝|hē}（　　）{吗|ma}？')).toEqual([
			{ kind: 'ruby', text: '你', reading: 'nǐ' },
			{ kind: 'ruby', text: '喝', reading: 'hē' },
			{ kind: 'gap', text: '（　　）' },
			{ kind: 'ruby', text: '吗', reading: 'ma' },
			{ kind: 'text', text: '？' }
		]);
	});

	it('gives the plain text and the reading word by word', () => {
		expect(plainText('{不|bú}{去|qù}{学校|xuéxiào}')).toBe('不去学校');
		expect(rubyReading('{不|bú}{去|qù}{学校|xuéxiào}')).toBe('bú qù xuéxiào');
		expect(rubyReading('不去学校')).toBe('');
		expect(plainText('[1] __a__')).toBe('[1] __a__');
	});

	it('keeps a group whole in a table cell', () => {
		expect(textBlocks('| {时间|shíjiān} | {地方|dìfang} |')).toEqual([
			{ kind: 'table', head: ['{时间|shíjiān}', '{地方|dìfang}'], rows: [] }
		]);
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

describe('printsGaps', () => {
	it('prints the brackets on Japanese, Chinese and Korean papers only', () => {
		for (const lang of ['ja', 'zh', 'zh-Hant', 'ko']) expect(printsGaps(lang)).toBe(true);
		for (const lang of ['de', 'hr', 'en']) expect(printsGaps(lang)).toBe(false);
	});
});
