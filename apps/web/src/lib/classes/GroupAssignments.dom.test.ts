import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/classes.ts', () => ({
	groupAssignments: vi.fn(),
	assignmentProgress: vi.fn(),
	createAssignment: vi.fn(),
	editAssignment: vi.fn(),
	deleteAssignment: vi.fn(),
	markAssignment: vi.fn()
}));
vi.mock('#lib/classes/targets.ts', () => ({ loadTargets: vi.fn() }));

import * as api from '#lib/api/classes.ts';
import type { Assignment } from '#lib/api/classes.ts';
import { loadTargets } from '#lib/classes/targets.ts';
import GroupAssignments from './GroupAssignments.svelte';

let ctx: TestContext = testContext();
const deck: Assignment = {
	id: 5,
	groupId: 3,
	kind: 'deck',
	target: '12',
	title: 'Animals',
	titles: null,
	available: true,
	note: 'Ten a day',
	dueDate: '2099-01-10',
	createdAt: 't',
	done: null
};
const lesson: Assignment = { ...deck, id: 6, kind: 'grammarLesson', target: 'zh-grammar:le-change', title: '了', note: '', dueDate: null, done: 'auto' };

beforeEach(() => {
	ctx = testContext();
	vi.mocked(loadTargets).mockResolvedValue([{ label: '', options: [{ value: '12', label: 'Animals' }] }]);
	vi.mocked(api.assignmentProgress).mockResolvedValue([
		{ id: 2, username: 'ann', done: [5], doneCount: 1 },
		{ id: 3, username: 'ben', done: [], doneCount: 0 }
	]);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('GroupAssignments (#187)', () => {
	it('lets a student open and mark a deck, and shows an automatic done', async () => {
		vi.mocked(api.groupAssignments).mockResolvedValue([deck, lesson]);
		vi.mocked(api.markAssignment).mockResolvedValue({ ...deck, done: 'marked' });
		render(GroupAssignments, { props: { groupId: 3, teacher: false }, context: ctx.context });
		const link = await screen.findByRole('link', { name: 'Animals' });
		expect(link.getAttribute('href')).toBe('/flashcards/shared/12');
		expect(screen.getByText('Ten a day')).toBeTruthy();
		expect(screen.getByText('Done')).toBeTruthy();
		expect(screen.queryByRole('form', { name: 'Assign' })).toBeNull();
		expect(screen.queryByText(/students done/)).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Mark Animals done' }));
		await waitFor(() => expect(api.markAssignment).toHaveBeenCalledWith(3, 5, true));
		expect(await screen.findByRole('button', { name: 'Mark Animals not done' })).toBeTruthy();
		expect(api.assignmentProgress).not.toHaveBeenCalled();
	});

	it('lets a teacher assign, see counts and progress, and delete', async () => {
		vi.mocked(api.groupAssignments).mockResolvedValue([{ ...deck, doneCount: 1, studentCount: 2 }]);
		vi.mocked(api.createAssignment).mockResolvedValue(deck);
		vi.mocked(api.deleteAssignment).mockResolvedValue();
		render(GroupAssignments, { props: { groupId: 3, teacher: true }, context: ctx.context });
		expect(await screen.findByText('1 of 2 students done')).toBeTruthy();
		const progress = await screen.findByTestId('class-progress');
		expect(progress.textContent).toContain('ann');
		expect(progress.textContent).toContain('1 of 1 done');
		await waitFor(() => expect(loadTargets).toHaveBeenCalledWith('deck', 3, 'en'));
		const which = await screen.findByLabelText('Which');
		await fireEvent.change(which, { target: { value: '12' } });
		await fireEvent.input(screen.getByLabelText('Due date (optional)'), { target: { value: '2099-02-01' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Assign' }));
		await waitFor(() => expect(api.createAssignment).toHaveBeenCalledWith(3, { kind: 'deck', target: '12', note: '', dueDate: '2099-02-01' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Delete Animals' }));
		await waitFor(() => expect(api.deleteAssignment).toHaveBeenCalledWith(3, 5));
	});

	it('says what to do when there is nothing to assign', async () => {
		vi.mocked(api.groupAssignments).mockResolvedValue([]);
		vi.mocked(loadTargets).mockResolvedValue([{ label: '', options: [] }]);
		render(GroupAssignments, { props: { groupId: 3, teacher: true }, context: ctx.context });
		expect(await screen.findByText(/No shared deck for this group yet/)).toBeTruthy();
		expect(screen.getByText('Nothing is assigned yet.')).toBeTruthy();
	});
});
