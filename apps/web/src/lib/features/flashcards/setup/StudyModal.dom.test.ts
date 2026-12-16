import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { tick } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const { goto } = vi.hoisted(() => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('$app/navigation', () => ({ goto }));
vi.mock('#lib/api/schemes.ts', () => ({ getSchemes: vi.fn(async () => []), getSchemeEntries: vi.fn(async () => []) }));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));

const { loadReview } = vi.hoisted(() => ({ loadReview: vi.fn() }));
vi.mock('#lib/features/grammar/review/review.ts', () => ({ loadReview }));

import { getSchemeEntries, getSchemes } from '#lib/api/schemes.ts';
import type { Scheme } from '#lib/api/types.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { SESSION_CONFIG_KEY } from '../session/session';
import { defaultSetup, type StudySetup } from './setup';
import { StudySetups } from './setupStore.svelte';
import { ApiError } from '#lib/api/client.ts';
import { t } from '#lib/i18n/index.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import * as build from '#lib/testing/study.ts';
import { studyDay } from '#lib/time/studyDay.ts';
import StudyModal from './StudyModal.svelte';

let ctx: TestContext;
let saved: StudySetup;
let update: ReturnType<typeof vi.spyOn>;

const WRITTEN = ['', '学校', '水', '本', '私'];

function vocab(n: number, deckIds = ['general']) {
	return build.card({
		id: `c-vocab-${n}`,
		kind: 'vocab',
		entryId: n,
		written: WRITTEN[n],
		deckIds,
		createdAt: `2026-01-0${n}T00:00:00.000Z`
	});
}

const DECK = { id: 'd1', name: 'Verbs', createdAt: '2026-01-01T00:00:00Z' };

function workspace(language: string): void {
	ctx.session.workspaces.set({
		list: [{ id: 1, language, name: language } as never],
		current: { id: 1, language, name: language } as never
	});
}

async function open(): Promise<HTMLElement> {
	ctx.session.studyModal.show();
	render(StudyModal, { context: ctx.context });
	return screen.findByRole('dialog', { name: 'Study all' });
}

// The rows API the session's real store talks to: GET answers `saved` (after `rowsGate`, when set),
// PUT stores the body or throws `putError`.
let rowsGate: Promise<void> | null;
let putError: unknown;
// POST /api/study/eligibility: the companion kinds of each asked entry (default: every kind).
let eligible: (id: number) => string[];

beforeEach(() => {
	saved = defaultSetup();
	rowsGate = null;
	putError = null;
	eligible = () => ['sentence', 'writing', 'tone', 'reverse', 'cloze'];
	const row = () => ({
		key: 'study-setup',
		userId: 1,
		workspaceId: 1,
		data: saved,
		version: 1,
		updatedAt: '2026-11-25T00:00:00Z',
		deletedAt: null
	});
	ctx = testContext({
		routes: {
			'GET /api/rows': async () => {
				if (rowsGate !== null) await rowsGate;
				return [row()];
			},
			'POST /api/study/eligibility': (body: unknown) => ({
				entries: Object.fromEntries((body as { ids: number[] }).ids.map((id) => [String(id), eligible(id)]))
			}),
			'PUT /api/rows/study-setup': (body: unknown) => {
				if (putError !== null) throw putError;
				saved = body as StudySetup;
				return row();
			}
		}
	});
	workspace('ja');
	update = vi.spyOn(StudySetups.prototype, 'update');
	vi.mocked(loadStudyHistory).mockResolvedValue(
		build.history({ decks: [DECK], cards: [vocab(1), vocab(2, ['d1'])] })
	);
});

afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
	vi.unstubAllGlobals();
	sessionStorage.clear();
	localStorage.clear();
});

