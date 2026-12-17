import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/library.ts', () => ({
	listSources: vi.fn(),
	listBooks: vi.fn(),
	browseSource: vi.fn(),
	searchSource: vi.fn(),
	importFromSource: vi.fn(),
	gradedCatalogue: vi.fn()
}));

import { browseSource, listBooks, listSources } from '#lib/api/library.ts';
import type { SourceInfo, SourceResult } from '#lib/api/types.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import SourceBrowser from './SourceBrowser.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const SOURCE: SourceInfo = {
	id: 'gutenberg',
	name: 'Project Gutenberg',
	languages: ['zh', 'en'],
	license: 'Public domain',
	attribution: 'Project Gutenberg'
} as SourceInfo;

const RESULT: SourceResult = {
	sourceId: 'g-1',
	title: '故乡',
	author: 'Lu Xun',
	language: 'zh',
	note: '',
	reading: ''
} as SourceResult;

beforeEach(() => {
	ctx.session.workspaces.set({
		list: [{ id: 1, language: 'zh', name: 'Chinese' } as never],
		current: { id: 1, language: 'zh', name: 'Chinese' } as never
	});
	vi.mocked(listSources).mockResolvedValue([SOURCE]);
	vi.mocked(listBooks).mockResolvedValue([]);
	vi.mocked(browseSource).mockResolvedValue([RESULT]);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('SourceBrowser in the lighter look (#106)', () => {
	it('uses base tabs and a search field, hairline result rows with quiet actions and no primary', async () => {
		render(SourceBrowser, { context: ctx.context });
		expect(await screen.findByRole('tab', { name: 'Project Gutenberg' })).toBeTruthy();
		await screen.findByText('故乡');
		expect(primaryActions(document.body)).toHaveLength(0);
		expect(screen.getByRole('searchbox').closest('.field')).toBeTruthy();
		const row = screen.getByText('故乡').closest('li') as HTMLElement;
		expect(row.querySelector('.button.plain')).toBeTruthy();
	});
});

describe("SourceBrowser opened on a source (#362: the Read place's Graded tile, the Import page's rows)", () => {
	it('starts on the source the link names, when there is one', async () => {
		vi.mocked(listSources).mockResolvedValue([
			SOURCE,
			{ ...SOURCE, id: 'aozora', name: 'Aozora Bunko', languages: ['ja', 'zh'] }
		]);
		render(SourceBrowser, { props: { initial: 'aozora' }, context: ctx.context });
		const tab = await screen.findByRole('tab', { name: 'Aozora Bunko' });
		await waitFor(() => expect(tab.getAttribute('aria-selected')).toBe('true'));
	});

	it('an unknown source falls back to the first of the workspace language', async () => {
		render(SourceBrowser, { props: { initial: 'nope' }, context: ctx.context });
		const tab = await screen.findByRole('tab', { name: 'Project Gutenberg' });
		expect(tab.getAttribute('aria-selected')).toBe('true');
	});
});

describe('SourceBrowser shows only the sources of the workspace language', () => {
	const AOZORA = { ...SOURCE, id: 'aozora', name: 'Aozora Bunko', languages: ['ja'] } as SourceInfo;

	it('hides Aozora Bunko in a Chinese workspace, even when a link names it', async () => {
		vi.mocked(listSources).mockResolvedValue([SOURCE, AOZORA]);
		render(SourceBrowser, { props: { initial: 'aozora' }, context: ctx.context });
		const tab = await screen.findByRole('tab', { name: 'Project Gutenberg' });
		await waitFor(() => expect(tab.getAttribute('aria-selected')).toBe('true'));
		expect(screen.queryByRole('tab', { name: 'Aozora Bunko' })).toBeNull();
	});

	it('shows Aozora Bunko in a Japanese workspace', async () => {
		ctx.session.workspaces.set({
			list: [{ id: 2, language: 'ja', name: 'Japanese' } as never],
			current: { id: 2, language: 'ja', name: 'Japanese' } as never
		});
		vi.mocked(listSources).mockResolvedValue([SOURCE, AOZORA]);
		render(SourceBrowser, { context: ctx.context });
		const tab = await screen.findByRole('tab', { name: 'Aozora Bunko' });
		await waitFor(() => expect(tab.getAttribute('aria-selected')).toBe('true'));
		expect(screen.queryByRole('tab', { name: 'Project Gutenberg' })).toBeNull();
	});

	it('moves off a picked tab that a workspace switch hides', async () => {
		ctx.session.workspaces.set({
			list: [{ id: 2, language: 'ja', name: 'Japanese' } as never],
			current: { id: 2, language: 'ja', name: 'Japanese' } as never
		});
		vi.mocked(listSources).mockResolvedValue([{ ...SOURCE, languages: ['zh', 'ja'] } as SourceInfo, AOZORA]);
		render(SourceBrowser, { props: { initial: 'aozora' }, context: ctx.context });
		await screen.findByRole('tab', { name: 'Aozora Bunko' });
		ctx.session.workspaces.set({
			list: [{ id: 1, language: 'zh', name: 'Chinese' } as never],
			current: { id: 1, language: 'zh', name: 'Chinese' } as never
		});
		await waitFor(() => expect(screen.queryByRole('tab', { name: 'Aozora Bunko' })).toBeNull());
		const tab = screen.getByRole('tab', { name: 'Project Gutenberg' });
		await waitFor(() => expect(tab.getAttribute('aria-selected')).toBe('true'));
	});
});
