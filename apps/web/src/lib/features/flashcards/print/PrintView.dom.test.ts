// The print view (Export → Print or save as PDF): it opens over the page as a child of <body>, the word list shows
// one line per word with either column left blank on request, the writing sheet (Chinese and Japanese only) draws
// each character's stroke order from the stroke data or the font's glyph without it, Print goes to the print dialog,
// and Close or Escape take it away again.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';
import ExportDialog from '../browse/ExportDialog.svelte';
import { row } from './testing/rows';

let ctx: TestContext = testContext();

const rows = [
	row(1, '学生', 'xuésheng', ['student']),
	row(1, '学生', 'xuésheng', ['student'], 'reverse'),
	row(2, '大', 'dà', ['big'])
];

const strokeData = {
	strokes: ['M 0 0 L 10 10 Z', 'M 5 0 L 5 10 Z', 'M 0 5 L 10 5 Z'],
	medians: [0, 1, 2].map(() => [
		[0, 0],
		[10, 10]
	])
};

async function open(language: string) {
	ctx = testContext();
	const ws = { id: 1, language, name: language, settings: {}, updatedAt: 't' } as Workspace;
	ctx.session.workspaces.set({ list: [ws], current: ws });
	render(ExportDialog, {
		props: { open: true, rows, workspaceId: 1, generalDeck: 'General' },
		context: ctx.context
	});
	await fireEvent.click(screen.getByRole('radio', { name: /Print or save as PDF/ }));
	await fireEvent.click(screen.getByRole('button', { name: 'Open the print view' }));
	return screen.getByRole('dialog', { name: 'Print a sheet' });
}

beforeEach(() => {
	// 大 has stroke data; 学 and 生 have none.
	vi.spyOn(globalThis, 'fetch').mockImplementation(async (input) =>
		String(input).startsWith('/hanzi/U5927.json')
			? new Response(JSON.stringify(strokeData), { status: 200 })
			: new Response('', { status: 404 })
	);
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
	document.querySelectorAll('.print-root').forEach((el) => el.remove());
});

describe('the print view', () => {
	it('opens outside the app, over an inert page, with the word list of the cards', async () => {
		const view = await open('zh');
		expect(view.closest('.print-root')?.parentElement).toBe(document.body);
		expect(document.documentElement.classList.contains('qq-print-sheet')).toBe(true);
		const table = within(view).getByRole('table');
		const lines = within(table).getAllByRole('row').slice(1);
		expect(
			lines.map((tr) =>
				within(tr)
					.getAllByRole('cell')
					.map((td) => td.textContent?.trim())
			)
		).toEqual([
			['1', '学生', 'xuésheng', 'student'],
			['2', '大', 'dà', 'big']
		]);
		const others = [...document.body.children].filter((el) => !el.classList.contains('print-root'));
		expect(others.length).toBeGreaterThan(0);
		expect(others.every((el) => el.hasAttribute('inert') || el.tagName === 'SCRIPT')).toBe(true);
		expect(within(view).getByText('Word list · 2 words')).toBeTruthy();
		// The credits the meanings' licences ask for travel with the sheet.
		expect(within(view).getByText(/CC-CEDICT and JMdict: CC BY-SA/)).toBeTruthy();
	});

	it('leaves the meanings or the words blank for a test on paper', async () => {
		const view = await open('zh');
		const blank = within(view).getByLabelText('Leave blank');
		await fireEvent.change(blank, { target: { value: 'meaning' } });
		expect(within(view).queryByText('student')).toBeNull();
		expect(within(view).getByText('学生')).toBeTruthy();
		await fireEvent.change(blank, { target: { value: 'word' } });
		expect(within(view).queryByText('学生')).toBeNull();
		expect(within(view).queryByText('xuésheng')).toBeNull();
		expect(within(view).getByText('student')).toBeTruthy();
	});

	it("draws a writing sheet: the stroke order from the data, the font's glyph without it", async () => {
		const view = await open('zh');
		await fireEvent.click(within(view).getByRole('tab', { name: 'Writing sheet' }));
		expect(within(view).getByText('Writing sheet · 3 characters')).toBeTruthy();
		expect(within(view).getByText(/KanjiVG/)).toBeTruthy();
		await waitFor(() => expect(within(view).getByText('3 strokes')).toBeTruthy());
		const big = within(view).getByRole('region', { name: '大' });
		// The model, then one box per stroke, then a row of 12 practice boxes.
		expect(big.querySelectorAll('svg')).toHaveLength(1 + 3 + 12);
		const steps = [...big.querySelectorAll('.steps svg')].map((svg) => svg.querySelectorAll('path').length);
		expect(steps).toEqual([1, 2, 3]);
		expect(big.querySelectorAll('.row svg path.faint')).toHaveLength(3 * 3);
		const student = within(view).getByRole('region', { name: '学' });
		expect(within(student).getByText('No stroke order for this character')).toBeTruthy();
		expect(student.querySelectorAll('text.faint')).toHaveLength(3);
		await fireEvent.change(within(view).getByLabelText('Practice rows per character'), { target: { value: '2' } });
		expect(big.querySelectorAll('.row')).toHaveLength(2);
	});

	it('has no writing sheet for a language written in letters', async () => {
		const view = await open('de');
		expect(within(view).queryByRole('tab', { name: 'Writing sheet' })).toBeNull();
	});

	it("prints through the browser's print dialog", async () => {
		const print = vi.spyOn(window, 'print').mockImplementation(() => undefined);
		const view = await open('zh');
		await fireEvent.click(within(view).getByRole('button', { name: 'Print or save as PDF' }));
		expect(print).toHaveBeenCalledOnce();
	});

	it('closes with Close and with Escape', async () => {
		let view = await open('zh');
		await fireEvent.click(within(view).getByRole('button', { name: 'Close' }));
		expect(screen.queryByRole('dialog', { name: 'Print a sheet' })).toBeNull();
		expect(document.querySelector('.print-root')).toBeNull();
		// The print rules wait for this class: gone with the view, so other pages print as before.
		expect(document.documentElement.classList.contains('qq-print-sheet')).toBe(false);
		cleanup();
		view = await open('zh');
		await fireEvent.keyDown(view, { key: 'Escape' });
		expect(screen.queryByRole('dialog', { name: 'Print a sheet' })).toBeNull();
	});
});