describe('the study modal', () => {
	it('is a dialog titled Study all (Start board): What, Mix in, Length and focus on Start · n; no koi under the controls', async () => {
		const dialog = await open();
		await waitFor(() => expect(dialog.textContent).toContain('Today’s plan · 2'));
		const start = within(dialog).getByRole('button', { name: 'Start · 2' });
		await waitFor(() => expect(document.activeElement).toBe(start));
		expect(within(dialog).getByRole('button', { name: /^What/ }).textContent).toContain('All my decks');
		expect(within(dialog).getByRole('heading', { level: 3, name: 'Mix in' })).toBeTruthy();
		expect(within(dialog).getByRole('switch', { name: /^Vocab/ }).textContent).toContain('2');
		expect(within(dialog).getByRole('radio', { name: 'Today’s plan · 2' }).getAttribute('aria-checked')).toBe(
			'true'
		);
		expect(within(dialog).getByRole('radio', { name: 'All due · 2' })).toBeTruthy();
		expect(dialog.querySelector('.koi-field')).toBeNull();
	});

	it('What opens "What to study": decks with what each holds today, a level, Advanced, Done back to Start', async () => {
		const dialog = await open();
		await waitFor(() => expect(dialog.textContent).toContain('Today’s plan · 2'));
		await fireEvent.click(within(dialog).getByRole('button', { name: /^What/ }));
		expect(await within(dialog).findByRole('heading', { name: 'What to study' })).toBeTruthy();
		expect(within(dialog).getByRole('checkbox', { name: 'General · 1 due' })).toBeTruthy();
		expect(within(dialog).getByRole('checkbox', { name: 'Verbs · 1 due' })).toBeTruthy();
		await fireEvent.click(within(dialog).getByRole('checkbox', { name: 'Verbs · 1 due' }));
		expect(update).toHaveBeenCalledWith(1, { decks: ['general'] });
		expect(
			within(dialog)
				.getByRole('link', { name: /^Advanced/ })
				.getAttribute('href')
		).toBe(`/study/advanced?from=${encodeURIComponent(location.pathname)}`);
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Done' }));
		await waitFor(() =>
			expect(within(dialog).getByRole('button', { name: /^What/ }).textContent).toContain('My decks · 1 of 2')
		);
	});

	it('is the bottom sheet on the phone, still titled', async () => {
		vi.stubGlobal('matchMedia', (query: string) => ({
			matches: true,
			media: query,
			addEventListener() {},
			removeEventListener() {}
		}));
		const sheet = await open();
		expect(sheet.className).toContain('sheet');
		expect(within(sheet).getByRole('heading', { name: 'Study all' })).toBeTruthy();
	});

	it('shows only the kinds the language offers', async () => {
		workspace('es');
		const dialog = await open();
		await within(dialog).findByRole('switch', { name: /^Vocab/ });
		expect(within(dialog).queryByRole('switch', { name: /^Writing/ })).toBeNull();
		expect(within(dialog).queryByRole('switch', { name: /^Tone/ })).toBeNull();
	});

	it('shows Reverse only when a selected deck switches it on', async () => {
		const dialog = await open();
		await waitFor(() => expect(dialog.textContent).toContain('Today’s plan · 2'));
		expect(within(dialog).queryByRole('switch', { name: /^Reverse/ })).toBeNull();
		cleanup();
		vi.mocked(loadStudyHistory).mockResolvedValue(
			build.history({
				decks: [DECK],
				cards: [vocab(1, ['d1'])],
				deckSettings: { d1: { deckId: 'd1', cardTypes: ['reverse'], extra: {} } }
			})
		);
		const again = await open();
		expect(
			((await within(again).findByRole('switch', { name: /^Reverse/ })) as HTMLElement).getAttribute(
				'aria-checked'
			)
		).toBe('true');
	});

	it('the last chip stays selected', async () => {
		const dialog = await open();
		const vocabChip = (await within(dialog).findByRole('switch', { name: /^Vocab/ })) as HTMLButtonElement;
		expect(vocabChip.getAttribute('aria-checked')).toBe('true');
		expect(vocabChip.disabled).toBe(true);
	});

	it('a chip saves the setup at once, for the workspace it was clicked in', async () => {
		const dialog = await open();
		await fireEvent.click(await within(dialog).findByRole('switch', { name: /^Writing/ }));
		expect(update).toHaveBeenCalledWith(1, { cardTypes: ['vocab', 'writing'] });
		await waitFor(() => expect(saved.cardTypes).toEqual(['vocab', 'writing']));
	});

	it('on a cold start the chips wait for the saved setup; a chip then keeps the synced members (review blocker)', async () => {
		let release!: () => void;
		rowsGate = new Promise<void>((r) => (release = r));
		saved = { ...defaultSetup(), decks: ['d1'], newLimit: 7, typeOrder: 'grouped' };
		const dialog = await open();
		const writing = (await within(dialog).findByRole('switch', { name: /^Writing/ })) as HTMLButtonElement;
		expect(writing.disabled).toBe(true);
		release();
		await waitFor(() => expect(writing.disabled).toBe(false));
		await fireEvent.click(writing);
		await waitFor(() =>
			expect(saved).toMatchObject({
				decks: ['d1'],
				newLimit: 7,
				typeOrder: 'grouped',
				cardTypes: ['vocab', 'writing']
			})
		);
	});

	it('opening it writes nothing, even when it repaired the saved setup, and says what it fell back to', async () => {
		saved = { ...defaultSetup(), decks: ['gone'] };
		const dialog = await open();
		await waitFor(() => expect(dialog.textContent).toContain('The decks you chose are gone; studying all decks.'));
		expect(update).not.toHaveBeenCalled();
	});

	it('Start writes the running session from the saved setup and goes to the session, closing the modal', async () => {
		saved = { ...defaultSetup(), newLimit: 7 };
		const dialog = await open();
		const start = within(dialog).getByRole('button', { name: /^Start · / });
		await waitFor(() => expect((start as HTMLButtonElement).disabled).toBe(false));
		await fireEvent.click(start);
		const config = JSON.parse(sessionStorage.getItem(SESSION_CONFIG_KEY)!);
		expect(config).toMatchObject({
			mode: 'decks',
			deckIds: ['general', 'd1'],
			newLimit: 7,
			cardTypes: ['vocab', 'read'],
			from: location.pathname
		});
		expect(config.studyAll).toBeUndefined();
		expect(Number.isInteger(config.seed)).toBe(true);
		expect(goto).toHaveBeenCalledWith('/study/session');
		expect(ctx.session.studyModal.open).toBe(false);
		expect(update).not.toHaveBeenCalled();
	});

	it('Length "All due" marks the session Study all', async () => {
		const dialog = await open();
		await fireEvent.click(await within(dialog).findByRole('radio', { name: /^All due/ }));
		const start = within(dialog).getByRole('button', { name: /^Start · / }) as HTMLButtonElement;
		await waitFor(() => expect(start.disabled).toBe(false));
		await fireEvent.click(start);
		expect(JSON.parse(sessionStorage.getItem(SESSION_CONFIG_KEY)!).studyAll).toBe(true);
	});

	it('with nothing to study it says so and Start is disabled', async () => {
		eligible = () => [];
		const reviewed = build.review({ cardId: 'c-vocab-1', ts: new Date().toISOString(), grade: 4 });
		vi.mocked(loadStudyHistory).mockResolvedValue(
			build.history({ decks: [], cards: [vocab(1)], reviews: [reviewed] })
		);
		const dialog = await open();
		await waitFor(() =>
			expect(dialog.textContent).toContain('Nothing is due and no new cards are left in the selected decks.')
		);
		expect((within(dialog).getByRole('button', { name: /^Start · / }) as HTMLButtonElement).disabled).toBe(true);
	});

	it('a vacation day shows the vacation note and Start is disabled', async () => {
		const today = studyDay([]).today();
		vi.mocked(loadStudyHistory).mockResolvedValue(
			build.history({
				cards: [vocab(1)],
				vacations: [
					{
						version: 1,
						id: 'V',
						start: today,
						end: null,
						scope: 'all',
						createdDay: today,
						createdAt: `${today}T00:00:00Z`
					}
				]
			})
		);
		const dialog = await open();
		await waitFor(() => expect(dialog.textContent).toMatch(/On vacation|Vacation/));
		expect((within(dialog).getByRole('button', { name: /^Start · / }) as HTMLButtonElement).disabled).toBe(true);
		expect(within(dialog).getByRole('link', { name: 'Change' }).getAttribute('href')).toBe('/settings?tab=study');
	});

	it('an unsaved change says so: offline it is kept, a refusal says why (record 0001)', async () => {
		putError = new TypeError('Failed to fetch');
		const dialog = await open();
		await fireEvent.click(await within(dialog).findByRole('switch', { name: /^Writing/ }));
		expect(await within(dialog).findByText(/^Not saved yet/)).toBeTruthy();
		putError = new ApiError(413, JSON.stringify({ error: 'too_large', message: 'x' }));
		await fireEvent.click(within(dialog).getByRole('switch', { name: /^Word Salad/ }));
		// A refusal drops the change and shows the error's own text, not the offline line.
		await waitFor(() => expect(within(dialog).getByRole('alert').textContent).toBe(t('apiError.tooLarge')));
		expect(
			within(dialog)
				.getByRole('switch', { name: /^Word Salad/ })
				.getAttribute('aria-checked')
		).toBe('false');
	});

	it('a level setup shows the scheme and level in What', async () => {
		const scheme = {
			id: 3,
			name: 'JLPT',
			unit: 'word',
			language: 'ja',
			levels: [{ id: 1, ord: 1, name: 'N5' }]
		} as Scheme;
		vi.mocked(getSchemes).mockResolvedValue([scheme]);
		saved = { ...defaultSetup(), mode: 'levels', schemeId: 3, levelName: 'N5' };
		const dialog = await open();
		await waitFor(() => expect(dialog.textContent).toContain('JLPT · N5'));
	});

	it('a switch in a level setup does not read the level again, so the card types do not flicker', async () => {
		vi.mocked(getSchemes).mockResolvedValue([
			{ id: 3, name: 'JLPT', unit: 'word', language: 'ja', levels: [{ id: 1, ord: 1, name: 'N5' }] } as Scheme
		]);
		saved = { ...defaultSetup(), mode: 'levels', schemeId: 3, levelName: 'N5' };
		const dialog = await open();
		await waitFor(() => expect(dialog.textContent).toContain('JLPT · N5'));
		await waitFor(() => expect(getSchemeEntries).toHaveBeenCalledTimes(1));
		const chip = (await within(dialog).findByRole('switch', { name: /^Writing/ })) as HTMLButtonElement;
		await waitFor(() => expect(chip.disabled).toBe(false));
		await fireEvent.click(chip);
		await waitFor(() => expect(saved.cardTypes).toContain('writing'));
		await tick();
		expect(getSchemeEntries).toHaveBeenCalledTimes(1);
	});

	it('a failed scheme read keeps a level setup a level setup (review)', async () => {
		vi.mocked(getSchemes).mockRejectedValue(new Error('down'));
		saved = { ...defaultSetup(), mode: 'levels', schemeId: 3, levelName: 'N5' };
		const dialog = await open();
		await waitFor(() => expect(dialog.textContent).toContain('Could not load level schemes.'));
		expect(dialog.textContent).not.toContain('Your level is no longer installed');
		expect((within(dialog).getByRole('button', { name: /^Start · / }) as HTMLButtonElement).disabled).toBe(true);
	});

	it('hides a card type with nothing to study and says why; it comes back with its cards (#289)', async () => {
		saved = { ...defaultSetup(), cardTypes: ['vocab', 'sentence'] };
		eligible = (id) => (id === 1 ? ['writing'] : ['writing', 'reverse']);
		const dialog = await open();
		await waitFor(() =>
			expect(dialog.textContent).toContain('Word Salad: no example sentences for these words yet.')
		);
		expect(within(dialog).queryByRole('switch', { name: /^Word Salad/ })).toBeNull();
		expect(within(dialog).getByRole('switch', { name: /^Writing/ })).toBeTruthy();
		// Vocab is the last visible selected chip: locked, and the hidden choice is kept.
		expect((within(dialog).getByRole('switch', { name: /^Vocab/ }) as HTMLButtonElement).disabled).toBe(true);
		expect(dialog.textContent).toContain('Start · 2');
		expect(update).not.toHaveBeenCalled();

		// A sentence arrives for 学校: the type is offered again, still checked.
		cleanup();
		ctx.session.studyModal.hide();
		eligible = (id) => (id === 1 ? ['sentence', 'writing'] : ['writing']);
		ctx.session.eligibility.forget(1);
		const again = await open();
		const salad = (await within(again).findByRole('switch', { name: /^Word Salad/ })) as HTMLButtonElement;
		expect(salad.getAttribute('aria-checked')).toBe('true');
		await waitFor(() => expect(again.textContent).toContain('Start · 3'));
		expect(again.textContent).not.toContain('no example sentences');
	});

	it('a deck selection with nothing at all to study shows no chips and the empty state', async () => {
		eligible = () => [];
		const reviewed = [1, 2].map((n) =>
			build.review({ cardId: `c-vocab-${n}`, ts: new Date().toISOString(), grade: 4 })
		);
		vi.mocked(loadStudyHistory).mockResolvedValue(
			build.history({ decks: [DECK], cards: [vocab(1), vocab(2, ['d1'])], reviews: reviewed })
		);
		const dialog = await open();
		await waitFor(() =>
			expect(dialog.textContent).toContain('Nothing is due and no new cards are left in the selected decks.')
		);
		expect(within(dialog).queryAllByRole('switch')).toEqual([]);
	});

	it('Escape closes it', async () => {
		const dialog = await open();
		await fireEvent.keyDown(dialog, { key: 'Escape' });
		expect(ctx.session.studyModal.open).toBe(false);
	});

	it('reloads while open when a round brings rows of the shown workspace, not of another (#193)', async () => {
		// A deck setting written in the second of the load arrives only with the next pull round (the same-second
		// follow-up): the open modal must show it then, as the advanced page does.
		const dialog = await open();
		await waitFor(() => expect(dialog.textContent).toContain('Today’s plan · 2'));
		expect(within(dialog).queryByRole('switch', { name: /^Reverse/ })).toBeNull();
		const calls = vi.mocked(loadStudyHistory).mock.calls.length;
		vi.mocked(loadStudyHistory).mockResolvedValue(
			build.history({
				decks: [DECK],
				cards: [vocab(1), vocab(2, ['d1'])],
				deckSettings: { general: { deckId: 'general', cardTypes: ['reverse'], extra: {} } }
			})
		);
		ctx.session.study.cache.markStale(2);
		await tick();
		expect(vi.mocked(loadStudyHistory).mock.calls.length).toBe(calls);
		ctx.session.study.cache.markStale(1);
		expect(
			((await within(dialog).findByRole('switch', { name: /^Reverse/ })) as HTMLElement).getAttribute(
				'aria-checked'
			)
		).toBe('true');
	});
});

