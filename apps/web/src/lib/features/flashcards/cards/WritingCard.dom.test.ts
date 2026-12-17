import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi, beforeEach } from 'vitest';
import type { Entry } from '#lib/api/types.ts';
import type { FlowItem } from '../session/cardFlow';

const { stub } = vi.hoisted(() => ({
	stub: async () => ({ default: (await import('./testing/WritingPadStub.svelte')).default })
}));
vi.mock('./WritingPad.svelte', stub);
vi.mock('#lib/writing/strokeData.ts', () => ({
	loadStrokeData: vi.fn(async () => ({
		strokes: ['M 0 0 L 1 1'],
		medians: [
			[
				[0, 0],
				[100, 100]
			]
		]
	}))
}));

import WritingCard from './WritingCard.svelte';
import CardHarness from '../face/testing/CardHarness.svelte';
import padSource from './WritingPad.svelte?raw';
import source from './WritingCard.svelte?raw';
import { loadStrokeData } from '#lib/writing/strokeData.ts';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const entry = {
	id: 3,
	language: 'zh',
	kind: 'word',
	written: '你好',
	readings: [{ type: 'pinyin', value: 'nǐ hǎo', plain: 'ni3hao3', ord: 0 }],
	senses: [
		{ dictionaryId: 1, dictionaryName: 'CC-CEDICT', packId: 'c', license: 'x', attribution: 'x', gloss: 'hello' }
	],
	variants: [],
	sentences: [],
	badges: []
} as unknown as Entry;
const item: FlowItem = { cardId: 'w3', kind: 'writing', entryId: 3, virtual: false, card: null };

afterEach(cleanup);

async function setup(over: Record<string, unknown> = {}) {
	const onDone = vi.fn();
	const props = { item, entry, chars: ['你', '好'], done: false, onDone, ...over };
	const view = render(CardHarness, {
		props: {
			card: WritingCard,
			cardProps: props,
			kindLabel: 'Write',
			hintPlan: { always: ['reading'], onRequest: [] }
		},
		context: ctx.context
	});
	await waitFor(() => expect(screen.getByRole('img')).toBeTruthy());
	return { onDone, props, ...view };
}

