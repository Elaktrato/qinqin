// The practice exam area in the DOM (#659): an exam kept on the device opens on the exam screen and takes answers
// without reloading the area (its load effect depends on the workspace only), and a time-up exam left while away is
// handed in once, as it stands, when the exams open.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));
vi.mock('./api', async (importOriginal) => ({
	...(await importOriginal<typeof import('./api')>()),
	listExamPacks: vi.fn(),
	getExamPack: vi.fn()
}));

import type { StudyEventBody } from '#lib/api/types.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { listExamPacks } from './api';
import ExamArea from './ExamArea.svelte';
import type { RunningExam } from './running';

const NOW = Date.parse('2026-12-23T09:00:00Z');
let ctx: TestContext = testContext();
let recorded: StudyEventBody[] = [];

const exam = (startedAt: number): RunningExam => ({
	pack: 'ja-exam-n1',
	version: '1',
	level: 'n1',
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
	vi.mocked(loadStudyHistory).mockResolvedValue({ examEvents: [] } as never);
	vi.mocked(listExamPacks).mockResolvedValue([]);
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
});