describe('grammar review in the study modal (#181)', () => {
	const grammarOn = () => ctx.session.features.set({ list: [{ id: 'grammar', enabled: true }], status: 'ready' });
	beforeEach(() => {
		loadReview.mockResolvedValue({ round: { items: [], due: 2, new: 1, newToday: 0 } });
	});

	it('is no choice while the grammar feature is off or unknown', async () => {
		const dialog = await open();
		await within(dialog).findByRole('switch', { name: /^Writing/ });
		expect(within(dialog).queryByRole('switch', { name: /^Grammar review/ })).toBeNull();
		ctx.session.features.set({ list: [{ id: 'grammar', enabled: false }], status: 'ready' });
		await Promise.resolve();
		expect(within(dialog).queryByRole('switch', { name: /^Grammar review/ })).toBeNull();
	});

	it('is a switch with the points due that saves the setup at once', async () => {
		grammarOn();
		const dialog = await open();
		const chip = (await within(dialog).findByRole('switch', { name: /^Grammar review/ })) as HTMLButtonElement;
		expect(chip.getAttribute('aria-checked')).toBe('false');
		await waitFor(() => expect(chip.textContent).toContain('3'));
		await waitFor(() => expect(chip.disabled).toBe(false));
		await fireEvent.click(chip);
		expect(update).toHaveBeenCalledWith(1, { grammar: true });
		await waitFor(() => expect(saved.grammar).toBe(true));
	});

	it('Start includes it in the session, and starts with only grammar points due', async () => {
		grammarOn();
		saved = { ...defaultSetup(), grammar: true };
		eligible = () => [];
		const reviewed = build.review({ cardId: 'c-vocab-1', ts: new Date().toISOString(), grade: 4 });
		vi.mocked(loadStudyHistory).mockResolvedValue(
			build.history({ decks: [], cards: [vocab(1)], reviews: [reviewed] })
		);
		const dialog = await open();
		const start = within(dialog).getByRole('button', { name: /^Start · / }) as HTMLButtonElement;
		await waitFor(() => expect(start.disabled).toBe(false));
		await fireEvent.click(start);
		expect(JSON.parse(sessionStorage.getItem(SESSION_CONFIG_KEY)!).grammar).toBe(true);
	});

	it('with no grammar point due and no card, Start stays disabled', async () => {
		grammarOn();
		loadReview.mockResolvedValue({ round: { items: [], due: 0, new: 0, newToday: 0 } });
		saved = { ...defaultSetup(), grammar: true };
		eligible = () => [];
		const reviewed = build.review({ cardId: 'c-vocab-1', ts: new Date().toISOString(), grade: 4 });
		vi.mocked(loadStudyHistory).mockResolvedValue(
			build.history({ decks: [], cards: [vocab(1)], reviews: [reviewed] })
		);
		const dialog = await open();
		await waitFor(() =>
			expect(within(dialog).getByRole('switch', { name: /^Grammar review/ }).textContent).toContain('0')
		);
		expect((within(dialog).getByRole('button', { name: /^Start · / }) as HTMLButtonElement).disabled).toBe(true);
	});
});

