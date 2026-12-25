import { testContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Saying, SayingsPage as Page } from './sayings';

const { getSayings } = vi.hoisted(() => ({ getSayings: vi.fn() }));
vi.mock('#lib/api/sayings.ts', async (original) => ({
	...(await original<typeof import('#lib/api/sayings.ts')>()),
	getSayings
}));

import SayingsPage from './SayingsPage.svelte';

const saying = (text: string, over: Partial<Saying> = {}): Saying => ({
	id: `de-sayings:${text}`,
	text,
	variants: [],
	reading: '',
	kind: 'idiom',
	literal: '',
	meanings: [`meaning of ${text}`],
	examples: [],
	origin: '',
	rude: false,
	entryId: null,
	characters: [],
	source: 'German sayings (Wiktionary)',
	license: 'CC BY-SA 4.0',
	...over
});

const kinds: Page['kinds'] = [
	{ kind: 'proverb', count: 1 },
	{ kind: 'idiom', count: 2 }
];

function open(initialQuery = '', language: string | null = 'de') {
	const ctx = testContext();
	ctx.session.workspaces.set({
		list: [],
		current: language === null ? null : ({ id: 1, language, name: language, settings: {} } as never)
	});
	return render(SayingsPage, { props: { initialQuery }, context: ctx.context });
}

beforeEach(() => getSayings.mockReset());
afterEach(cleanup);

describe('SayingsPage', () => {
	it('lists the language’s sayings with their meanings, examples and origin, by kind, and loads more', async () => {
		getSayings.mockImplementation(async (arg?: { kind: string | null; offset?: number }) => {
			const { kind, offset } = arg ?? { kind: null };
			if (kind === 'proverb')
				return { total: 1, kinds, sayings: [saying('Ende gut, alles gut', { kind: 'proverb' })] };
			if (offset === 2) return { total: 3, kinds, sayings: [saying('auf der Hand liegen')] };
			return {
				total: 3,
				kinds,
				sayings: [
					saying('nicht die Bohne', {
						literal: 'not the bean',
						examples: [
							{ text: 'Das interessiert mich nicht die Bohne.', translation: "I don't care at all." }
						],
						origin: 'Beans were worth little.'
					}),
					saying('Ende gut, alles gut', { kind: 'proverb' })
				]
			};
		});
		const view = open();
		await view.findByText('nicht die Bohne');
		expect(getSayings).toHaveBeenCalledWith({ language: 'de', q: '', kind: null });
		const text = view.container.textContent ?? '';
		expect(text).toContain('3 sayings');
		expect(text).toContain('Literally: “not the bean”');
		expect(text).toContain("I don't care at all.");
		expect(view.getByText('Das interessiert mich nicht die Bohne.').getAttribute('lang')).toBe('de');
		expect(text).toContain('Where it comes from');
		expect(text).toContain('Sayings from German sayings (Wiktionary) (CC BY-SA 4.0)');
		await fireEvent.click(view.getByRole('button', { name: 'Show more' }));
		await view.findByText('auf der Hand liegen');
		expect(view.getAllByTestId('saying')).toHaveLength(3);
		expect(view.queryByRole('button', { name: 'Show more' })).toBeNull();
		await fireEvent.click(view.getByRole('tab', { name: 'Proverb (1)' }));
		await waitFor(() => expect(view.getAllByTestId('saying')).toHaveLength(1));
		expect(getSayings).toHaveBeenLastCalledWith({ language: 'de', q: '', kind: 'proverb' });
	});

	it('searches after typing stops and says when nothing matches', async () => {
		getSayings.mockImplementation(async (arg?: { q: string }) =>
			(arg?.q ?? '') === ''
				? { total: 1, kinds: [{ kind: 'idiom', count: 1 }], sayings: [saying('nicht die Bohne')] }
				: { total: 0, kinds: [], sayings: [] }
		);
		const view = open('Elefant');
		expect(await view.findByText('No sayings match')).toBeTruthy();
		expect(getSayings).toHaveBeenCalledWith({ language: 'de', q: 'Elefant', kind: null });
		await fireEvent.input(view.getByTestId('sayings-search'), { target: { value: '' } });
		expect(await view.findByText('nicht die Bohne')).toBeTruthy();
	});

	it('says when the language has no sayings, and asks for a workspace without one', async () => {
		getSayings.mockResolvedValue({ total: 0, kinds: [], sayings: [] });
		const view = open();
		expect(await view.findByText('No sayings for this language yet')).toBeTruthy();
		cleanup();
		const none = open('', null);
		expect(none.queryByTestId('sayings-search')).toBeNull();
	});
});
