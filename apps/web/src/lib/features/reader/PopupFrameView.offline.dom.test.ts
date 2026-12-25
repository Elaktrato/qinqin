// The Reader popup offline (#455): results matched on the device carry `offline: true`, and the frame says
// "Offline match" above them; a server answer shows no note.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { LookupResult } from '#lib/api/types.ts';
import PopupFrameView from './PopupFrameView.svelte';
import type { PopupFrame } from './popupStackCore';
import type { LookupController, StackInfo } from './useLookup.svelte';

let ctx: TestContext;
beforeEach(() => {
	ctx = testContext();
	vi.stubGlobal(
		'ResizeObserver',
		class {
			observe() {}
			unobserve() {}
			disconnect() {}
		}
	);
});
afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

const result = (over: Partial<LookupResult> = {}): LookupResult => ({
	entryId: 7,
	kind: 'word',
	term: '书店',
	reading: 'shū diàn',
	forms: [{ text: '书店', flags: [] }],
	readings: [{ type: 'pinyin', value: 'shū diàn', plain: 'shudian', flags: [] }],
	matched: '书店',
	start: 0,
	end: 2,
	reasons: [],
	tags: [],
	frequencies: [],
	senses: [
		{
			dictionaryId: 1,
			dictionaryName: 'CC-CEDICT',
			pos: [],
			tags: [],
			glosses: ['bookstore'],
			xrefs: [],
			glossLanguage: 'en'
		}
	],
	pri: 0,
	levels: [],
	...over
});

function mount(results: LookupResult[]) {
	const lookup = {
		popups: { shiftHeld: false, enter() {}, leave() {}, move() {} },
		hold() {},
		closeFrame() {}
	} as unknown as LookupController;
	const frame: PopupFrame = {
		id: 1,
		depth: 1,
		anchor: { x: 10, y: 10, w: 20, h: 20 },
		text: '书店',
		offset: 0,
		results
	};
	const info = {
		mode: 'selection',
		lang: 'zh',
		textLang: 'zh-Hans',
		note: '',
		paragraph: '书店'
	} as unknown as StackInfo;
	render(PopupFrameView, {
		props: { frame, info, lookup, studyWorkspaceId: null, sheet: true },
		context: ctx.context
	});
}

describe('PopupFrameView offline (#455)', () => {
	it('says "Offline match" above results matched on the device', () => {
		mount([{ ...result(), offline: true } as LookupResult]);
		const note = screen.getByRole('status');
		expect(note.textContent).toContain('Offline match');
		expect(note.textContent).toContain('the longest word that starts here');
		expect(screen.getByText('bookstore')).toBeTruthy();
	});

	it("shows no note for the server's answer", () => {
		mount([result()]);
		expect(screen.queryByText('Offline match')).toBeNull();
	});
});

describe('PopupFrameView Explain this sentence', () => {
	function mountExplain(explain: ((s: string) => void) | null, paragraph: string, depth = 1) {
		const lookup = {
			popups: { shiftHeld: false, enter() {}, leave() {}, move() {} },
			hold() {},
			closeFrame() {}
		} as unknown as LookupController;
		const frame: PopupFrame = {
			id: 1,
			depth,
			anchor: { x: 10, y: 10, w: 20, h: 20 },
			text: '书店',
			offset: 0,
			results: [result({ start: 6, end: 8 })]
		};
		const info = {
			mode: 'selection',
			lang: 'zh',
			textLang: 'zh-Hans',
			note: '',
			paragraph
		} as unknown as StackInfo;
		render(PopupFrameView, {
			props: { frame, info, lookup, studyWorkspaceId: null, sheet: true, explain },
			context: ctx.context
		});
	}

	it("the root popup offers the word's sentence", async () => {
		const explain = vi.fn();
		mountExplain(explain, '我很累。我去书店。他也去。');
		screen.getByRole('button', { name: 'Explain this sentence' }).click();
		expect(explain).toHaveBeenCalledWith('我去书店。');
	});

	it('offers nothing without explain, without a paragraph or in a nested popup', () => {
		mountExplain(null, '我去书店。');
		mountExplain(vi.fn(), '');
		mountExplain(vi.fn(), '我去书店。', 2);
		expect(screen.queryByRole('button', { name: 'Explain this sentence' })).toBeNull();
	});
});