describe('the study modal: review ahead and cram (#303)', () => {
	async function openPractice(): Promise<HTMLElement> {
		const dialog = await open();
		const link = within(dialog).getByRole('button', { name: 'Review ahead or cram…' }) as HTMLButtonElement;
		await waitFor(() => expect(link.disabled).toBe(false));
		await fireEvent.click(link);
		await within(dialog).findByRole('heading', { name: 'More ways to study' });
		return dialog;
	}

	it('review ahead counts the cards due in the next days; "count as real reviews" is off', async () => {
		const now = Date.now();
		const reviewed = (n: number, daysAgo: number) =>
			build.review({
				cardId: `c-vocab-${n}`,
				ts: new Date(now - daysAgo * 86_400_000).toISOString(),
				grade: 3,
				id: `r${n}`
			});
		vi.mocked(loadStudyHistory).mockResolvedValue(
			build.history({
				decks: [DECK],
				cards: [vocab(1), vocab(2, ['d1']), vocab(3)],
				reviews: [reviewed(1, 0), reviewed(2, 0)]
			})
		);
		const dialog = await openPractice();
		expect(
			within(dialog)
				.getByRole('radio', { name: /^Review ahead/ })
				.getAttribute('aria-checked')
		).toBe('true');
		const real = within(dialog).getByRole('switch', { name: /^Count these as real reviews/ });
		expect(real.getAttribute('aria-checked')).toBe('false');
		// Two cards reviewed today with Good are due within the next days; c-vocab-3 is new.
		await fireEvent.click(within(dialog).getByRole('radio', { name: '7 days' }));
		await waitFor(() =>
			expect(dialog.querySelector('[data-practice-count]')?.textContent).toContain('2 cards to practise')
		);
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Start practice' }));
		const config = JSON.parse(sessionStorage.getItem(SESSION_CONFIG_KEY)!);
		expect(config.practice).toEqual({ type: 'ahead', days: 7, size: 20, real: false });
		expect(config.grammar).toBeUndefined();
		expect(goto).toHaveBeenCalledWith('/study/session');
		expect(ctx.session.studyModal.open).toBe(false);
	});

	it('cram covers every card of the decks, new ones included, and starts with the chosen size', async () => {
		const dialog = await openPractice();
		await fireEvent.click(within(dialog).getByRole('radio', { name: /^Cram/ }));
		expect(within(dialog).queryByRole('checkbox', { name: 'Count these as real reviews' })).toBeNull();
		await waitFor(() =>
			expect(dialog.querySelector('[data-practice-count]')?.textContent).toContain('2 cards to practise')
		);
		await fireEvent.click(within(dialog).getByRole('radio', { name: '10' }));
		expect(dialog.querySelector('[data-practice-count]')?.textContent).toContain('This session: 2 cards');
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Start practice' }));
		expect(JSON.parse(sessionStorage.getItem(SESSION_CONFIG_KEY)!).practice).toEqual({
			type: 'cram',
			source: 'setup',
			size: 10
		});
	});

	it('nothing failed recently: Start practice is disabled', async () => {
		const dialog = await openPractice();
		await fireEvent.click(within(dialog).getByRole('radio', { name: /^Cram/ }));
		await fireEvent.click(within(dialog).getByRole('radio', { name: 'Failed recently' }));
		await waitFor(() =>
			expect(dialog.querySelector('[data-practice-count]')?.textContent).toContain('0 cards to practise')
		);
		expect((within(dialog).getByRole('button', { name: 'Start practice' }) as HTMLButtonElement).disabled).toBe(
			true
		);
	});

	it('promises an unchanged schedule only while the answers are not counted as real reviews (teacher review)', async () => {
		const dialog = await openPractice();
		const promise = 'Your schedule stays as it is.';
		expect(within(dialog).getByText(promise)).toBeTruthy();
		await fireEvent.click(within(dialog).getByRole('switch', { name: /^Count these as real reviews/ }));
		expect(within(dialog).queryByText(promise)).toBeNull();
		expect(dialog.textContent).not.toContain('stays as it is');
		expect(dialog.textContent).not.toContain('without changing');
		// Cram never counts as real reviews: the promise is back.
		await fireEvent.click(within(dialog).getByRole('radio', { name: /^Cram/ }));
		expect(within(dialog).getByText(promise)).toBeTruthy();
	});

	it('More ways to study is one view: the four ways as a radio list, each with its own choices (StudyCustom, #359)', async () => {
		const dialog = await openPractice();
		const ways = within(dialog).getByRole('radiogroup', { name: 'Way to study' });
		expect(
			within(ways)
				.getAllByRole('radio')
				.map((r) => r.querySelector('.label')?.textContent)
		).toEqual(['Review ahead', 'Cram', 'Weakest characters', 'Leeches']);
		expect(dialog.querySelector('[data-practice-start]')).not.toBeNull();
		await fireEvent.click(within(ways).getByRole('radio', { name: /^Leeches/ }));
		expect(dialog.querySelector('[data-practice-start]')).toBeNull();
		expect(dialog.querySelector('[data-focus-start]')?.classList.contains('primary')).toBe(true);
		expect(dialog.querySelectorAll('.primary')).toHaveLength(1);
	});

	it('Back returns to the main view', async () => {
		const dialog = await openPractice();
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Back' }));
		expect(within(dialog).getByRole('button', { name: /^Start · / })).toBeTruthy();
	});
});

