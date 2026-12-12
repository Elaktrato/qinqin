import { afterEach, describe, expect, it } from 'vitest';
import { cutSentence, pageRuns, rangeOf } from './pageText';

// The DOM walk of the content script (#58): the hovered block's text nodes, scripts and ruby readings left out.
afterEach(() => {
	document.body.innerHTML = '';
});

function textNode(selector: string): Text {
	const el = document.querySelector(selector)!;
	return el.firstChild as Text;
}

describe('pageRuns', () => {
	it('reads the block around the hovered node, inline elements included', () => {
		document.body.innerHTML =
			'<div><p id="p">昨日は<a href="#">東京</a>に<b>行きました</b>。</p><p>次の段落。</p></div>';
		const page = pageRuns(textNode('a'))!;
		expect(page.runs.map((r) => r.text)).toEqual(['昨日は', '東京', 'に', '行きました', '。']);
		expect(page.index).toBe(1);
		expect(cutSentence(page.runs, page.index, 0)).toEqual({
			sentence: '昨日は東京に行きました。',
			offset: 3,
			start: 0
		});
	});

	it('leaves ruby readings, scripts and styles out', () => {
		document.body.innerHTML =
			'<p id="p"><ruby>漢字<rt>かんじ</rt></ruby>を<script>var x = "秘密";</script><style>.a{}</style>読む。</p>';
		const page = pageRuns(textNode('ruby'))!;
		expect(page.runs.map((r) => r.text).join('')).toBe('漢字を読む。');
	});

	it('refuses a node inside a script or a form field', () => {
		document.body.innerHTML = '<p><script>猫</script></p>';
		expect(pageRuns(textNode('script'))).toBeNull();
	});

	it('maps a sentence span back to a DOM range', () => {
		document.body.innerHTML = '<p>昨日は<a href="#">東京</a>に行きました。</p>';
		const page = pageRuns(textNode('a'))!;
		expect(rangeOf(page, 3, 5)!.toString()).toBe('東京');
		expect(rangeOf(page, 2, 6)!.toString()).toBe('は東京に');
	});
});
