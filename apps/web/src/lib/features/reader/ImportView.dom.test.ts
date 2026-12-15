// The Import board (#362, design §10 "Read"): /reader/import — Your own text (the import panel) and the Free
// libraries, each a row to its source's tab.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/library.ts', () => ({
	listSources: vi.fn(),
	previewImport: vi.fn(),
	importText: vi.fn()
}));

import { listSources } from '#lib/api/library.ts';
import type { SourceInfo } from '#lib/api/types.ts';
import ImportView from './ImportView.svelte';

let ctx: TestContext;
beforeEach(() => {
	ctx = testContext();
	ctx.session.workspaces.set({
		list: [{ id: 1, language: 'zh', name: 'Chinese' } as never],
		current: { id: 1, language: 'zh', name: 'Chinese' } as never
	});
	vi.mocked(listSources).mockResolvedValue([
		{ id: 'graded', name: 'Graded readers', languages: ['zh', 'ja'] },
		{ id: 'gutenberg', name: 'Project Gutenberg', languages: ['zh', 'en'] },
		{ id: 'aozora', name: 'Aozora Bunko', languages: ['ja'] }
	] as SourceInfo[]);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('ImportView (#362)', () => {
	it('has a back button, the import panel under Your own text, and the free libraries of this language', async () => {
		render(ImportView, { context: ctx.context });
		expect(screen.getByRole('heading', { level: 1, name: 'Add your own text' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Back to library' }).getAttribute('href')).toBe('/reader');
		expect(screen.getByRole('heading', { name: 'Your own text' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Next' })).toBeTruthy();
		const libraries = await screen.findByRole('list', { name: 'Free libraries' });
		const rows = within(libraries).getAllByRole('link');
		expect(rows.map((r) => r.getAttribute('href'))).toEqual([
			'/reader/sources?source=graded',
			'/reader/sources?source=gutenberg'
		]);
	});

	it('without the upload permission the free libraries stay open', async () => {
		ctx.session.permissions.set({ uploadTexts: { allowed: false, reason: 'group' } } as never);
		render(ImportView, { context: ctx.context });
		expect(await screen.findByRole('list', { name: 'Free libraries' })).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Next' })).toBeNull();
	});
});
