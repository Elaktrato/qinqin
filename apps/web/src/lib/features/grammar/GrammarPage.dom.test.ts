import { cleanup, render, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

// The grammar views are stubbed: only the tab title is under test here.
vi.mock('./GrammarBrowse.svelte', () => import('../FeatureStub.test.svelte'));
vi.mock('./LessonView.svelte', () => import('../FeatureStub.test.svelte'));
vi.mock('./PracticeRun.svelte', () => import('../FeatureStub.test.svelte'));
vi.mock('./review/ReviewRound.svelte', () => import('../FeatureStub.test.svelte'));

import { installCatalogue, resetCatalogue } from '#lib/i18n/index.ts';
import de from '#lib/i18n/messages/de/index.ts';
import GrammarPage from './GrammarPage.svelte';

afterEach(() => {
	cleanup();
	resetCatalogue();
	document.title = '';
});

describe('the grammar tab title', () => {
	it('is in the interface language, not English (German: "Grammatik · qinqin")', async () => {
		installCatalogue('de', de);
		render(GrammarPage, { rest: '' });
		await waitFor(() => expect(document.title).toBe(`${de['grammar.title']} · ${de['app.name']}`));
		expect(document.title).not.toContain('Grammar');
	});

	it('names the review round with its own title', async () => {
		installCatalogue('de', de);
		render(GrammarPage, { rest: 'review' });
		await waitFor(() => expect(document.title).toBe(`${de['grammar.review.title']} · ${de['app.name']}`));
	});
});