describe('the study modal: focus sessions (#76)', () => {
	const now = Date.now();
	const reviewed = (n: number, grade: 1 | 2 | 3 | 4) =>
		build.review({ cardId: `c-vocab-${n}`, ts: new Date(now - 86_400_000).toISOString(), grade, id: `r${n}` });
	function focusHistory(extra: { suspendLeech?: boolean } = {}) {
		const leech = {
			...vocab(4),
			tags: ['leech'],
			...(extra.suspendLeech ? { suspended: { at: '2026-01-05T00:00:00Z', reason: 'leech' as const } } : {})
		};
		vi.mocked(loadStudyHistory).mockResolvedValue(
			build.history({
				decks: [DECK],
				cards: [vocab(1), vocab(2, ['d1']), vocab(3), leech],
				reviews: [reviewed(1, 1), reviewed(2, 3), reviewed(4, 1)]
			})
		);
	}
	async function openOn(source: 'weak' | 'leeches'): Promise<HTMLElement> {
		ctx.session.studyModal.show({ focus: source });
		render(StudyModal, { context: ctx.context });
		const dialog = await screen.findByRole('dialog', { name: 'Study all' });
		await within(dialog).findByRole('heading', { name: 'More ways to study' });
		return dialog;
	}

	it('the focus link opens the weakest characters: the count, a 20-card session, ordinary reviews', async () => {
		focusHistory();
		const dialog = await open();
		const link = within(dialog).getByRole('button', { name: 'Focus session…' }) as HTMLButtonElement;
		await waitFor(() => expect(link.disabled).toBe(false));
		await fireEvent.click(link);
		await within(dialog).findByRole('heading', { name: 'More ways to study' });
		expect(
			within(dialog)
				.getByRole('radio', { name: /^Weakest characters/ })
				.getAttribute('aria-checked')
		).toBe('true');
		expect(within(dialog).getByRole('radio', { name: '20' }).getAttribute('aria-checked')).toBe('true');
		// 学校, 水 and 私 are reviewed and weak; 本 is new. One card per word.
		await waitFor(() =>
			expect(dialog.querySelector('[data-focus-count]')?.textContent).toContain('4 weak characters')
		);
		expect(dialog.querySelector('[data-focus-count]')?.textContent).toContain('3 cards to focus on');
		expect(within(dialog).queryByRole('radio', { name: 'All' })).toBeNull();
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Start focus session' }));
		const config = JSON.parse(sessionStorage.getItem(SESSION_CONFIG_KEY)!);
		expect(config.practice).toEqual({ type: 'focus', source: 'weak', size: 20 });
		expect(goto).toHaveBeenCalledWith('/study/session');
		expect(ctx.session.studyModal.open).toBe(false);
	});

	it('opened on the leeches, it counts them and offers All; a suspended leech is named and left out', async () => {
		focusHistory({ suspendLeech: true });
		const dialog = await openOn('leeches');
		expect(
			within(dialog)
				.getByRole('radio', { name: /^Leeches/ })
				.getAttribute('aria-checked')
		).toBe('true');
		await waitFor(() =>
			expect(dialog.querySelector('[data-focus-count]')?.textContent).toContain('0 cards to focus on')
		);
		expect(dialog.textContent).toContain('1 leech is suspended and left out.');
		expect(within(dialog).getByRole('link', { name: 'Show leeches' }).getAttribute('href')).toBe(
			'/flashcards/cards?leech=1'
		);
		expect(
			(within(dialog).getByRole('button', { name: 'Start focus session' }) as HTMLButtonElement).disabled
		).toBe(true);
		await fireEvent.click(within(dialog).getByRole('radio', { name: 'All' }));
		expect(within(dialog).getByRole('radio', { name: 'All' }).getAttribute('aria-checked')).toBe('true');
		// Back to the weakest characters: All is not offered there, the size is 20 again.
		await fireEvent.click(within(dialog).getByRole('radio', { name: /^Weakest characters/ }));
		expect(within(dialog).getByRole('radio', { name: '20' }).getAttribute('aria-checked')).toBe('true');
	});

	it('a language without a character map offers only the leeches', async () => {
		workspace('ko');
		focusHistory();
		const dialog = await openOn('weak');
		expect(within(dialog).queryByRole('radio', { name: 'Weakest characters' })).toBeNull();
		await waitFor(() =>
			expect(dialog.querySelector('[data-focus-count]')?.textContent).toContain('1 card to focus on')
		);
	});

	it('not on a vacation day', async () => {
		const today = studyDay([]).today();
		vi.mocked(loadStudyHistory).mockResolvedValue(
			build.history({
				cards: [vocab(1)],
				reviews: [reviewed(1, 1)],
				vacations: [
					{
						version: 1,
						id: 'V',
						start: today,
						end: null,
						scope: 'all',
						createdDay: today,
						createdAt: `${today}T00:00:00Z`
					}
				]
			})
		);
		const dialog = await openOn('weak');
		await waitFor(() => expect(dialog.textContent).toContain('Not on a vacation day: your schedule is paused.'));
		expect(
			(within(dialog).getByRole('button', { name: 'Start focus session' }) as HTMLButtonElement).disabled
		).toBe(true);
	});

	it('Back returns to the main view', async () => {
		focusHistory();
		const dialog = await openOn('weak');
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Back' }));
		expect(within(dialog).getByRole('button', { name: /^Start · / })).toBeTruthy();
	});
});
