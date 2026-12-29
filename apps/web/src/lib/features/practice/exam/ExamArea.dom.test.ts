// The practice exam area in the DOM (#659): an exam kept on the device opens on the exam screen and takes answers
// without reloading the area (its load effect depends on the workspace only), and a time-up exam left while away is
// handed in once, as it stands, when the exams open.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn(),
	getStudyData: vi.fn()
}));
vi.mock('./running', async (importOriginal) => ({
	...(await importOriginal<typeof import('./running')>()),
	examStorage: vi.fn()
}));
vi.mock('./api', async (importOriginal) => ({
	...(await importOriginal<typeof import('./api')>()),
	listExamPacks: vi.fn(),
	getExamPack: vi.fn(),
	resolveExamWords: vi.fn()
}));

import type { StudyEventBody } from '#lib/api/types.ts';
import { getStudyData, loadStudyHistory } from '#lib/studycore/data.ts';
import { goto } from '$app/navigation';
import { getExamPack, listExamPacks, resolveExamWords } from './api';
import ExamArea from './ExamArea.svelte';
import type { ExamPackInfo } from './pack';
import { examStorage, type RunningExam } from './running';

const NOW = Date.parse('2026-12-23T09:00:00Z');
let ctx: TestContext = testContext();
let recorded: StudyEventBody[] = [];

const exam = (startedAt: number): RunningExam => ({
	pack: 'ja-exam-n1',
	version: '1',
	level: 'n1',
	scoring: 'jlpt',
	mode: 'part',
	part: 'vocab',
	minutes: 10,
	startedAt,
	items: [
		{
			id: 'n1-context-0001',
			section: 'vocab',
			type: 'context',
			texts: [],
			questions: [
				{
					id: 'n1-context-0001',
					stem: 'まだ（　　）が残る。',
					choices: ['課題', '主題', '議題', '宿題'],
					answer: 0,
					explanation: { en: 'A task.' }
				}
			]
		}
	],
	answers: {},
	flagged: [],
	translated: false,
	instructions: { context: { ja: '選んでください。' } }
});

const KEY = 'qinqin.exam.running.1';
const workspace = { id: 1, language: 'ja', name: 'ja' } as never;

beforeEach(() => {
	vi.useFakeTimers({ toFake: ['Date'] });
	vi.setSystemTime(NOW);
	ctx = testContext();
	recorded = [];
	vi.mocked(loadStudyHistory).mockResolvedValue({ examEvents: [], reviews: [], decks: [], cards: [] } as never);
	vi.mocked(getStudyData).mockResolvedValue({ decks: [], cards: [], known: [] } as never);
	vi.mocked(resolveExamWords).mockImplementation(async (_l, words) => words.map(() => null));
	vi.mocked(listExamPacks).mockResolvedValue([]);
	vi.mocked(getExamPack).mockReset().mockResolvedValue(null);
	vi.mocked(examStorage).mockReturnValue(localStorage);
	vi.spyOn(ctx.session.outbox, 'recordEvent').mockImplementation(async (event) => {
		recorded.push(event);
		return { ...event, seq: 1 } as never;
	});
});

afterEach(() => {
	cleanup();
	localStorage.removeItem(KEY);
	vi.restoreAllMocks();
	vi.useRealTimers();
});

