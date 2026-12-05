import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { installCatalogue, resetCatalogue } from '#lib/i18n/index.ts';
import en from '#lib/i18n/messages/en.json';

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('#lib/api/sharedDecks.ts', () => ({
	listSharedDecks: vi.fn(),
	getSharedDeck: vi.fn(),
	importSharedDeck: vi.fn(),
	sharedDeckFile: vi.fn(),
	resolveDeckFile: vi.fn(),
	publishDeck: vi.fn(),
	unpublishDeck: vi.fn(),
	sharedDecksAdmin: vi.fn(),
	setRequireApproval: vi.fn(),
	approveSharedDeck: vi.fn(),
	takeDownSharedDeck: vi.fn(),
	deckComments: vi.fn(),
	addDeckComment: vi.fn(),
	editDeckComment: vi.fn(),
	deleteDeckComment: vi.fn(),
	rateSharedDeck: vi.fn(),
	unrateSharedDeck: vi.fn()
}));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadRawStudyData: vi.fn()
}));
vi.mock('#lib/studycore/commands/write.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/commands/write.ts')>()),
	pushStudy: vi.fn()
}));
vi.mock('./sharedImport', async (importOriginal) => ({
	...(await importOriginal<typeof import('./sharedImport')>()),
	planSharedImport: vi.fn()
}));

import {
	approveSharedDeck,
	listSharedDecks,
	resolveDeckFile,
	sharedDecksAdmin,
	setRequireApproval,
	type SharedDeck,
	type SharedPreview
} from '#lib/api/sharedDecks.ts';
import { loadRawStudyData } from '#lib/studycore/data.ts';
import { pushStudy } from '#lib/studycore/commands/write.ts';
import { planSharedImport, type ImportPlan } from './sharedImport';
import SharedDecks from './SharedDecks.svelte';
import SharedDeckPreview from './SharedDeckPreview.svelte';

const deck = (over: Partial<SharedDeck> = {}): SharedDeck => ({
	id: 7,
	sourceId: 'abcdefabcdefabcdefabcdef',
	version: 2,
	name: 'Animals',
	description: '',
	language: 'zh',
	level: 'HSK 1',
	licence: 'CC-BY-4.0',
	author: 'bo',
	cardTypes: [],
	wordCount: 2,
	group: null,
	status: 'published',
	mine: false,
	hidden: false,
	...over
});
const preview = (over: Partial<SharedDeck> = {}): SharedPreview => ({
	deck: deck(over),
	words: [
		{ written: '狗', reading: 'gǒu', entryId: 11 },
		{ written: '猫咪咪', reading: '', entryId: null }
	],
	matched: 1,
	unmatched: 1
});

