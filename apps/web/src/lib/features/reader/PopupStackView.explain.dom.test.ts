// Explain this sentence's wiring in the lookup stack: offered on the selection bar only with an explainer and the
// session's AI ready (an AI key and the AI switch on); choosing it closes the lookup, drops the page's selection and
// opens the sheet.
import { setAi, testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import PopupStackView from './PopupStackView.svelte';
import type { PickedSelection } from './selectionLookup';
import { SentenceExplainer } from './sentenceExplainer.svelte';
import type { LookupController } from './useLookup.svelte';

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

const picked: PickedSelection = {
	span: { p: 0, start: 2, end: 3 },
	target: { start: 2, end: 3, text: '水', kind: 'word' },
	paragraph: '私は水を飲みます。学校に行きます。',
	copy: '水'
};

function fakeLookup() {
	const lookup = {
		picked: picked as PickedSelection | null,
		info: null,
		stack: { frames: [] },
		closeNested() {},
		close: vi.fn(() => (lookup.picked = null)),
		wordParagraph: () => null,
		lookUpPicked: vi.fn(async () => {}),
		dismissPicked: vi.fn(),
		keepWordAbove: vi.fn()
	};
	return lookup;
}

function explainer() {
	return new SentenceExplainer({
		language: () => 'ja',
		textLang: () => 'ja',
		workspaceId: () => null,
		ask: vi.fn(async () => ({
			translation: 'I drink water.',
			words: [{ text: '水', reading: 'みず', meaning: 'water', role: 'object' }],
			grammar: [],
			provider: 'anthropic',
			model: 'm',
			createdAt: '2026-12-25T10:00:00Z',
			saved: false
		}))
	});
}

function mount(ex: SentenceExplainer | null, aiEnabled = true, key = true) {
	setAi(ctx.session, key);
	ctx.session.features.set({ list: [{ id: 'ai', enabled: aiEnabled }], status: 'ready' });
	const lookup = fakeLookup();
	render(PopupStackView, {
		props: { lookup: lookup as unknown as LookupController, explainer: ex },
		context: ctx.context
	});
	return lookup;
}

const toolbarButtons = () =>
	screen
		.getByRole('toolbar', { name: 'Selected text' })
		.querySelectorAll('button')
		.values()
		.map((b) => b.textContent?.trim())
		.toArray();

describe('PopupStackView Explain this sentence', () => {
	it('opens the sheet on the selection’s sentence, closing the lookup and the page selection', async () => {
		const ex = explainer();
		const lookup = mount(ex);
		expect(toolbarButtons()).toContain('Explain');
		const remove = vi.spyOn(window.getSelection()!, 'removeAllRanges');
		await fireEvent.click(screen.getByRole('button', { name: 'Explain' }));
		expect(lookup.close).toHaveBeenCalled();
		expect(remove).toHaveBeenCalled();
		expect(ex.sentence).toBe('私は水を飲みます。');
		expect(await screen.findByRole('dialog', { name: 'Explain this sentence' })).toBeTruthy();
		await screen.findByText('I drink water.');
	});

	it('is not offered without an explainer', () => {
		mount(null);
		expect(toolbarButtons()).toEqual(['Look up', 'Copy']);
	});

	it('is not offered without an AI key', () => {
		mount(explainer(), true, false);
		expect(toolbarButtons()).toEqual(['Look up', 'Copy']);
	});

	it('is not offered when the AI features are switched off', () => {
		mount(explainer(), false);
		expect(toolbarButtons()).toEqual(['Look up', 'Copy']);
	});

	it('appears once the session’s AI status says a key is there', async () => {
		mount(explainer(), true, false);
		expect(toolbarButtons()).toEqual(['Look up', 'Copy']);
		setAi(ctx.session, true);
		await vi.waitFor(() => expect(toolbarButtons()).toContain('Explain'));
	});
});
