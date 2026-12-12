import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { LookupResult } from '#lib/api/types.ts';
import { HOVER_GRACE_MS } from '../hoverLookup';
import type { LookupFn } from '../lookupCache';
import type { PageMessage } from './protocol';
import { FrameHost } from './frameHost.svelte';

// The add-on frame's popup host (#58): the reader's hover rules (HoverLookup) driven by the page's point messages.
function result(entryId: number, start: number, end: number, term = '猫'): LookupResult {
	return {
		entryId,
		kind: 'word',
		term,
		matched: term,
		start,
		end,
		forms: [],
		readings: [],
		reasons: [],
		tags: [],
		frequencies: [],
		senses: [],
		levels: []
	} as unknown as LookupResult;
}

const anchor = { x: 10, y: 20, w: 16, h: 18 };

describe('FrameHost', () => {
	let posted: PageMessage[];
	let lookup: ReturnType<typeof vi.fn<LookupFn>>;
	let host: FrameHost;
	beforeEach(() => {
		vi.useFakeTimers();
		posted = [];
		lookup = vi.fn<LookupFn>(async (_lang, _text, offset) => [result(7, offset, offset + 2, '学生')]);
		host = new FrameHost({ lookup, lang: () => 'zh', textLang: () => 'zh-Hans', post: (m) => posted.push(m) });
	});
	afterEach(() => vi.useRealTimers());

	it('looks up the hovered offset of the sentence and opens the root popup there', async () => {
		host.receive({ type: 'point', sentence: '我是大学生。', offset: 3, anchor });
		await vi.runAllTimersAsync();
		expect(lookup).toHaveBeenCalledWith('zh', '我是大学生。', 3, undefined, expect.any(AbortSignal));
		expect(host.stack.frames).toHaveLength(1);
		expect(host.stack.frames[0]).toMatchObject({ depth: 1, anchor, text: '学生', offset: 3 });
		expect(host.info).toMatchObject({
			mode: 'hover',
			lang: 'zh',
			textLang: 'zh-Hans',
			paragraph: '我是大学生。',
			source: null,
			autoSave: false
		});
		expect(posted).toEqual([{ type: 'shown', start: 3, end: 5 }]);
	});

	it('closes after the reader’s grace delay once the pointer is on no word', async () => {
		host.receive({ type: 'point', sentence: '我是大学生。', offset: 3, anchor });
		await vi.runAllTimersAsync();
		host.receive({ type: 'noWord' });
		await vi.advanceTimersByTimeAsync(HOVER_GRACE_MS - 1);
		expect(host.stack.frames).toHaveLength(1);
		await vi.advanceTimersByTimeAsync(1);
		expect(host.stack.frames).toHaveLength(0);
		expect(host.info).toBeNull();
		expect(posted.at(-1)).toEqual({ type: 'closed' });
	});

	it('keeps the popup while the pointer stays on the shown word', async () => {
		host.receive({ type: 'point', sentence: '我是大学生。', offset: 3, anchor });
		await vi.runAllTimersAsync();
		host.receive({ type: 'point', sentence: '我是大学生。', offset: 4, anchor: { ...anchor, x: 26 } });
		await vi.runAllTimersAsync();
		expect(lookup).toHaveBeenCalledTimes(1);
		expect(host.stack.frames).toHaveLength(1);
	});

	it('a word in another sentence is a new lookup even at the same offset', async () => {
		host.receive({ type: 'point', sentence: '我是大学生。', offset: 3, anchor });
		await vi.runAllTimersAsync();
		host.receive({ type: 'point', sentence: '他是大学生吗？', offset: 3, anchor: { ...anchor, y: 60 } });
		await vi.runAllTimersAsync();
		expect(lookup).toHaveBeenCalledTimes(2);
		expect(host.info?.paragraph).toBe('他是大学生吗？');
		expect(host.stack.frames[0].anchor.y).toBe(60);
	});

	it('shows no popup when nothing is found', async () => {
		lookup.mockResolvedValueOnce([]);
		host.receive({ type: 'point', sentence: '我是大学生。', offset: 3, anchor });
		await vi.runAllTimersAsync();
		expect(host.stack.frames).toHaveLength(0);
		expect(posted).toEqual([]);
	});

	it('close and closing the root frame end the stack and tell the page', async () => {
		host.receive({ type: 'point', sentence: '我是大学生。', offset: 3, anchor });
		await vi.runAllTimersAsync();
		host.closeFrame(host.stack.frames[0].id);
		expect(host.stack.frames).toHaveLength(0);
		expect(posted.at(-1)).toEqual({ type: 'closed' });
		host.receive({ type: 'point', sentence: '我是大学生。', offset: 3, anchor });
		await vi.runAllTimersAsync();
		host.receive({ type: 'close' });
		expect(host.stack.frames).toHaveLength(0);
	});

	it('a held menu keeps the popup past the grace delay', async () => {
		host.receive({ type: 'point', sentence: '我是大学生。', offset: 3, anchor });
		await vi.runAllTimersAsync();
		host.hold(true);
		host.receive({ type: 'noWord' });
		await vi.advanceTimersByTimeAsync(HOVER_GRACE_MS * 4);
		expect(host.stack.frames).toHaveLength(1);
		host.hold(false);
		await vi.advanceTimersByTimeAsync(HOVER_GRACE_MS);
		expect(host.stack.frames).toHaveLength(0);
	});

	it('reports the popups’ rectangles to the page once they change', () => {
		host.reportRects([{ x: 1, y: 2, w: 300, h: 200 }]);
		host.reportRects([{ x: 1, y: 2, w: 300, h: 200 }]);
		host.reportRects([]);
		expect(posted).toEqual([
			{ type: 'popups', rects: [{ x: 1, y: 2, w: 300, h: 200 }] },
			{ type: 'popups', rects: [] }
		]);
	});
});
