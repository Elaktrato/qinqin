import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Correction } from '#lib/api/corrections.ts';
import type { Entry } from '#lib/api/types.ts';

// Dictionary corrections on the web (#333): the suggest form, the entry page's labels and report, the review queue
// (diff, conflict, edit and approve, reject with a note, export) and the learner's own list.
vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('#lib/api/corrections.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/corrections.ts')>();
	return {
		...real,
		suggestCorrection: vi.fn(),
		myCorrections: vi.fn(),
		withdrawCorrection: vi.fn(),
		correctionQueue: vi.fn(),
		decideCorrection: vi.fn(),
		exportCorrections: vi.fn()
	};
});
vi.mock('#lib/api/groups.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/groups.ts')>();
	return { ...real, myGroups: vi.fn() };
});
vi.mock('#lib/native/files.ts', async (orig) => {
	const real = await orig<typeof import('#lib/native/files.ts')>();
	return { ...real, saveFile: vi.fn() };
});

import * as api from '#lib/api/corrections.ts';
import * as groups from '#lib/api/groups.ts';
import { saveFile } from '#lib/native/files.ts';
import { setUrl } from '#lib/testing/appState.svelte.ts';
import CorrectionQueue from './CorrectionQueue.svelte';
import EntryCorrections from './EntryCorrections.svelte';
import MyCorrections from './MyCorrections.svelte';

const sense = (glosses: string[], extra = {}) => ({
	dictionaryId: 1,
	dictionaryName: 'CC-CEDICT',
	packId: 'cedict',
	license: 'CC BY-SA 4.0',
	attribution: '',
	pos: [],
	tags: [],
	glosses,
	xrefs: [],
	...extra
});

const entry: Entry = {
	id: 7,
	language: 'zh',
	kind: 'word',
	written: '猫',
	readings: [{ type: 'pinyin', value: 'māo', plain: 'mao', ord: 0 }],
	attrs: {},
	radicalId: null,
	badges: [],
	variants: [],
	sentences: [],
	senses: [],
	senseGroups: [sense(['cat']), sense(['corrected sense'], { corrected: 'server', correctionId: 31 })],
	corrections: [
		{ id: 31, kind: 'meaning', group: null },
		{
			id: 40,
			kind: 'example',
			group: { id: 3, name: 'Class 3B' },
			example: { text: '我家有一只猫。', translation: 'We have a cat.' }
		}
	]
};

const item: Correction = {
	id: 31,
	entry: { id: 7, language: 'zh', written: '猫' },
	kind: 'meaning',
	group: null,
	before: { sense: { pos: [], glosses: ['wrong sense'] } },
	after: {
		sense: { dictionaryId: 1, ord: 1, pos: [], glosses: ['right sense'] }
	},
	conflict: false,
	reason: 'The second sense is wrong.',
	source: 'https://www.mdbg.net/',
	license: 'CC BY-SA 4.0',
	status: 'pending',
	note: '',
	author: { userId: 9, username: 'tom' },
	createdAt: '2026-12-02T10:00:00Z',
	decidedAt: null
};

