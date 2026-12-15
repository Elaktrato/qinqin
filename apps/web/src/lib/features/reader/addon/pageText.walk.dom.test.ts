import { afterEach, describe, expect, it } from 'vitest';
import { blockOf, pageRuns, type PageRuns } from './pageText';

// pageRuns walks outward from the hovered node and stops once it has read enough on each side. These tests compare it
// with the whole-block walk it replaced (kept here as the reference) on many DOM shapes: both must give the same
// nodes and the same index for every text node of the page.

const SKIP = new Set(['SCRIPT', 'STYLE', 'NOSCRIPT', 'TEMPLATE', 'TEXTAREA', 'INPUT', 'SELECT', 'RT', 'RP']);
const READ_AROUND = 1000;

function skipped(node: Node, top: Element | null): boolean {
	for (let el = node.parentElement; el !== null && el !== top; el = el.parentElement)
		if (SKIP.has(el.tagName)) return true;
	return false;
}

/** The whole-block walk pageRuns used before: every text node of the block, then a slice around `hit`. */
function referencePageRuns(hit: Text): PageRuns | null {
	if (skipped(hit, null)) return null;
	const block = blockOf(hit);
	if (block === null) return null;
	const all: Text[] = [];
	const walker = hit.ownerDocument.createTreeWalker(block, NodeFilter.SHOW_TEXT);
	for (let n = walker.nextNode(); n !== null; n = walker.nextNode()) {
		if (n === hit || !skipped(n, block)) all.push(n as Text);
	}
	const at = all.indexOf(hit);
	if (at < 0) return null;
	let from = at;
	for (let before = 0; from > 0 && before < READ_AROUND;) before += all[--from].data.length;
	let to = at + 1;
	for (let after = 0; to < all.length && after < READ_AROUND;) after += all[to++].data.length;
	const nodes = all.slice(from, to);
	return { nodes, runs: nodes.map((n) => ({ text: n.data })), index: at - from };
}

function textNodes(root: Node): Text[] {
	const out: Text[] = [];
	const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
	for (let n = walker.nextNode(); n !== null; n = walker.nextNode()) out.push(n as Text);
	return out;
}

/** Both walks agree on `hit`: the same nodes (by identity), runs and index, or both null. */
function expectSame(hit: Text): void {
	const want = referencePageRuns(hit);
	const got = pageRuns(hit);
	if (want === null) {
		expect(got).toBeNull();
		return;
	}
	expect(got).not.toBeNull();
	expect(got!.index).toBe(want.index);
	expect(got!.runs).toEqual(want.runs);
	expect(got!.nodes.length).toBe(want.nodes.length);
	got!.nodes.forEach((n, i) => expect(n).toBe(want.nodes[i]));
}

/** A small seeded generator (mulberry32), so a failing shape can be rebuilt. */
function random(seed: number): () => number {
	let a = seed >>> 0;
	return () => {
		a = (a + 0x6d2b79f5) >>> 0;
		let t = a;
		t = Math.imul(t ^ (t >>> 15), t | 1);
		t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
		return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
	};
}

const WORDS = ['', '猫', '東京に行きました。', 'Hello there. ', '漢字', 'a', '。', '昨日は雨でした。今日は晴れ。'];

/** A random tree of inline, ruby, skipped, hidden and nested block elements, some text nodes long or empty. */
function build(parent: Node, rnd: () => number, depth: number): void {
	const count = 1 + Math.floor(rnd() * 6);
	for (let i = 0; i < count; i++) {
		const pick = rnd();
		if (depth >= 4 || pick < 0.35) {
			const long = rnd() < 0.15;
			const word = WORDS[Math.floor(rnd() * WORDS.length)];
			parent.appendChild(document.createTextNode(long ? word.repeat(50 + Math.floor(rnd() * 200)) : word));
			continue;
		}
		let el: HTMLElement;
		if (pick < 0.55) el = document.createElement(['span', 'b', 'a', 'em'][Math.floor(rnd() * 4)]);
		else if (pick < 0.65) {
			el = document.createElement('ruby');
			el.append('漢字');
			const rt = document.createElement('rt');
			rt.textContent = 'かんじ';
			const rp = document.createElement('rp');
			rp.textContent = '(';
			el.append(rp, rt);
		} else if (pick < 0.75) {
			el = document.createElement(['script', 'style', 'textarea', 'noscript'][Math.floor(rnd() * 4)]);
			el.textContent = '/* 秘密 */'.repeat(1 + Math.floor(rnd() * 100));
			parent.appendChild(el);
			continue;
		} else if (pick < 0.82) {
			el = document.createElement('span');
			el.style.display = 'none';
		} else el = document.createElement(['div', 'p'][Math.floor(rnd() * 2)]);
		parent.appendChild(el);
		build(el, rnd, depth + 1);
	}
}

afterEach(() => {
	document.body.innerHTML = '';
});

describe('pageRuns walks outward with the same result as the whole-block walk', () => {
	it('on random trees of inline, ruby, skipped, hidden and nested block elements, for every text node', () => {
		let hits = 0;
		for (let seed = 1; seed <= 60; seed++) {
			document.body.innerHTML = '';
			const root = document.createElement('div');
			document.body.appendChild(root);
			build(root, random(seed), 0);
			for (const hit of textNodes(document.body)) {
				expectSame(hit);
				hits++;
			}
		}
		expect(hits).toBeGreaterThan(1000);
	});

	it('on the fixed shapes of the reader: nested inline elements, ruby, scripts and form fields', () => {
		document.body.innerHTML =
			'<div><p>昨日は<a href="#"><b><i>東</i>京</b></a>に<ruby>行<rp>(</rp><rt>い</rt><rp>)</rp></ruby>きました。' +
			'<script>var s = "x";</script><textarea>入力</textarea><select><option>選</option></select>' +
			'<span style="display:none">隠れた</span>終わり。</p><p>次の段落。</p></div>';
		for (const hit of textNodes(document.body)) expectSame(hit);
	});

	it('on a block of many short spans, hovered at the start, the middle and the end', () => {
		const block = document.createElement('div');
		for (let i = 0; i < 5000; i++) {
			const span = document.createElement('span');
			span.textContent = i % 7 === 0 ? '' : `語${i}。`;
			block.appendChild(span);
			if (i % 500 === 0)
				block.appendChild(document.createElement('script')).textContent = `/* ${'x'.repeat(5000)} */`;
		}
		document.body.appendChild(block);
		const all = textNodes(block);
		for (const at of [0, 1, 2, 100, 1000, 2500, all.length - 3, all.length - 2, all.length - 1])
			expectSame(all[at]);
	});

	it('on a chat log of lines and breaks, and on single long text nodes around the budget', () => {
		const block = document.createElement('div');
		for (let i = 0; i < 3000; i++) block.append(`行${i}です。`, document.createElement('br'));
		document.body.appendChild(block);
		const all = textNodes(block);
		for (const at of [0, 1, 1500, all.length - 1]) expectSame(all[at]);

		document.body.innerHTML = '';
		for (const len of [999, 1000, 1001]) {
			const p = document.createElement('p');
			p.append('前'.repeat(len), document.createElement('b'), '後'.repeat(len));
			p.querySelector('b')!.textContent = '中';
			p.append('末');
			document.body.appendChild(p);
		}
		for (const hit of textNodes(document.body)) expectSame(hit);
	});
});
