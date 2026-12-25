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
		// The note, and the live region that tells a screen reader.
		expect(await view.findAllByText('No sayings match')).toHaveLength(2);
		expect(document.querySelector('[aria-live="polite"]')?.textContent).toBe('No sayings match');
		expect(getSayings).toHaveBeenCalledWith({ language: 'de', q: 'Elefant', kind: null });
		await fireEvent.input(view.getByTestId('sayings-search'), { target: { value: '' } });
		expect(await view.findByText('nicht die Bohne')).toBeTruthy();
	});

	it('says when the language has no sayings, and asks for a workspace without one', async () => {
		getSayings.mockResolvedValue({ total: 0, kinds: [], sayings: [] });
		const view = open();
		expect(await view.findAllByText('No sayings for this language yet')).toHaveLength(2);
		cleanup();
		const none = open('', null);
		expect(none.queryByTestId('sayings-search')).toBeNull();
	});

	it('counts the kinds of the current search in the tabs, and keeps the chosen kind’s tab when none match', async () => {
		getSayings.mockImplementation(async (arg?: { q: string; kind: string | null }) => {
			if ((arg?.q ?? '') === '') return { total: 3, kinds, sayings: [saying('nicht die Bohne')] };
			if (arg?.kind === 'proverb') return { total: 0, kinds: [{ kind: 'idiom', count: 1 }], sayings: [] };
			return { total: 1, kinds: [{ kind: 'idiom', count: 1 }], sayings: [saying('nicht die Bohne')] };
		});
		const view = open();
		await fireEvent.click(await view.findByRole('tab', { name: 'Proverb (1)' }));
		await fireEvent.input(view.getByTestId('sayings-search'), { target: { value: 'Bohne' } });
		expect(await view.findByRole('tab', { name: 'Proverb (0)' })).toBeTruthy();
		expect(view.getByRole('tab', { name: 'Idiom (1)' })).toBeTruthy();
	});

	it('drops a Show more answer that arrives after the search changed', async () => {
		let release: (p: Page) => void = () => {};
		getSayings.mockImplementation(async (arg?: { q: string; offset?: number }) => {
			if (arg?.offset) return new Promise<Page>((r) => (release = r));
			if ((arg?.q ?? '') === '') return { total: 2, kinds, sayings: [saying('nicht die Bohne')] };
			return { total: 1, kinds, sayings: [saying('Ende gut, alles gut')] };
		});
		const view = open();
		await fireEvent.click(await view.findByRole('button', { name: 'Show more' }));
		await fireEvent.input(view.getByTestId('sayings-search'), { target: { value: 'Ende' } });
		await view.findByText('Ende gut, alles gut');
		release({ total: 2, kinds, sayings: [saying('auf der Hand liegen')] });
		await new Promise((r) => setTimeout(r, 0));
		expect(view.queryByText('auf der Hand liegen')).toBeNull();
		expect(view.getAllByTestId('saying')).toHaveLength(1);
	});

	it('keeps the list when Show more fails, says so and tries again', async () => {
		let fail = true;
		getSayings.mockImplementation(async (arg?: { offset?: number }) => {
			if (arg?.offset) {
				if (fail) throw new Error('offline');
				return { total: 2, kinds, sayings: [saying('auf der Hand liegen')] };
			}
			return { total: 2, kinds, sayings: [saying('nicht die Bohne')] };
		});
		const view = open();
		await fireEvent.click(await view.findByRole('button', { name: 'Show more' }));
		expect(await view.findByRole('alert')).toBeTruthy();
		expect(view.getByText('nicht die Bohne')).toBeTruthy();
		fail = false;
		await fireEvent.click(view.getByRole('button', { name: 'Show more' }));
		expect(await view.findByText('auf der Hand liegen')).toBeTruthy();
		expect(view.queryByRole('alert')).toBeNull();
	});

	it('clips a long search from a link before the first request', async () => {
		getSayings.mockResolvedValue({ total: 0, kinds: [], sayings: [] });
		const view = open('a'.repeat(101));
		await waitFor(() => expect(getSayings).toHaveBeenCalled());
		expect(getSayings.mock.calls[0][0].q).toBe('a'.repeat(100));
		expect(await view.findAllByText('No sayings match')).toHaveLength(2);
	});
});