describe('the practice exam area', () => {
	it('opens a kept exam and takes an answer without reloading', async () => {
		localStorage.setItem(KEY, JSON.stringify(exam(NOW - 60_000)));
		render(ExamArea, { props: { workspace, route: { view: 'examRun' } }, context: ctx.context });
		const choice = await screen.findByRole('radio', { name: /課題/ });
		await fireEvent.click(choice);
		await waitFor(() =>
			expect(JSON.parse(localStorage.getItem(KEY) ?? '{}').answers).toEqual({ 'n1-context-0001': 0 })
		);
		expect(vi.mocked(loadStudyHistory)).toHaveBeenCalledTimes(1);
		expect(vi.mocked(listExamPacks)).toHaveBeenCalledTimes(1);
		expect(recorded).toEqual([]);
	});

	it('names the place a paragraph-order question asks for, unless it has a stem', async () => {
		const bank = ['后来，他每天都去跑步。', '小区旁边新开了一个公园。', '半年以后，他瘦了十公斤。'];
		const order: RunningExam = {
			...exam(NOW - 60_000),
			pack: 'zh-exam-hsk5',
			level: 'hsk5',
			scoring: 'hsk',
			mode: 'full',
			part: undefined,
			items: [
				{
					id: 'hsk5-paragraph-order-0001',
					section: 'reading',
					type: 'paragraph-order',
					texts: [],
					bank,
					questions: [
						{ stem: '', answer: 1 },
						{ stem: ' ', answer: 0 },
						{ stem: '最后一段', answer: 2 }
					].map((q, i) => ({
						id: `hsk5-paragraph-order-0001-${i + 1}`,
						...q,
						choices: bank,
						explanation: { en: '' }
					}))
				}
			],
			instructions: { 'paragraph-order': { zh: '排列顺序。' } }
		};
		localStorage.setItem(KEY, JSON.stringify(order));
		render(ExamArea, {
			props: { workspace: { id: 1, language: 'zh', name: 'zh' } as never, route: { view: 'examRun' } },
			context: ctx.context
		});
		expect(await screen.findByText('Place 1 in the text')).toBeTruthy();
		expect(screen.getByText('Place 2 in the text')).toBeTruthy();
		expect(screen.queryByText('Place 3 in the text')).toBeNull();
		expect(screen.getByText('最后一段')).toBeTruthy();
	});

	it('hands in a time-up exam once, as it stands, when the exams open', async () => {
		localStorage.setItem(KEY, JSON.stringify({ ...exam(NOW - 11 * 60_000), answers: { 'n1-context-0001': 2 } }));
		render(ExamArea, { props: { workspace, route: { view: 'exam' } }, context: ctx.context });
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0]).toMatchObject({
			type: 'exam',
			payload: { pack: 'ja-exam-n1', answers: { 'n1-context-0001': 2 }, seconds: 600 }
		});
		expect(localStorage.getItem(KEY)).toBeNull();
		await Promise.resolve();
		expect(recorded).toHaveLength(1);
	});

	it('stays busy until the report opens, so a second press hands nothing in', async () => {
		localStorage.setItem(KEY, JSON.stringify({ ...exam(NOW - 60_000), answers: { 'n1-context-0001': 0 } }));
		let release = (): void => {};
		// A storage that cannot forget: the stored copy alone would not stop a second hand-in, only the busy state.
		vi.mocked(examStorage).mockReturnValue({
			getItem: (k) => localStorage.getItem(k),
			setItem: (k, v) => localStorage.setItem(k, v),
			removeItem: () => {}
		});
		render(ExamArea, { props: { workspace, route: { view: 'examRun' } }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Check answers' }));
		const button = await screen.findByRole('button', { name: 'Hand in' });
		await waitFor(() => expect(vi.mocked(loadStudyHistory)).toHaveBeenCalledTimes(1));
		vi.mocked(loadStudyHistory).mockImplementationOnce(
			() =>
				new Promise(
					(done) => (release = () => done({ examEvents: [], reviews: [], decks: [], cards: [] } as never))
				)
		);
		await fireEvent.click(button);
		await waitFor(() => expect(recorded).toHaveLength(1));
		await fireEvent.click(button);
		release();
		await waitFor(() => expect(vi.mocked(goto)).toHaveBeenCalled());
		await Promise.resolve();
		expect(recorded).toHaveLength(1);
		expect(vi.mocked(goto)).toHaveBeenCalledTimes(1);
	});

	it('keeps a time-up exam once when its workspace reloads while it saves', async () => {
		localStorage.setItem(KEY, JSON.stringify(exam(NOW - 11 * 60_000)));
		let release = (): void => {};
		vi.mocked(ctx.session.outbox.recordEvent).mockImplementation(
			(event) =>
				new Promise((done) => {
					recorded.push(event);
					release = () => done({ ...event, seq: 1 } as never);
				})
		);
		const view = render(ExamArea, { props: { workspace, route: { view: 'examRun' } }, context: ctx.context });
		await waitFor(() => expect(recorded).toHaveLength(1));
		// The same workspace as a new object (a reload of the list): the exam is still stored while it saves.
		await view.rerender({ workspace: { ...(workspace as object) } as never, route: { view: 'examRun' } });
		await waitFor(() => expect(vi.mocked(loadStudyHistory)).toHaveBeenCalledTimes(2));
		expect(await screen.findByRole('radio', { name: /課題/ })).toBeTruthy();
		release();
		await waitFor(() => expect(localStorage.getItem(KEY)).toBeNull());
		// And it is closed on screen too: the reloaded area had read it back from storage.
		await waitFor(() => expect(screen.queryByRole('radio', { name: /課題/ })).toBeNull());
		await Promise.resolve();
		expect(recorded).toHaveLength(1);
	});

	it('sends a hand-in cut off by closing the app again with the same id', async () => {
		localStorage.setItem(KEY, JSON.stringify(exam(NOW - 11 * 60_000)));
		vi.mocked(ctx.session.outbox.recordEvent).mockImplementation((event) => {
			recorded.push(event);
			return new Promise(() => {});
		});
		const first = render(ExamArea, { props: { workspace, route: { view: 'exam' } }, context: ctx.context });
		await waitFor(() => expect(recorded).toHaveLength(1));
		first.unmount();
		render(ExamArea, { props: { workspace, route: { view: 'exam' } }, context: ctx.context });
		await waitFor(() => expect(recorded).toHaveLength(2));
		expect(recorded[1]).toEqual(recorded[0]);
	});

	it('finishes a cut-off hand-in with time left as it was handed in, once the exams open', async () => {
		const handIn = {
			id: '01KQEXAMEVENT0000000000000',
			workspaceId: 1,
			device: 'web',
			ts: new Date(NOW - 30_000).toISOString(),
			type: 'exam',
			payload: { pack: 'ja-exam-n1' }
		};
		localStorage.setItem(KEY, JSON.stringify({ ...exam(NOW - 60_000), handIn }));
		render(ExamArea, { props: { workspace, route: { view: 'exam' } }, context: ctx.context });
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0]).toEqual(handIn);
		await waitFor(() => expect(localStorage.getItem(KEY)).toBeNull());
	});

	it('fetches every listed level once, so the device keeps it for starting offline', async () => {
		const info = (packId: string, level: string): ExamPackInfo => ({
			packId,
			name: packId,
			scoring: 'jlpt',
			version: '1',
			language: 'ja',
			level,
			license: 'CC-BY-4.0',
			attribution: '',
			notice: '',
			minutes: 110,
			shortMinutes: 30,
			types: []
		});
		// The home opens on the easiest level (./level.ts), listed first here so the keeping starts with it.
		vi.mocked(listExamPacks).mockResolvedValue([info('ja-exam-n2', 'n2'), info('ja-exam-n1', 'n1')]);
		const answer = new Map<string, () => void>();
		vi.mocked(getExamPack).mockImplementation(
			(id) =>
				new Promise((done) =>
					// A pack as the server answers it, minus what this test does not read.
					answer.set(id, () => done({ ...info(id, 'n1'), hash: '', items: [] } as never))
				)
		);
		render(ExamArea, { props: { workspace, route: { view: 'exam' } }, context: ctx.context });
		// The home's pack: the screen and the keeping share one fetch.
		await waitFor(() => expect(answer.has('ja-exam-n2')).toBe(true));
		await Promise.resolve();
		expect(vi.mocked(getExamPack)).toHaveBeenCalledTimes(1);
		answer.get('ja-exam-n2')?.();
		await waitFor(() => expect(answer.has('ja-exam-n1')).toBe(true));
		answer.get('ja-exam-n1')?.();
		await Promise.resolve();
		await Promise.resolve();
		expect(vi.mocked(getExamPack).mock.calls.map(([id]) => id)).toEqual(['ja-exam-n2', 'ja-exam-n1']);
	});

	it('keeps the other levels without fetching an unreadable home pack again', async () => {
		const info = (packId: string): ExamPackInfo => ({
			packId,
			name: packId,
			scoring: 'jlpt',
			version: '1',
			language: 'ja',
			level: packId.slice(-2),
			license: 'CC-BY-4.0',
			attribution: '',
			notice: '',
			minutes: 110,
			shortMinutes: 30,
			types: []
		});
		// The home's pack is the easiest level (./level.ts), N3 here.
		vi.mocked(listExamPacks).mockResolvedValue([info('ja-exam-n3'), info('ja-exam-n2'), info('ja-exam-n1')]);
		vi.mocked(getExamPack).mockImplementation(async (id) =>
			id === 'ja-exam-n3' ? null : ({ ...info(id), hash: '', items: [] } as never)
		);
		render(ExamArea, { props: { workspace, route: { view: 'exam' } }, context: ctx.context });
		await waitFor(() => expect(vi.mocked(getExamPack)).toHaveBeenCalledWith('ja-exam-n1'));
		expect(await screen.findByText(/could not be read/)).toBeTruthy();
		await Promise.resolve();
		expect(vi.mocked(getExamPack).mock.calls.filter(([id]) => id === 'ja-exam-n3')).toHaveLength(1);
	});

	// A full exam's event is over the size cap with its explanations, so it is kept without them.
	describe('a report', () => {
		const saved = (explanation: Record<string, string>, extra: Record<string, unknown> = {}) => {
			const { startedAt: _s, flagged: _f, translated: _t, instructions: _i, ...rest } = exam(NOW);
			const items = rest.items.map((it) => ({
				...it,
				questions: it.questions.map((q) => ({ ...q, explanation }))
			}));
			vi.mocked(loadStudyHistory).mockResolvedValue({
				examEvents: [
					{
						id: 'R1',
						ts: new Date(NOW).toISOString(),
						type: 'exam',
						payload: { ...rest, seconds: 60, items, answers: { 'n1-context-0001': 2 }, ...extra }
					}
				],
				reviews: [],
				decks: [],
				cards: []
			} as never);
		};
		const open = async () => {
			render(ExamArea, { props: { workspace, route: { view: 'examReport', id: 'R1' } }, context: ctx.context });
			await fireEvent.click(await screen.findByRole('button', { name: /Question 1/ }));
		};

		it('takes the explanations its event had no room for from the installed pack', async () => {
			saved({});
			vi.mocked(getExamPack).mockResolvedValue({ packId: 'ja-exam-n1', items: exam(NOW).items } as never);
			await open();
			expect(await screen.findByText('A task.')).toBeTruthy();
			expect(vi.mocked(getExamPack)).toHaveBeenCalledExactlyOnceWith('ja-exam-n1');
		});

		it('leaves the words the learner knows out of Words to add and shows a carded word as added', async () => {
			const { startedAt: _s, flagged: _f, translated: _t, instructions: _i, ...rest } = exam(NOW);
			const q = (id: string, form: string) => ({
				id,
				stem: `${form}（\u3000\u3000）`,
				choices: ['a', 'b', 'c', 'd'],
				answer: 0,
				explanation: { en: 'Kept.' },
				tests: { word: { form } }
			});
			const items = ['漢字', '祭り', '暇'].map((form, i) => ({
				...rest.items[0],
				id: `n1-context-000${i + 1}`,
				questions: [q(`n1-context-000${i + 1}`, form)]
			}));
			vi.mocked(loadStudyHistory).mockResolvedValue({
				examEvents: [
					{
						id: 'R1',
						ts: new Date(NOW).toISOString(),
						type: 'exam',
						payload: { ...rest, seconds: 60, items, answers: {} }
					}
				],
				reviews: [],
				decks: [],
				cards: []
			} as never);
			vi.mocked(resolveExamWords).mockResolvedValue([
				{ id: 11, written: '漢字', reading: 'かんじ', gloss: 'kanji' },
				{ id: 12, written: '祭り', reading: 'まつり', gloss: 'festival' },
				{ id: 13, written: '暇', reading: 'ひま', gloss: 'free time' }
			]);
			vi.mocked(getStudyData).mockResolvedValue({
				decks: [],
				cards: [{ id: 'c', kind: 'vocab', entryId: 12 }],
				known: [11]
			} as never);
			ctx.session.workspaces.set({ list: [workspace], current: workspace });
			render(ExamArea, { props: { workspace, route: { view: 'examReport', id: 'R1' } }, context: ctx.context });
			expect(await screen.findByRole('button', { name: /Add 暇/ })).toBeTruthy();
			await waitFor(() => expect(screen.queryByText('漢字')).toBeNull());
			expect((screen.getByRole('button', { name: /祭り/ }) as HTMLButtonElement).disabled).toBe(true);
		});

		it('does not load the pack when the event has its explanations', async () => {
			saved({ en: 'Kept.' });
			await open();
			expect(await screen.findByText('Kept.')).toBeTruthy();
			expect(vi.mocked(getExamPack)).not.toHaveBeenCalled();
		});

		it('scores an N5 part on the one 120-point section, named after the part taken', async () => {
			saved({ en: 'Kept.' }, { pack: 'ja-exam-n5', level: 'n5' });
			render(ExamArea, { props: { workspace, route: { view: 'examReport', id: 'R1' } }, context: ctx.context });
			expect(await screen.findByText('0 of 120')).toBeTruthy();
			expect(screen.getByText('0 of 1 right')).toBeTruthy();
			expect(screen.getByText('Language knowledge')).toBeTruthy();
			expect(screen.queryByText('Language knowledge and reading')).toBeNull();
			expect(screen.queryByText(/of 60/)).toBeNull();
		});

		const twoParts = (level: string, answers: Record<string, number>) =>
			saved(
				{},
				{
					pack: `ja-exam-${level}`,
					level,
					mode: 'full',
					part: undefined,
					answers,
					items: [
						...exam(NOW).items.map((it) => ({
							...it,
							questions: it.questions.map((q) => ({ ...q, explanation: { en: 'Kept.' } }))
						})),
						{
							id: 'r-1',
							section: 'reading',
							type: 'short-text',
							texts: [{ text: '本文。' }],
							questions: [
								{
									id: 'r-1',
									stem: '問い',
									choices: ['a', 'b', 'c', 'd'],
									answer: 1,
									explanation: { en: 'R.' }
								}
							]
						}
					]
				}
			);
		const openReport = () =>
			render(ExamArea, { props: { workspace, route: { view: 'examReport', id: 'R1' } }, context: ctx.context });

		it('scores N4 with both parts as one section, without the minimum per part', async () => {
			// knowledge right, reading wrong: 1 of 2 → 60 of 120, the N4 pass mark; reading alone would be under 19
			twoParts('n4', { 'n1-context-0001': 0, 'r-1': 0 });
			openReport();
			expect(await screen.findByText('Language knowledge and reading')).toBeTruthy();
			expect(screen.getByText('60 of 120')).toBeTruthy();
			expect(screen.getByText(/scaled to the language knowledge and reading section/)).toBeTruthy();
			expect(screen.queryByText(/under its minimum/)).toBeNull();
			expect(screen.queryByText(/of 60$/)).toBeNull();
		});

		it('names an N4 reading-only exam after its part', async () => {
			saved(
				{},
				{
					pack: 'ja-exam-n4',
					level: 'n4',
					part: 'reading',
					answers: { 'r-1': 1 },
					items: [
						{
							id: 'r-1',
							section: 'reading',
							type: 'short-text',
							texts: [{ text: '本文。' }],
							questions: [
								{
									id: 'r-1',
									stem: '問い',
									choices: ['a', 'b', 'c', 'd'],
									answer: 1,
									explanation: { en: 'R.' }
								}
							]
						}
					]
				}
			);
			openReport();
			expect(await screen.findByText('120 of 120')).toBeTruthy();
			expect(screen.getByText('1 of 1 right')).toBeTruthy();
			expect(screen.queryByText('Language knowledge and reading')).toBeNull();
			expect(screen.queryByText('Language knowledge')).toBeNull();
		});

		it("shows an N2 exam against N2's pass mark", async () => {
			twoParts('n2', { 'n1-context-0001': 0, 'r-1': 1 });
			openReport();
			expect(await screen.findByText(/Pass mark about 60 ·/)).toBeTruthy();
			expect(screen.getAllByText('60 of 60')).toHaveLength(2);
		});

		it('still opens when the pack cannot be loaded', async () => {
			saved({});
			vi.mocked(getExamPack).mockRejectedValue(new Error('offline'));
			await open();
			expect(await screen.findByText('課題')).toBeTruthy();
		});
	});
});
