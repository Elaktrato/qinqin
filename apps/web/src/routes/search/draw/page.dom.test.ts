// The draw page (#70; the DictionaryDraw board, #361): the library head with the way back to the Dictionary, one
// muted line, the pad; a language without stroke data says so where the pad would be.
import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { testContext, type TestContext } from '#lib/testing/context.ts';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('#lib/api/characters.ts', () => ({ fetchCharacters: vi.fn(async () => ({ chars: [], count: 0 })) }));
vi.mock('#lib/api/strokeShapes.ts', () => ({
	fetchStrokeShapes: vi.fn(async () => ({ language: 'zh', candidates: { chars: ['好'] } }))
}));
vi.mock('#lib/search/charStages.ts', () => ({ charStager: vi.fn(async () => () => new Map()) }));

import Page from './+page.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});
afterEach(cleanup);

describe('/search/draw', () => {
	it('has the library head, the line and the pad', async () => {
		ctx.session.workspaces.set({ list: [], current: { id: 3, language: 'zh', name: 'Chinese' } as never });
		render(Page, { context: ctx.context });
		expect(screen.getByRole('heading', { level: 1, name: 'Draw a character' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Back to the Dictionary' }).getAttribute('href')).toBe('/search');
		expect(screen.getByText(/in any stroke order/)).toBeTruthy();
		expect(await screen.findByTestId('handwriting-pad')).toBeTruthy();
	});

	it('a language without stroke data says so instead of the pad', () => {
		ctx.session.workspaces.set({ list: [], current: { id: 4, language: 'ko', name: 'Korean' } as never });
		render(Page, { context: ctx.context });
		expect(screen.getByText(/needs a language with stroke data/)).toBeTruthy();
		expect(screen.queryByTestId('handwriting-pad')).toBeNull();
	});
});