beforeEach(() => {
	setUrl('/entry/7');
	vi.mocked(groups.myGroups).mockResolvedValue([
		{
			id: 3,
			name: 'Class 3B',
			description: '',
			locked: false,
			memberCount: 9,
			admins: [],
			role: 'member',
			status: 'active',
			joinedAt: null
		}
	]);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('EntryCorrections', () => {
	it('labels the applied corrections and offers Report', async () => {
		render(EntryCorrections, { entry });
		const list = screen.getByRole('list', {
			name: 'Corrections of this entry'
		});
		const li = within(list).getAllByRole('listitem');
		expect(li[0].textContent).toContain('Meaning · Corrected on this server');
		expect(li[1].textContent).toContain('Example · Corrected in Class 3B');
		expect(li[1].textContent).toContain('我家有一只猫。');
		expect(within(li[0]).getByRole('button', { name: 'Report' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Your correction suggestions' }).getAttribute('href')).toBe(
			'/corrections'
		);
	});

	it('sends a reading suggestion for a group, starting from the readings shown, and says the licence', async () => {
		vi.mocked(api.suggestCorrection).mockResolvedValue(item);
		render(EntryCorrections, { entry });
		await fireEvent.click(screen.getByRole('button', { name: 'Suggest a correction' }));
		const reading = screen.getByLabelText('Reading (pinyin)') as HTMLInputElement;
		expect(reading.value).toBe('māo');
		await fireEvent.input(reading, { target: { value: 'māo1' } });
		await screen.findByRole('option', { name: 'Class 3B' });
		await fireEvent.change(screen.getByLabelText('For'), {
			target: { value: '3' }
		});
		await fireEvent.input(screen.getByLabelText('Why is it wrong?'), {
			target: { value: 'tone' }
		});
		expect(screen.getByText(/shared under CC BY-SA 4.0/)).toBeTruthy();
		expect(screen.getByText(/group admins of Class 3B review it/)).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Send suggestion' }));
		await waitFor(() =>
			expect(api.suggestCorrection).toHaveBeenCalledWith(7, {
				kind: 'reading',
				groupId: 3,
				patch: { readings: [{ type: 'pinyin', value: 'māo1' }] },
				reason: 'tone',
				source: ''
			})
		);
		expect(await screen.findByText('Thanks! Your suggestion waits for review.')).toBeTruthy();
	});

	it('opens the form from a personal edit (?suggest=reading) and fills a meaning from the chosen sense', async () => {
		setUrl('/entry/7?suggest=meaning');
		render(EntryCorrections, { entry });
		const glosses = (await screen.findByLabelText('Meanings, one per line')) as HTMLTextAreaElement;
		expect(glosses.value).toBe('cat');
		await fireEvent.change(screen.getByLabelText('Meaning'), {
			target: { value: '1:-1' }
		});
		expect(glosses.value).toBe('');
	});
});

describe('CorrectionQueue', () => {
	it('shows the diff and approves an edited correction with a note', async () => {
		vi.mocked(api.correctionQueue).mockResolvedValue([item]);
		vi.mocked(api.decideCorrection).mockResolvedValue({
			...item,
			status: 'approved'
		});
		render(CorrectionQueue, { scope: { kind: 'server' } });
		const li = (await screen.findAllByRole('listitem')).find((x) => x.textContent?.includes('猫'))!;
		expect(li.textContent).toContain('wrong sense');
		expect(li.textContent).toContain('right sense');
		expect(li.textContent).toContain('by tom');
		await fireEvent.click(within(li).getByRole('button', { name: 'Edit and approve' }));
		await fireEvent.input(within(li).getByLabelText('Meanings, one per line'), {
			target: { value: 'a better sense' }
		});
		await fireEvent.input(within(li).getByLabelText('Note to the author (optional)'), {
			target: { value: 'thanks' }
		});
		await fireEvent.click(within(li).getByRole('button', { name: 'Approve edited' }));
		await waitFor(() =>
			expect(api.decideCorrection).toHaveBeenCalledWith({ kind: 'server' }, 31, {
				action: 'approve',
				patch: {
					sense: {
						dictionaryId: 1,
						ord: 1,
						pos: [],
						glosses: ['a better sense']
					}
				},
				note: 'thanks'
			})
		);
	});

	it('flags a correction a dictionary update changed and offers keep and revert; exports', async () => {
		vi.mocked(api.correctionQueue).mockResolvedValue([
			{
				...item,
				status: 'approved',
				conflict: true,
				now: { sense: { pos: [], glosses: ['upstream sense'] } }
			}
		]);
		vi.mocked(api.exportCorrections).mockResolvedValue({
			format: 'qinqin-corrections',
			corrections: []
		});
		render(CorrectionQueue, { scope: { kind: 'group', groupId: 3 } });
		const li = (await screen.findAllByRole('listitem')).find((x) => x.textContent?.includes('猫'))!;
		expect(li.textContent).toContain('Changed by a dictionary update');
		expect(li.textContent).toContain('upstream sense');
		expect(within(li).getByRole('button', { name: 'Keep' })).toBeTruthy();
		await fireEvent.click(within(li).getByRole('button', { name: 'Revert' }));
		await waitFor(() =>
			expect(api.decideCorrection).toHaveBeenCalledWith({ kind: 'group', groupId: 3 }, 31, {
				action: 'revert',
				patch: undefined,
				note: ''
			})
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Export approved' }));
		await waitFor(() =>
			expect(saveFile).toHaveBeenCalledWith(
				'qinqin-group-3-corrections.json',
				'application/json',
				expect.any(Blob)
			)
		);
	});
});

describe('MyCorrections', () => {
	it('puts the intro right under the title, above the empty state', async () => {
		vi.mocked(api.myCorrections).mockResolvedValue([]);
		render(MyCorrections);
		const empty = await screen.findByRole('heading', { name: 'You have not suggested a correction yet.' });
		const title = screen.getByRole('heading', { level: 1 });
		const intro = screen.getByText(
			"Corrections you suggested on entry pages, with the decision and the reviewer's note."
		);
		expect(title.compareDocumentPosition(intro) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
		expect(intro.compareDocumentPosition(empty) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
	});

	it('shows the States pattern: an error with Try again, then the empty list (#403)', async () => {
		vi.mocked(api.myCorrections).mockRejectedValueOnce(new TypeError('Failed to fetch')).mockResolvedValueOnce([]);
		render(MyCorrections);
		expect((await screen.findByRole('alert')).textContent).toContain('Check your connection and try again.');
		await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
		expect(await screen.findByRole('heading', { name: 'You have not suggested a correction yet.' })).toBeTruthy();
	});

	it('shows the status and the note and withdraws a waiting one', async () => {
		vi.mocked(api.myCorrections).mockResolvedValue([
			{
				...item,
				author: undefined,
				status: 'approved',
				note: 'Thanks, fixed.'
			},
			{
				...item,
				id: 32,
				author: undefined,
				kind: 'reading',
				after: { readings: [{ type: 'pinyin', value: 'māo' }] }
			}
		]);
		vi.mocked(api.withdrawCorrection).mockResolvedValue(undefined);
		render(MyCorrections);
		const li = await screen.findAllByRole('listitem');
		expect(li[0].textContent).toContain('Approved');
		expect(li[0].textContent).toContain('Note: Thanks, fixed.');
		expect(within(li[0]).queryByRole('button', { name: 'Withdraw' })).toBeNull();
		await fireEvent.click(within(li[1]).getByRole('button', { name: 'Withdraw' }));
		await waitFor(() => expect(api.withdrawCorrection).toHaveBeenCalledWith(32));
		expect(await screen.findByText('Suggestion withdrawn.')).toBeTruthy();
	});
});