describe('WritingCard on the open page (#101)', () => {
	it('prompt shows the word with the current character as a box and the reading · meaning below', async () => {
		await setup();
		const prompt = document.querySelector('.face-prompt')!;
		expect(prompt.querySelector('.fp-word')?.textContent?.trim()).toBe('□□');
		expect(prompt.textContent).toContain('nǐ hǎo');
		expect(prompt.textContent).toContain('hello');
	});

	it('primary Show strokes reveals the current character (same outcome and suggestion as before)', async () => {
		const { onDone } = await setup({ chars: ['你'] });
		const show = screen.getByRole('button', { name: 'Show strokes' });
		expect(show.closest('.dock')).not.toBeNull();
		await fireEvent.click(show);
		await waitFor(() => expect(onDone).toHaveBeenCalledTimes(1));
		expect(onDone.mock.calls[0][0]).toEqual({ suggested: 1, meta: { mistakes: 0, hints: 1 } });
		expect(screen.getByRole('status').textContent).toContain('The character is 你.');
	});

	it('shows the after-done feedback in the answer region', async () => {
		const view = await setup({ chars: ['你'] });
		await fireEvent.click(screen.getByRole('button', { name: 'Show strokes' }));
		await waitFor(() => expect(screen.getByRole('status').textContent).toContain('The character is 你.'));
		await view.rerender({
			card: WritingCard,
			cardProps: { ...view.props, done: true },
			kindLabel: 'Write',
			done: true
		});
		const answer = document.querySelector('.face-answer')!;
		expect(answer.textContent).toContain('The character is 你.');
	});

	it('the Hint button and the character dots share one row above the pad, so the pad gets the height (#486)', async () => {
		const props = { item, entry, chars: ['你', '好'], done: false, onDone: vi.fn() };
		render(CardHarness, {
			props: {
				card: WritingCard,
				cardProps: props,
				kindLabel: 'Write',
				hintPlan: { always: [], onRequest: ['reading'] }
			},
			context: ctx.context
		});
		await waitFor(() => expect(screen.getByRole('img')).toBeTruthy());
		const hint = screen.getByRole('button', { name: 'Hint' });
		const dots = screen.getByRole('list', { name: 'Characters' });
		const row = hint.closest('.work-head');
		expect(row).not.toBeNull();
		expect(dots.closest('.work-head')).toBe(row);
		const pad = document.querySelector('.pad-wrap')!;
		expect(row!.compareDocumentPosition(pad) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
		expect(source).toMatch(/\.work-head\s*\{[^}]*display:\s*flex/);
		// The readings table costs a row per reading system: the writing face tightens its gaps instead (#486, CI's
		// writing-pad.spec: the pad shrank to 169 px on a 360 × 740 phone with the table at full spacing).
		expect(source).toMatch(/:global\(\.fc\.fc:has\(\.pad-wrap\)\)\s*\{[^}]*gap:\s*var\(--space-2\)/);
		expect(source).toMatch(/\.face-prompt\.face-prompt\)\s*\{[^}]*gap:\s*var\(--space-1\)/);
		// The pad refits when the face's tags change size (lib/writing/padSize.ts `watch`).
		expect(source).toMatch(
			/watch:\s*\(node: HTMLElement\) => \[node\.closest\('\.study-face'\)\?\.querySelector\('\.face-head'\)\]/
		);
	});

	it('the stroke hint is a secondary button in the work area', async () => {
		await setup();
		const hint = screen.getByRole('button', { name: 'Next stroke hint' });
		expect(hint.closest('.face-work')).not.toBeNull();
		expect(hint.classList.contains('secondary')).toBe(true);
	});

	it('the progress dots are a list with the existing labels', async () => {
		await setup();
		const dots = screen.getByRole('list', { name: 'Characters' });
		expect([...dots.querySelectorAll('li')].map((li) => li.getAttribute('aria-label'))).toEqual([
			'Character 1, current',
			'Character 2'
		]);
	});

	it('the canvas keeps role img and its label', async () => {
		await setup();
		expect(screen.getByRole('img', { name: 'Draw character 1 of 2, stroke by stroke' })).toBeTruthy();
	});

	it('the pad is a hairline square and reads its stroke colours from the tokens', () => {
		const style = padSource.slice(padSource.indexOf('<style'));
		expect(style).toMatch(/border:\s*1px solid var\(--hair\)/);
		expect(style).not.toMatch(/#[0-9a-fA-F]{3,8}\b|\brgba?\(/);
		expect(padSource).toMatch(/getPropertyValue\('--accent'\)/);
	});

	it('fills the finished character in --good', () => {
		expect(padSource).toMatch(/\.pad\.done\s+\.outline\s*\{[^}]*fill:\s*var\(--good\)/);
		expect(padSource).toMatch(/class:done=\{finished\}/);
	});
});

describe('WritingCard without stroke data (#101, prep-run item 2)', () => {
	it('keeps the fail path with its words and offers no Show strokes', async () => {
		vi.mocked(loadStrokeData).mockResolvedValueOnce(null);
		const onDone = vi.fn();
		render(CardHarness, {
			props: { card: WritingCard, cardProps: { item, entry, chars: ['你'], done: false, onDone } },
			context: ctx.context
		});
		const alert = await screen.findByRole('alert');
		expect(alert.textContent).toBe(
			'The writing pad could not load this character. Continue and grade this card yourself.'
		);
		expect(screen.queryByRole('button', { name: 'Show strokes' })).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
		expect(onDone.mock.calls[0][0].suggested).toBe(1);
	});

	it('offers no Show strokes while the data is loading', () => {
		vi.mocked(loadStrokeData).mockReturnValueOnce(new Promise(() => {}));
		render(CardHarness, {
			props: { card: WritingCard, cardProps: { item, entry, chars: ['你'], done: false, onDone: vi.fn() } },
			context: ctx.context
		});
		expect(screen.queryByRole('button', { name: 'Show strokes' })).toBeNull();
	});
});

// #503: the prompt's meaning follows the card workspace's dictionary order and leaves its hidden dictionaries out.
describe('WritingCard prompt in the dictionary order (#503)', () => {
	it('takes the meaning from the first dictionary of the order', async () => {
		const ws = {
			id: 7,
			language: 'zh',
			name: '',
			settings: { dictionaryOrder: [2, 1], hiddenDictionaries: [3] },
			updatedAt: 't'
		} as never;
		ctx.session.workspaces.set({ list: [ws], current: ws });
		const ordered = {
			...entry,
			senses: [
				{
					dictionaryId: 1,
					dictionaryName: 'CC-CEDICT',
					packId: 'c',
					license: 'x',
					attribution: 'x',
					gloss: 'hello'
				},
				{
					dictionaryId: 2,
					dictionaryName: 'Mine',
					packId: 'm',
					license: 'x',
					attribution: 'x',
					gloss: 'hi there'
				},
				{
					dictionaryId: 3,
					dictionaryName: 'Hidden',
					packId: 'h',
					license: 'x',
					attribution: 'x',
					gloss: 'secret'
				}
			]
		} as unknown as Entry;
		await setup({ entry: ordered, workspaceId: 7 });
		const sub = document.querySelector('.fp-sub')!;
		expect(sub.textContent).toContain('hi there; hello');
		expect(sub.textContent).not.toContain('secret');
	});
});

// Typed writing (cards/writing-typed.json, accessibility check item 8): the word typed instead of drawn.
describe('WritingCard answered by typing', () => {
	function typeWorkspace(answer: 'draw' | 'type'): void {
		const ws = { id: 9, language: 'zh', name: '', settings: { writing: { answer } }, updatedAt: 't' } as never;
		ctx.session.workspaces.set({ list: [ws], current: ws });
	}

	function renderTyped(over: Record<string, unknown> = {}) {
		const onDone = vi.fn();
		const props = { item, entry, chars: ['你', '好'], done: false, onDone, workspaceId: 9, ...over };
		const view = render(CardHarness, {
			props: { card: WritingCard, cardProps: props, kindLabel: 'Write' },
			context: ctx.context
		});
		return { onDone, props, ...view };
	}

	it('the setting shows a field instead of the pad and loads no stroke data', async () => {
		vi.mocked(loadStrokeData).mockClear();
		typeWorkspace('type');
		renderTyped();
		const field = await screen.findByLabelText('Type the word');
		expect(field.getAttribute('lang')).toBe('zh-Hans');
		expect(document.activeElement).toBe(field);
		expect(screen.queryByRole('img')).toBeNull();
		expect(screen.queryByRole('list', { name: 'Characters' })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Next stroke hint' })).toBeNull();
		expect(screen.getByRole('button', { name: 'Show answer' }).closest('.dock')).not.toBeNull();
		expect(document.querySelector('.fp-word')?.getAttribute('aria-label')).toBe(
			'The word to write; boxes mark the characters to type'
		);
		expect(loadStrokeData).not.toHaveBeenCalled();
	});

	it('Check grades the typed word Good and the answer says so', async () => {
		typeWorkspace('type');
		const view = renderTyped();
		const field = await screen.findByLabelText('Type the word');
		await fireEvent.input(field, { target: { value: '你好' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Check' }));
		expect(view.onDone).toHaveBeenCalledWith({ suggested: 3, meta: { mistakes: 0, hints: 0 } });
		await view.rerender({
			card: WritingCard,
			cardProps: { ...view.props, done: true },
			kindLabel: 'Write',
			done: true
		});
		const answer = document.querySelector('.face-answer')!;
		expect(answer.textContent).toContain('Correct!');
		expect(answer.querySelector('.fa-word')?.textContent).toBe('你好');
		expect(document.querySelector('.fp-word')?.textContent?.trim()).toBe('你好');
	});

	it('Enter checks; a wrong character is Again with its marks', async () => {
		typeWorkspace('type');
		const view = renderTyped();
		const field = await screen.findByLabelText('Type the word');
		await fireEvent.input(field, { target: { value: '你号' } });
		await fireEvent.keyDown(field, { key: 'Enter' });
		expect(view.onDone).toHaveBeenCalledWith({ suggested: 1, meta: { mistakes: 1, hints: 0 } });
		await view.rerender({
			card: WritingCard,
			cardProps: { ...view.props, done: true },
			kindLabel: 'Write',
			done: true
		});
		expect(screen.getByTestId('writing-verdict').textContent).toContain('Not quite.');
		const marks = screen.getByTestId('writing-marks');
		expect(marks.querySelector('.ch.extra')?.textContent).toBe('号');
		expect(marks.querySelector('.ch.missing')?.textContent).toBe('好');
	});

	it('Enter while an IME composes does not check', async () => {
		typeWorkspace('type');
		const view = renderTyped();
		const field = await screen.findByLabelText('Type the word');
		await fireEvent.input(field, { target: { value: '你' } });
		await fireEvent.keyDown(field, { key: 'Enter', isComposing: true });
		expect(view.onDone).not.toHaveBeenCalled();
	});

	it('Show answer with nothing typed reveals every character', async () => {
		typeWorkspace('type');
		const view = renderTyped();
		await screen.findByLabelText('Type the word');
		await fireEvent.click(screen.getByRole('button', { name: 'Show answer' }));
		expect(view.onDone).toHaveBeenCalledWith({ suggested: 1, meta: { mistakes: 0, hints: 2 } });
	});

	it('a drawn card switches to typing before a stroke, and back while nothing is typed', async () => {
		typeWorkspace('draw');
		renderTyped();
		await waitFor(() => expect(screen.getByRole('img')).toBeTruthy());
		await fireEvent.click(screen.getByRole('button', { name: 'Type instead' }));
		const field = await screen.findByLabelText('Type the word');
		expect(screen.queryByRole('img')).toBeNull();
		// The switch goes with the pad: the field takes focus.
		expect(document.activeElement).toBe(field);
		await fireEvent.input(field, { target: { value: '你' } });
		expect(screen.queryByRole('button', { name: 'Draw instead' })).toBeNull();
		await fireEvent.input(field, { target: { value: '' } });
		// Typed once, the candidates showed the characters: no way back.
		expect(screen.queryByRole('button', { name: 'Draw instead' })).toBeNull();
	});

	it('an input method that composes outside the field still ends the way back to the pad', async () => {
		typeWorkspace('type');
		renderTyped();
		const field = await screen.findByLabelText('Type the word');
		await fireEvent.compositionStart(field);
		expect(screen.queryByRole('button', { name: 'Draw instead' })).toBeNull();
		cleanup();
		renderTyped();
		const again = await screen.findByLabelText('Type the word');
		// Moving around the empty field (arrows, Shift, Alt+H, an input method's own Shift) keeps the way back; a
		// character key ends it.
		await fireEvent.keyDown(again, { key: 'ArrowLeft' });
		await fireEvent.keyDown(again, { key: 'h', altKey: true });
		await fireEvent.keyDown(again, { key: 'Shift', keyCode: 229 });
		expect(screen.getByRole('button', { name: 'Draw instead' })).toBeTruthy();
		await fireEvent.keyDown(again, { key: 's' });
		expect(screen.queryByRole('button', { name: 'Draw instead' })).toBeNull();
	});

	it('Draw instead goes back to the pad while nothing was typed', async () => {
		typeWorkspace('draw');
		renderTyped();
		await waitFor(() => expect(screen.getByRole('img')).toBeTruthy());
		await fireEvent.click(screen.getByRole('button', { name: 'Type instead' }));
		await screen.findByLabelText('Type the word');
		vi.mocked(loadStrokeData).mockReturnValueOnce(new Promise(() => {}));
		await fireEvent.click(screen.getByRole('button', { name: 'Draw instead' }));
		// Draw instead goes with the field: focus moves at once to Type instead, also while the pad still loads.
		await waitFor(() => expect(document.activeElement?.textContent?.trim()).toBe('Type instead'));
		expect(screen.queryByLabelText('Type the word')).toBeNull();
	});

	it('a character the pad cannot load can still be typed', async () => {
		typeWorkspace('draw');
		vi.mocked(loadStrokeData).mockResolvedValueOnce(null);
		renderTyped({ chars: ['你'] });
		await screen.findByRole('alert');
		expect(screen.getByRole('button', { name: 'Type instead' }).closest('.actions')).not.toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Type instead' }));
		expect(await screen.findByLabelText('Type the word')).toBeTruthy();
		expect(screen.queryByRole('alert')).toBeNull();
	});

	it('Type instead takes the place of the mistake count until the first stroke (the pad keeps its height)', async () => {
		typeWorkspace('draw');
		renderTyped();
		await waitFor(() => expect(screen.getByRole('img')).toBeTruthy());
		const row = screen.getByRole('button', { name: 'Next stroke hint' }).closest('.actions')!;
		expect(row.querySelector('[data-testid="writing-switch"]')?.textContent?.trim()).toBe('Type instead');
		expect(row.textContent).not.toContain('Mistakes');
		expect(document.querySelector('.work-head [data-testid="writing-switch"]')).toBeNull();
	});

	it('Show strokes or a stroke hint ends the switch at once (they count, typing would drop them)', async () => {
		typeWorkspace('draw');
		renderTyped();
		await waitFor(() => expect(screen.getByRole('img')).toBeTruthy());
		await fireEvent.click(screen.getByRole('button', { name: 'Next stroke hint' }));
		expect(screen.queryByRole('button', { name: 'Type instead' })).toBeNull();
		cleanup();
		renderTyped();
		await waitFor(() => expect(screen.getByRole('img')).toBeTruthy());
		await fireEvent.click(screen.getByRole('button', { name: 'Show strokes' }));
		expect(screen.queryByRole('button', { name: 'Type instead' })).toBeNull();
	});

	it('Draw instead after a failed load asks that character again, without the old error', async () => {
		typeWorkspace('draw');
		vi.mocked(loadStrokeData).mockResolvedValueOnce(null);
		renderTyped({ chars: ['你'] });
		await screen.findByRole('alert');
		await fireEvent.click(screen.getByRole('button', { name: 'Type instead' }));
		await fireEvent.click(await screen.findByRole('button', { name: 'Draw instead' }));
		await waitFor(() => expect(screen.getByRole('img')).toBeTruthy());
		expect(screen.queryByRole('alert')).toBeNull();
	});

	it('a load that ends after the switch to typing leaves no error behind', async () => {
		typeWorkspace('draw');
		let endLoad: (v: null) => void = () => {};
		vi.mocked(loadStrokeData).mockReturnValueOnce(new Promise((resolve) => (endLoad = resolve)));
		renderTyped({ chars: ['你'] });
		await fireEvent.click(screen.getByRole('button', { name: 'Type instead' }));
		await screen.findByLabelText('Type the word');
		endLoad(null);
		await fireEvent.click(screen.getByRole('button', { name: 'Draw instead' }));
		await waitFor(() => expect(screen.getByRole('img')).toBeTruthy());
		expect(screen.queryByRole('alert')).toBeNull();
	});

	it('a later character the pad cannot load offers no switch: the drawn work counts', async () => {
		typeWorkspace('draw');
		vi.mocked(loadStrokeData)
			.mockResolvedValueOnce({
				strokes: ['M 0 0 L 1 1'],
				medians: [
					[
						[0, 0],
						[100, 100]
					]
				]
			} as never)
			.mockResolvedValueOnce(null)
			.mockResolvedValueOnce(null);
		renderTyped();
		await waitFor(() => expect(screen.getByRole('img')).toBeTruthy());
		await fireEvent.click(screen.getByRole('button', { name: 'Show strokes' }));
		await screen.findByRole('alert');
		expect(screen.getByRole('button', { name: 'Continue' })).toBeTruthy();
		expect(screen.queryByTestId('writing-switch')).toBeNull();
	});

	it('a typed card shown again under Back has no empty field', async () => {
		typeWorkspace('type');
		renderTyped({ done: true });
		await waitFor(() => expect(document.querySelector('.face-answer')).not.toBeNull());
		expect(screen.queryByLabelText('Type the word')).toBeNull();
		expect(document.querySelector('.fa-word')?.textContent).toBe('你好');
	});

	it('offers no switch once the card is answered', async () => {
		typeWorkspace('type');
		renderTyped({ done: true });
		await waitFor(() => expect(document.querySelector('.face-answer')).not.toBeNull());
		expect(screen.queryByRole('button', { name: 'Draw instead' })).toBeNull();
	});
});
