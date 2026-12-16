import { testContext } from '#lib/testing/context.ts';
import { cleanup, render, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../docs/contracts/origins/answer.json';
import formsFixture from '../../../../../docs/contracts/glyph-forms/answer.json';
import { decodeOriginAnswer } from '#lib/origins/answer.ts';
import { decodeGlyphForms } from '#lib/origins/glyphForms.ts';

const { getEntryOrigin, getEntryGlyphForms } = vi.hoisted(() => ({
	getEntryOrigin: vi.fn(),
	getEntryGlyphForms: vi.fn()
}));
vi.mock('#lib/api/origins.ts', async (original) => ({
	...(await original<typeof import('#lib/api/origins.ts')>()),
	getEntryOrigin,
	getEntryGlyphForms
}));

import CharacterOrigin from './CharacterOrigin.svelte';

const ma = decodeOriginAnswer(fixture.answers[0].answer)!;

function open(props: Record<string, unknown> = {}, options: { user?: null } = {}) {
	const ctx = testContext(options);
	return render(CharacterOrigin, {
		props: { entryId: 7, written: '媽', language: 'zh', ...props },
		context: ctx.context
	});
}

const horseForms = decodeGlyphForms(formsFixture.cases[0].answer);

beforeEach(() => {
	getEntryOrigin.mockReset();
	getEntryGlyphForms.mockReset();
	getEntryGlyphForms.mockResolvedValue([]);
});
afterEach(cleanup);

describe('CharacterOrigin (#230)', () => {
	it('shows the kind, the parts with their roles linked to their entries, the text and the Wiktionary credit', async () => {
		getEntryOrigin.mockResolvedValue(ma);
		const view = open();
		const section = await view.findByTestId('origin');
		expect(view.getByRole('heading', { name: 'Character origin' })).toBeTruthy();
		expect(section.textContent).toContain('Phono-semantic compound');
		const parts = view.getByRole('list', { name: 'Parts' });
		const links = [...parts.querySelectorAll('a')].map((a) => [a.textContent, a.getAttribute('href')]);
		expect(links).toEqual([
			['女', '/entry/12'],
			['馬', '/entry/13']
		]);
		expect(parts.textContent).toContain('meaning');
		expect(parts.textContent).toContain('sound');
		expect(parts.textContent).toContain('woman');
		expect(section.textContent).toContain(ma.text);
		const wiki = view.getByRole('link', { name: 'Wiktionary' });
		expect(wiki.getAttribute('href')).toBe('https://en.wiktionary.org/wiki/%E5%AA%BD#Chinese');
		expect(wiki.getAttribute('rel')).toContain('noopener');
		expect(view.getByRole('link', { name: 'CC BY-SA 4.0' })).toBeTruthy();
		expect(getEntryOrigin).toHaveBeenCalledWith(7);
	});

	it('names the variant shown and the language of the explaining entry; no links on a course card', async () => {
		getEntryOrigin.mockResolvedValue(ma);
		const view = open({ written: '妈', language: 'ja', links: false, heading: null });
		const section = await view.findByTestId('origin');
		expect(section.textContent).toContain('Shown for the form 媽.');
		expect(section.textContent).toContain("From Wiktionary's Chinese entry.");
		expect(view.getByRole('list', { name: 'Parts' }).querySelector('a')).toBeNull();
		expect(view.queryByRole('heading')).toBeNull();
	});

	it('draws nothing without an origin, on a failure, for a word, or signed out', async () => {
		getEntryOrigin.mockResolvedValue(null);
		let view = open();
		await waitFor(() => expect(getEntryOrigin).toHaveBeenCalledTimes(1));
		expect(view.queryByTestId('origin')).toBeNull();
		cleanup();

		getEntryOrigin.mockRejectedValueOnce(new Error('offline'));
		view = open();
		await waitFor(() => expect(getEntryOrigin).toHaveBeenCalledTimes(2));
		expect(view.queryByTestId('origin')).toBeNull();
		cleanup();

		open({ written: '好人' });
		view = open({}, { user: null });
		expect(getEntryOrigin).toHaveBeenCalledTimes(2);
		expect(view.queryByTestId('origin')).toBeNull();
	});

	it('draws the historical forms under the origin, oldest first, each with its script, period and credit (#312)', async () => {
		getEntryOrigin.mockResolvedValue(ma);
		getEntryGlyphForms.mockResolvedValue(horseForms);
		const view = open({ written: '马' });
		const list = await view.findByRole('list', { name: 'Historical forms' });
		const items = [...list.querySelectorAll('li')];
		expect(items.map((li) => li.querySelector('.script')?.textContent)).toEqual([
			'Oracle bone script',
			'Seal script'
		]);
		expect(items[0].textContent).toContain('Shang, c. 1300–1046 BCE');
		expect(items[0].textContent).toContain('Drawn for 馬');
		const drawing = view.getByRole('img', { name: 'Oracle bone script form of 馬' });
		expect(drawing.querySelector('svg path')).toBeTruthy();
		const credit = view.getByRole('link', { name: 'Ex' });
		expect(credit.getAttribute('href')).toBe(horseForms[1].page);
		expect(credit.getAttribute('rel')).toContain('noopener');
		expect(view.getAllByRole('link', { name: 'CC BY-SA 4.0' }).length).toBe(2);
		expect(getEntryGlyphForms).toHaveBeenCalledWith(7);
	});

	it('shows the forms without an origin, and says nothing of the variant for the drawn character itself', async () => {
		getEntryOrigin.mockResolvedValue(null);
		getEntryGlyphForms.mockResolvedValue(horseForms);
		const view = open({ written: '馬' });
		const section = await view.findByTestId('origin');
		await view.findByRole('list', { name: 'Historical forms' });
		expect(section.textContent).not.toContain('Drawn for');
		expect(section.textContent).not.toContain('Wiktionary');
	});

	it('leaves out a drawing the picture gate refuses (no section of a title alone)', async () => {
		getEntryGlyphForms.mockResolvedValue([
			{ ...horseForms[0], svg: '<svg xmlns="http://www.w3.org/2000/svg"><script/></svg>' }
		]);
		getEntryOrigin.mockResolvedValue(null);
		const view = open({ written: '馬' });
		await waitFor(() => expect(getEntryGlyphForms).toHaveBeenCalledTimes(1));
		expect(view.queryByTestId('origin')).toBeNull();
	});

	it('draws a black drawing of an uploaded pack in the text colour', async () => {
		getEntryOrigin.mockResolvedValue(null);
		getEntryGlyphForms.mockResolvedValue([
			{
				...horseForms[0],
				svg: '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M0 0L5 5" fill="#000000"/></svg>'
			}
		]);
		const view = open({ written: '馬' });
		const drawing = await view.findByRole('img', { name: 'Oracle bone script form of 馬' });
		expect(drawing.querySelector('path')?.getAttribute('fill')).toBe('currentColor');
	});

	it('scopes the ids of each drawing, so two drawings with the same id each keep their own', async () => {
		getEntryOrigin.mockResolvedValue(null);
		const svg =
			'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><defs><clipPath id="a"><rect width="5" height="5"/></clipPath></defs><path d="M0 0L5 5" clip-path="url(#a)"/></svg>';
		getEntryGlyphForms.mockResolvedValue([
			{ ...horseForms[0], script: 'oracle', svg, packId: 'one' },
			{ ...horseForms[0], script: 'seal', svg, packId: 'two' }
		]);
		const view = open({ written: '馬' });
		const oracle = await view.findByRole('img', { name: 'Oracle bone script form of 馬' });
		const seal = view.getByRole('img', { name: 'Seal script form of 馬' });
		const ids = [oracle, seal].map((d) => d.querySelector('clipPath')?.getAttribute('id'));
		expect(ids[0]).not.toBe(ids[1]);
		for (const [i, d] of [oracle, seal].entries()) {
			expect(ids[i]).toMatch(/a$/);
			expect(d.querySelector('path')?.getAttribute('clip-path')).toBe(`url(#${ids[i]})`);
		}
	});

	it('scopes references to ids the drawing does not define, in any case and quoting', async () => {
		getEntryOrigin.mockResolvedValue(null);
		getEntryGlyphForms.mockResolvedValue([
			{
				...horseForms[0],
				svg: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M0 0L5 5" fill="URL(' #elsewhere')"/><use href="#other"/></svg>`
			}
		]);
		const view = open({ written: '馬' });
		const drawing = await view.findByRole('img', { name: 'Oracle bone script form of 馬' });
		const fill = drawing.querySelector('path')?.getAttribute('fill') ?? '';
		const href = drawing.querySelector('use')?.getAttribute('href') ?? '';
		expect(fill).toMatch(/#.+-oracle-elsewhere/);
		expect(href).toMatch(/^#.+-oracle-other$/);
	});
});