let ctx: TestContext;
beforeEach(() => {
	ctx = testContext();
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh' } as never });
	vi.mocked(listSharedDecks).mockResolvedValue([deck(), deck({ id: 8, name: 'Mine', mine: true, downloads: 3 })]);
	vi.mocked(loadRawStudyData).mockResolvedValue({ decks: [], stored: new Map() } as never);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('SharedDecks', () => {
	it("lists others' decks and the learner's own (with imports), in the workspace language", async () => {
		render(SharedDecks, { context: ctx.context });
		const others = await screen.findByRole('link', { name: /^Animals/ });
		expect(others.getAttribute('href')).toBe('/flashcards/shared/7');
		const mine = screen.getByRole('link', { name: /^Mine/ });
		expect(screen.getByRole('region', { name: 'Shared by you' }).contains(mine)).toBe(true);
		expect(mine.textContent).toContain('3 imports');
		expect(listSharedDecks).toHaveBeenCalledWith({ q: '', language: 'zh', sort: 'newest' });
		expect(screen.queryByText('Approval (server admin)')).toBeNull();
	});

	it('shows ratings and importers and reloads in the chosen order (#336)', async () => {
		vi.mocked(listSharedDecks).mockResolvedValue([deck({ rating: { average: 4.5, count: 2 }, imports: 3 })]);
		render(SharedDecks, { context: ctx.context });
		const row = await screen.findByRole('link', { name: /4\.5 ★ \(2\)/ });
		expect(row.textContent).toContain('Imported by 3 people');
		await fireEvent.click(screen.getByRole('tab', { name: 'Best rated' }));
		await waitFor(() => expect(listSharedDecks).toHaveBeenLastCalledWith({ q: '', language: 'zh', sort: 'rating' }));
	});

	it('formats the rating average in the format locale (#376)', async () => {
		installCatalogue('en', en, 'de');
		try {
			vi.mocked(listSharedDecks).mockResolvedValue([deck({ rating: { average: 4.5, count: 2 }, imports: 3 })]);
			render(SharedDecks, { context: ctx.context });
			await screen.findByRole('link', { name: /4,5 ★ \(2\)/ });
		} finally {
			resetCatalogue();
		}
	});

	it('a file that is not a deck file is refused here, without asking the server', async () => {
		render(SharedDecks, { context: ctx.context });
		const input = (await screen.findByLabelText('Import a deck file', { selector: 'input' })) as HTMLInputElement;
		const file = new File(['{"format":"other"}'], 'x.json', { type: 'application/json' });
		await fireEvent.change(input, { target: { files: [file] } });
		await screen.findByText('This is not a qinqin deck file, or it is damaged.');
		expect(resolveDeckFile).not.toHaveBeenCalled();
	});

	it('a deck file is resolved by the server and previewed', async () => {
		vi.mocked(resolveDeckFile).mockResolvedValue(preview({ id: undefined, status: 'file' }));
		render(SharedDecks, { context: ctx.context });
		const input = (await screen.findByLabelText('Import a deck file', { selector: 'input' })) as HTMLInputElement;
		const body = {
			format: 'qinqin-deck',
			formatVersion: 1,
			sourceId: '0123456789abcdef0123456789abcdef',
			version: 2,
			name: 'Animals',
			language: 'zh',
			licence: 'CC-BY-4.0',
			author: 'bo',
			words: [{ written: '狗', reading: 'gǒu' }]
		};
		const file = new File([JSON.stringify(body)], 'd.json', { type: 'application/json' });
		await fireEvent.change(input, { target: { files: [file] } });
		await screen.findByRole('heading', { name: 'Animals' });
		expect(resolveDeckFile).toHaveBeenCalledTimes(1);
		// A file has no server copy: no download, no report.
		expect(screen.queryByRole('button', { name: 'Download deck file' })).toBeNull();
	});

	it('a server admin sees the approval switch and the queue', async () => {
		ctx = testContext({ user: { admin: true } });
		ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh' } as never });
		vi.mocked(sharedDecksAdmin).mockResolvedValue({ requireApproval: false, pending: [deck({ id: 9, name: 'Queued', status: 'pending' })] });
		vi.mocked(setRequireApproval).mockResolvedValue({ requireApproval: true });
		vi.mocked(approveSharedDeck).mockResolvedValue({ deck: deck({ id: 9 }) });
		render(SharedDecks, { context: ctx.context });
		await screen.findByRole('switch', { name: 'New and updated decks wait for my approval' });
		const queue = await screen.findByRole('list', { name: 'Waiting for approval' });
		await fireEvent.click(within(queue).getByRole('button', { name: 'Approve' }));
		await waitFor(() => expect(approveSharedDeck).toHaveBeenCalledWith(9));
		const toggle = screen.getByRole('switch', { name: 'New and updated decks wait for my approval' });
		await waitFor(() => expect(toggle.hasAttribute('disabled') || toggle.getAttribute('aria-disabled') === 'true').toBe(false));
		await fireEvent.click(toggle);
		await waitFor(() => expect(setRequireApproval).toHaveBeenCalledWith(true));
	});
});

describe('SharedDeckPreview', () => {
	it('shows the licence, the matched count and which words are not here', () => {
		render(SharedDeckPreview, { props: { preview: preview(), source: { kind: 'server', id: 7 } }, context: ctx.context });
		expect(screen.getByText('Licence').closest('.row')?.textContent).toContain('CC BY 4.0');
		expect(screen.getByText('Words on this server').closest('.row')?.textContent).toContain('1 of 2');
		expect(screen.getByText('Not found here').closest('.row')?.textContent).toContain('1 · skipped');
		expect(screen.getByText(/not on this server/)).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Report' })).toBeTruthy();
	});

	it('another language: no Import, a hint to switch', () => {
		render(SharedDeckPreview, { props: { preview: preview({ language: 'ja' }), source: { kind: 'server', id: 7 } }, context: ctx.context });
		expect(screen.queryByRole('button', { name: 'Import' })).toBeNull();
		expect(screen.getByText(/Switch to a workspace in/)).toBeTruthy();
	});

	it('Import pushes the planned writes and reports what happened', async () => {
		const plan: ImportPlan = {
			merge: { added: [11], already: [], keptOut: [], flagged: [], unflagged: [], skipped: [{ written: '猫咪咪', reading: '' }], shared: { sourceId: 'abcdefabcdefabcdefabcdef', version: 2, entryIds: [11] } } as never,
			deckId: 'd-shr-abcdefabcdefabcdefabcdef',
			update: false,
			fromVersion: null,
			previous: null,
			writes: [{ op: 'x' } as never]
		};
		vi.mocked(planSharedImport).mockReturnValue(plan);
		vi.mocked(pushStudy).mockResolvedValue(undefined as never);
		render(SharedDeckPreview, { props: { preview: preview(), source: { kind: 'file' } }, context: ctx.context });
		await fireEvent.click(screen.getByRole('button', { name: 'Import' }));
		await screen.findByText('1 word added');
		expect(screen.getByText('1 word skipped: no dictionary here has it')).toBeTruthy();
		expect(pushStudy).toHaveBeenCalledWith(expect.anything(), 1, plan.writes);
	});

	it('an update asks first: Update or Keep my copy', async () => {
		const plan: ImportPlan = {
			merge: { added: [], already: [11], keptOut: [], flagged: [12], unflagged: [], skipped: [], shared: { sourceId: 'abcdefabcdefabcdefabcdef', version: 2, entryIds: [11] } } as never,
			deckId: 'd-shr-abcdefabcdefabcdefabcdef',
			update: true,
			fromVersion: 1,
			previous: null,
			writes: [{ op: 'x' } as never]
		};
		vi.mocked(planSharedImport).mockReturnValue(plan);
		render(SharedDeckPreview, { props: { preview: preview(), source: { kind: 'file' } }, context: ctx.context });
		await fireEvent.click(screen.getByRole('button', { name: 'Import' }));
		await screen.findByRole('heading', { name: 'Update your copy' });
		expect(screen.getByText('1 word the author removed is tagged removed-by-author')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Keep my copy' }));
		expect(pushStudy).not.toHaveBeenCalled();
	});

	it('a workspace switch while the update prompt is open closes it and writes nothing (review web-1)', async () => {
		const plan: ImportPlan = {
			merge: { added: [], already: [11], keptOut: [], flagged: [12], unflagged: [], skipped: [], shared: { sourceId: 'abcdefabcdefabcdefabcdef', version: 2, entryIds: [11] } } as never,
			deckId: 'd-shr-abcdefabcdefabcdefabcdef',
			update: true,
			fromVersion: 1,
			previous: null,
			writes: [{ op: 'x' } as never]
		};
		vi.mocked(planSharedImport).mockReturnValue(plan);
		vi.mocked(pushStudy).mockResolvedValue(undefined as never);
		render(SharedDeckPreview, { props: { preview: preview(), source: { kind: 'file' } }, context: ctx.context });
		await fireEvent.click(screen.getByRole('button', { name: 'Import' }));
		await screen.findByRole('heading', { name: 'Update your copy' });
		expect(vi.mocked(loadRawStudyData).mock.calls.at(-1)?.[1]).toBe(1);
		// The learner switches workspace from the top bar (no navigation): the plan of workspace 1 must go.
		ctx.session.workspaces.set({ list: [], current: { id: 2, language: 'zh', name: 'zh 2' } as never });
		await waitFor(() => expect(screen.queryByRole('heading', { name: 'Update your copy' })).toBeNull());
		expect(screen.queryByRole('button', { name: 'Update' })).toBeNull();
		expect(pushStudy).not.toHaveBeenCalled();
	});

	it('Update plans again from the rows of the workspace it was planned for (review web-1)', async () => {
		const plan: ImportPlan = {
			merge: { added: [], already: [11], keptOut: [], flagged: [12], unflagged: [], skipped: [], shared: { sourceId: 'abcdefabcdefabcdefabcdef', version: 2, entryIds: [11] } } as never,
			deckId: 'd-shr-abcdefabcdefabcdefabcdef',
			update: true,
			fromVersion: 1,
			previous: null,
			writes: [{ op: 'x' } as never]
		};
		vi.mocked(planSharedImport).mockReturnValue(plan);
		vi.mocked(pushStudy).mockResolvedValue(undefined as never);
		render(SharedDeckPreview, { props: { preview: preview(), source: { kind: 'file' } }, context: ctx.context });
		await fireEvent.click(screen.getByRole('button', { name: 'Import' }));
		await screen.findByRole('heading', { name: 'Update your copy' });
		const planned = vi.mocked(planSharedImport).mock.calls.length;
		await fireEvent.click(screen.getByRole('button', { name: 'Update' }));
		await waitFor(() => expect(pushStudy).toHaveBeenCalled());
		expect(vi.mocked(planSharedImport).mock.calls.length).toBe(planned + 1);
		expect(vi.mocked(loadRawStudyData).mock.calls.at(-1)?.[1]).toBe(1);
		expect(vi.mocked(pushStudy).mock.calls[0][1]).toBe(1);
	});
});
