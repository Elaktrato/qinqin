import { testContext, updateWorkspaces, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Entry, Workspace } from '#lib/api/types.ts';
import type { ReadingPitch } from '#lib/pitch/answer.ts';
import type { FlowItem } from '../session/cardFlow';

const { getEntryPitch, entryPicture } = vi.hoisted(() => ({ getEntryPitch: vi.fn(), entryPicture: vi.fn() }));
vi.mock('#lib/api/pitch.ts', async (original) => ({
	...(await original<typeof import('#lib/api/pitch.ts')>()),
	getEntryPitch
}));
vi.mock('#lib/api/images.ts', async (original) => ({
	...(await original<typeof import('#lib/api/images.ts')>()),
	entryPicture
}));
vi.mock('#lib/components/PlayButton.svelte', () => ({ default: () => ({}) }));

import VocabCard from '../cards/VocabCard.svelte';
import CardHarness from './testing/CardHarness.svelte';

const neko: ReadingPitch = {
	reading: 'ねこ',
	morae: ['ね', 'こ'],
	accents: [{ downstep: 1, kind: 'atamadaka', pattern: 'HLL' }],
	source: { packId: 'unidic-pitch', name: 'UniDic accent types', license: 'BSD-3-Clause' }
};
const entry = {
	id: 1,
	language: 'ja',
	kind: 'word',
	written: '猫',
	readings: [{ type: 'kana', value: 'ねこ', plain: 'neko', ord: 0 }],
	badges: [],
	variants: [],
	sentences: [],
	senses: [{ dictionaryId: 1, dictionaryName: 'JMdict', packId: 'j', license: 'x', attribution: 'x', gloss: 'cat' }]
} as unknown as Entry;
const item: FlowItem = { cardId: 'c-vocab-1', kind: 'vocab', entryId: 1, virtual: false, card: null };

let ctx: TestContext;
function setup(revealed: boolean, settings: Record<string, unknown> = {}) {
	ctx = testContext();
	const ws: Workspace = { id: 4, language: 'ja', name: '', settings, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	return render(CardHarness, {
		context: ctx.context,
		props: {
			card: VocabCard,
			cardProps: { item, entry, revealed, onDone: vi.fn() },
			hintPlan: { always: [], onRequest: [] },
			done: revealed,
			onhints: () => {}
		}
	});
}

beforeEach(() => {
	getEntryPitch.mockReset().mockResolvedValue([neko]);
	entryPicture.mockReset().mockResolvedValue(null);
});
afterEach(cleanup);

describe('pitch-accent lines on a card (#281)', () => {
	it('draws the line in the answer, named for screen readers, with its credit', async () => {
		setup(true);
		const img = await screen.findByRole('img', { name: 'Pitch of ねこ: atamadaka, drops after mora 1' });
		expect(img.closest('section')?.getAttribute('aria-labelledby')).toBeTruthy();
		expect(screen.getByText('Pitch accent from UniDic accent types (BSD-3-Clause)')).toBeTruthy();
	});

	it('draws nothing before the answer is shown', async () => {
		setup(false);
		await Promise.resolve();
		expect(getEntryPitch).not.toHaveBeenCalled();
		expect(screen.queryByTestId('pitch-lines')).toBeNull();
	});

	it('draws nothing with the aid off', async () => {
		setup(true, { visualAids: { pitchAccent: false } });
		await Promise.resolve();
		expect(getEntryPitch).not.toHaveBeenCalled();
		expect(screen.queryByTestId('pitch-lines')).toBeNull();
	});
});
