import { testContext, updateWorkspaces } from '#lib/testing/context.ts';
import { cleanup, render } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';

const { entryPicture } = vi.hoisted(() => ({ entryPicture: vi.fn() }));
vi.mock('#lib/api/images.ts', async (original) => ({
	...(await original<typeof import('#lib/api/images.ts')>()),
	entryPicture
}));

import WordCard from './WordCard.svelte';
import type { WordInfo } from './flow';

const svg = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 72 72"><path d="M0 0"/></svg>';
const picture = {
	packId: 'images-openmoji',
	concept: '1F34E',
	label: 'red apple',
	credit: 'OpenMoji',
	license: 'CC BY-SA 4.0',
	attribution: '',
	basis: 'gloss',
	sense: 0,
	score: 90,
	svg
};

function open(word: WordInfo) {
	const ctx = testContext();
	const ws: Workspace = { id: 4, language: 'de', name: '', settings: {}, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	return render(WordCard, {
		props: { word, language: 'de', deviceVoice: false, heading: 'New word' },
		context: ctx.context
	});
}

const apfel: WordInfo = { key: 'Apfel', form: 'Apfel', reading: '', entryId: 31, gloss: 'apple' };

beforeEach(() => entryPicture.mockReset());
afterEach(cleanup);

describe('WordCard', () => {
	it('shows the picture of a new word, as a Starter card does (usability run 2)', async () => {
		entryPicture.mockResolvedValue(picture);
		const view = open(apfel);
		const figure = await view.findByTestId('entry-picture');
		expect(figure.querySelector('[role="img"]')?.getAttribute('aria-label')).toBe('red apple');
		expect(entryPicture.mock.calls[0][0]).toBe(31);
	});

	it('asks for no picture when the step names no entry', () => {
		const view = open({ ...apfel, entryId: 0 });
		expect(entryPicture).not.toHaveBeenCalled();
		expect(view.queryByTestId('entry-picture')).toBeNull();
	});
});
