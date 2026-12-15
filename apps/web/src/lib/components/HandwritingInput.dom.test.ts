// The handwriting results (#70; restyled to the DictionaryDraw board, #361): on the search's draw page a match is a
// stage mark (your stage of the character, named in words) under the "Matching characters" heading; on the
// dictation card it is a plain glyph button that hands the character over. The matcher and the stroke data are
// faked: one stroke on the pad brings the given matches.
import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { testContext, type TestContext } from '#lib/testing/context.ts';

vi.mock('#lib/api/strokeShapes.ts', () => ({
	fetchStrokeShapes: vi.fn(async () => ({ language: 'zh', candidates: { chars: ['好', '女'] } }))
}));
vi.mock('#lib/handwriting/recognise.ts', () => ({
	recognise: vi.fn(() => [
		{ char: '好', score: 1 },
		{ char: '女', score: 0.5 }
	])
}));

import HandwritingInput from './HandwritingInput.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
	vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({
		left: 0,
		top: 0,
		width: 100,
		height: 100,
		right: 100,
		bottom: 100,
		x: 0,
		y: 0,
		toJSON: () => ({})
	});
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
});

function pointer(type: string, x: number, y: number): Event {
	const e = new Event(type, { bubbles: true, cancelable: true });
	Object.assign(e, { pointerId: 1, isPrimary: true, pointerType: 'touch', button: 0, clientX: x, clientY: y });
	return e;
}

async function stroke(): Promise<void> {
	const pad = await screen.findByTestId('handwriting-pad');
	await fireEvent(pad, pointer('pointerdown', 10, 10));
	await fireEvent(pad, pointer('pointermove', 50, 50));
	await fireEvent(pad, pointer('pointerup', 90, 90));
}

describe('HandwritingInput results', () => {
	it('on the draw page: stage marks under "Matching characters", each a link named with its stage', async () => {
		render(HandwritingInput, {
			context: ctx.context,
			props: {
				language: 'zh',
				href: (c: string) => `/entry/${c === '好' ? 1 : 2}`,
				stages: (chars: readonly string[]) =>
					new Map(chars.map((c) => [c, c === '好' ? ('mature' as const) : ('none' as const)]))
			}
		});
		await stroke();
		expect(await screen.findByRole('heading', { level: 2, name: 'Matching characters' })).toBeTruthy();
		const list = screen.getByRole('list', { name: 'Matching characters' });
		const links = within(list).getAllByRole('link');
		expect(links.map((a) => a.getAttribute('aria-label'))).toEqual(['好, Mature', '女, Not studied']);
		expect(links[0].getAttribute('href')).toBe('/entry/1');
		expect(links[0].textContent?.trim()).toBe('好');
	});

	it('Undo and Clear are quiet text buttons, off until something is drawn', async () => {
		render(HandwritingInput, { context: ctx.context, props: { language: 'zh' } });
		const undo = await screen.findByRole('button', { name: 'Undo stroke' });
		expect(undo.hasAttribute('disabled')).toBe(true);
		expect(undo.className).toContain('plain');
		await stroke();
		expect(undo.hasAttribute('disabled')).toBe(false);
		await fireEvent.click(screen.getByRole('button', { name: 'Clear' }));
		expect(screen.queryByRole('list', { name: 'Matching characters' })).toBeNull();
	});

	it('on the dictation card: plain glyph buttons that hand the character over', async () => {
		const onpick = vi.fn();
		render(HandwritingInput, { context: ctx.context, props: { language: 'zh', onpick } });
		await stroke();
		const list = await screen.findByRole('list', { name: 'Matching characters' });
		await fireEvent.click(within(list).getByRole('button', { name: '女' }));
		expect(onpick).toHaveBeenCalledWith('女');
	});
});
