import { testContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Saying } from '#lib/sayings/sayings.ts';

const { getEntrySayings } = vi.hoisted(() => ({ getEntrySayings: vi.fn() }));
vi.mock('#lib/api/sayings.ts', async (original) => ({
	...(await original<typeof import('#lib/api/sayings.ts')>()),
	getEntrySayings
}));

import EntrySayings from './EntrySayings.svelte';

const saying = (text: string, over: Partial<Saying> = {}): Saying => ({
	id: `zh-sayings:${text}`,
	text,
	variants: [],
	reading: '',
	kind: 'chengyu',
	literal: '',
	meanings: [`meaning of ${text}`],
	examples: [{ text: `${text}。`, translation: 'an example' }],
	origin: 'An old story.',
	rude: false,
	entryId: null,
	characters: [],
	source: 'Chinese sayings (Wiktionary)',
	license: 'CC BY-SA 4.0',
	...over
});

function open(options: { user?: null } = {}, workspace = 'zh-Hans') {
	const ctx = testContext(options);
	if (options.user !== null)
		ctx.session.workspaces.set({
			list: [],
			current: { id: 1, language: workspace, name: workspace, settings: {} } as never
		});
	return render(EntrySayings, { props: { entryId: 7, language: 'zh' }, context: ctx.context });
}

beforeEach(() => getEntrySayings.mockReset());
afterEach(cleanup);

describe('EntrySayings', () => {
	it('shows the first sayings in short, the rest behind a button, a link to the page and the credit', async () => {
		getEntrySayings.mockResolvedValue([
			saying('画蛇添足', {
				entryId: 3,
				reading: 'huàshétiānzú',
				characters: [
					{ char: '画', entryId: 4, gloss: 'to draw' },
					{ char: '蛇', entryId: 5, gloss: 'snake' }
				]
			}),
			saying('打草惊蛇', { literal: 'beat the grass, startle the snake' }),
			saying('杯弓蛇影'),
			saying('蛇蝎心肠', { rude: true })
		]);
		const view = open();
		const section = await view.findByTestId('entry-sayings');
		expect(view.getByRole('heading', { name: 'Sayings' })).toBeTruthy();
		expect(view.getAllByTestId('saying')).toHaveLength(3);
		const link = view.getByRole('link', { name: '画蛇添足' });
		expect(link.getAttribute('href')).toBe('/entry/3');
		expect(link.getAttribute('lang')).toBe('zh-Hans');
		expect(section.textContent).toContain('huàshétiānzú');
		expect(section.textContent).toContain('snake');
		expect(view.getByRole('link', { name: '蛇' }).getAttribute('href')).toBe('/entry/5');
		expect(section.textContent).toContain('Literally: “beat the grass, startle the snake”');
		// Short: no examples, no origin, no add button.
		expect(section.textContent).not.toContain('an example');
		expect(section.textContent).not.toContain('An old story.');
		expect(section.textContent).toContain('Sayings from Chinese sayings (Wiktionary) (CC BY-SA 4.0)');
		expect(view.getByRole('link', { name: 'All sayings and idioms' }).getAttribute('href')).toBe('/sayings');
		await fireEvent.click(view.getByRole('button', { name: 'Show 1 more' }));
		expect(view.getAllByTestId('saying')).toHaveLength(4);
		expect(section.textContent).toContain('Rude');
		await fireEvent.click(view.getByRole('button', { name: 'Show fewer' }));
		expect(view.getAllByTestId('saying')).toHaveLength(3);
	});

	it('links the Sayings page only for an entry of the workspace language', async () => {
		getEntrySayings.mockResolvedValue([saying('画蛇添足')]);
		const view = open({}, 'ja');
		await view.findByTestId('entry-sayings');
		expect(view.queryByRole('link', { name: 'All sayings and idioms' })).toBeNull();
	});

	it('draws nothing without a saying, on a failed request or signed out', async () => {
		getEntrySayings.mockResolvedValue([]);
		let view = open();
		await waitFor(() => expect(getEntrySayings).toHaveBeenCalledWith(7));
		expect(view.queryByTestId('entry-sayings')).toBeNull();
		cleanup();
		getEntrySayings.mockRejectedValueOnce(new Error('offline'));
		view = open();
		await waitFor(() => expect(getEntrySayings).toHaveBeenCalledTimes(2));
		expect(view.queryByTestId('entry-sayings')).toBeNull();
		cleanup();
		view = open({ user: null });
		expect(getEntrySayings).toHaveBeenCalledTimes(2);
		expect(view.queryByTestId('entry-sayings')).toBeNull();
	});
});
