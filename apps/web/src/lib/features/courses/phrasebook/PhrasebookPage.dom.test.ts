import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('./data', async (importOriginal) => ({
	...(await importOriginal<typeof import('./data')>()),
	listPhrasebooks: vi.fn(),
	getPhrasebook: vi.fn()
}));

import { testContext, type TestContext } from '#lib/testing/context.ts';
import { getPhrasebook, listPhrasebooks, type Phrasebook, type PhrasebookInfo } from './data';
import PhrasebookPage from './PhrasebookPage.svelte';

let ctx: TestContext;
const ws = { id: 7, language: 'es', name: '', settings: {}, updatedAt: '' } as never;
const info: PhrasebookInfo = {
	packId: 'es-phrasebook',
	name: 'Spanish phrasebook',
	language: 'es',
	license: 'CC-BY-SA-4.0',
	attribution: 'qinqin contributors, CC BY-SA 4.0',
	hash: 'h',
	mark: 'Frases de viaje',
	phrases: 4
};
const book: Phrasebook = {
	...info,
	situations: [
		{
			id: 'essentials',
			tip: { en: 'Greet everyone with hola.' },
			phrases: [
				{ text: 'Hola.', reading: '', translation: { en: 'Hello.' }, note: null, hear: false },
				{
					text: 'Gracias.',
					reading: '',
					translation: { en: 'Thank you.' },
					note: { en: 'Always welcome.' },
					hear: false
				}
			]
		},
		{
			id: 'pharmacy',
			tip: null,
			phrases: [
				{
					text: '¿Hay una farmacia cerca?',
					reading: '',
					translation: { en: 'Is there a pharmacy nearby?' },
					note: null,
					hear: false
				},
				{
					text: '¿Tiene receta?',
					reading: '',
					translation: { en: 'Do you have a prescription?' },
					note: null,
					hear: true
				}
			]
		}
	]
};

beforeEach(() => {
	ctx = testContext();
	ctx.session.workspaces.set({ list: [ws], current: ws });
	vi.mocked(listPhrasebooks).mockResolvedValue([info]);
	vi.mocked(getPhrasebook).mockResolvedValue(book);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('the phrasebook', () => {
	it('lists the situations, each a link with its phrase count', async () => {
		render(PhrasebookPage, { context: ctx.context, props: { situation: null } });
		const link = await screen.findByRole('link', { name: /Pharmacy/ });
		expect(link.getAttribute('href')).toBe('/courses/phrasebook/pharmacy');
		expect(link.textContent).toContain('2 phrases');
		expect(screen.getAllByTestId('situation')).toHaveLength(2);
		expect(listPhrasebooks).toHaveBeenCalledWith('es');
		expect(getPhrasebook).toHaveBeenCalledWith('es-phrasebook');
	});

	it('searches every phrase by its translation', async () => {
		render(PhrasebookPage, { context: ctx.context, props: { situation: null } });
		const search = await screen.findByRole('searchbox', { name: 'Search phrases' });
		await fireEvent.input(search, { target: { value: 'pharmacy' } });
		const list = screen.getByRole('list', { name: 'Phrases found' });
		expect(
			within(list)
				.getAllByTestId('phrase')
				.map((p) => p.querySelector('[lang]')?.textContent?.trim())
		).toEqual(['¿Hay una farmacia cerca?']);
		await fireEvent.input(search, { target: { value: 'zzz' } });
		expect(screen.getByText('No phrase matches.')).toBeTruthy();
	});

	it('shows a situation: its tip, what you say and what you may hear', async () => {
		render(PhrasebookPage, { context: ctx.context, props: { situation: 'pharmacy' } });
		const say = (await screen.findByRole('heading', { name: 'You say' })).closest('section')!;
		const hear = screen.getByRole('heading', { name: 'You may hear' }).closest('section')!;
		expect(within(say).getByText('Is there a pharmacy nearby?')).toBeTruthy();
		expect(within(hear).getByText('Do you have a prescription?')).toBeTruthy();
		expect(screen.getByRole('link', { name: /Phrasebook/ }).getAttribute('href')).toBe('/courses/phrasebook');
	});

	it('shows the tip and a note in the interface language', async () => {
		render(PhrasebookPage, { context: ctx.context, props: { situation: 'essentials' } });
		expect((await screen.findByTestId('tip')).textContent).toBe('Greet everyone with hola.');
		expect(screen.getByText('Always welcome.')).toBeTruthy();
	});

	it('shows a phrase full screen and steps to the next one', async () => {
		render(PhrasebookPage, { context: ctx.context, props: { situation: 'essentials' } });
		const buttons = await screen.findAllByRole('button', { name: 'Show this phrase full screen' });
		await fireEvent.click(buttons[0]);
		const dialog = screen.getByRole('dialog', { name: 'Show this' });
		expect(dialog.textContent).toContain('Hola.');
		expect(dialog.textContent).toContain('Phrase 1 of 2');
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Next phrase' }));
		expect(dialog.textContent).toContain('Gracias.');
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Close' }));
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	it('says the phrasebook could not load when the listed one is not readable', async () => {
		vi.mocked(getPhrasebook).mockResolvedValue(null);
		render(PhrasebookPage, { context: ctx.context, props: { situation: null } });
		await screen.findByText('Could not load the phrasebook. Check your connection and try again.');
	});

	it('says so when the language has no phrasebook', async () => {
		vi.mocked(listPhrasebooks).mockResolvedValue([]);
		render(PhrasebookPage, { context: ctx.context, props: { situation: null } });
		await screen.findByText('There is no phrasebook for this language yet.');
	});

	it('says so when the phrasebook cannot load', async () => {
		vi.mocked(listPhrasebooks).mockRejectedValue(new Error('offline'));
		render(PhrasebookPage, { context: ctx.context, props: { situation: null } });
		await screen.findByText('Could not load the phrasebook. Check your connection and try again.');
	});

	it('offers a way back from an unknown situation', async () => {
		render(PhrasebookPage, { context: ctx.context, props: { situation: 'karaoke' } });
		const back = await screen.findByRole('link', { name: 'All situations' });
		expect(back.getAttribute('href')).toBe('/courses/phrasebook');
	});
});
