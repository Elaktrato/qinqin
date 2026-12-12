import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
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
vi.mock('#lib/api/groups.ts', () => ({ getGroup: vi.fn(async () => ({ group: { id: 3, name: 'Class 3B' } })) }));
import ClassProgress from './ClassProgress.svelte';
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
const lesson: Assignment = {
	...deck,
	id: 6,
	kind: 'grammarLesson',
	target: 'zh-grammar:le-change',
	title: '了',
	note: '',
	dueDate: null,
	done: 'auto'
};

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

describe('GroupAssignments (#187; #364 GroupPage "Now")', () => {
	it('lets a student open and mark a deck, and shows an automatic done', async () => {
		vi.mocked(api.groupAssignments).mockResolvedValue([deck, lesson]);
		vi.mocked(api.markAssignment).mockResolvedValue({ ...deck, done: 'marked' });
		render(GroupAssignments, { props: { groupId: 3 }, context: ctx.context });
		const link = await screen.findByRole('link', { name: /Animals/ });
		expect(link.getAttribute('href')).toBe('/flashcards/shared/12');
		expect(link.textContent).toContain('Ten a day');
		expect(screen.getByText('Done')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Mark Animals done' }));
		await waitFor(() => expect(api.markAssignment).toHaveBeenCalledWith(3, 5, true));
		expect(await screen.findByRole('button', { name: 'Mark Animals not done' })).toBeTruthy();
		expect(api.assignmentProgress).not.toHaveBeenCalled();
	});

	it('shows nothing while nothing is assigned', async () => {
		vi.mocked(api.groupAssignments).mockResolvedValue([]);
		const { container } = render(GroupAssignments, { props: { groupId: 3 }, context: ctx.context });
		await waitFor(() => expect(api.groupAssignments).toHaveBeenCalled());
		expect(container.textContent?.trim()).toBe('');
	});
});

describe('ClassProgress (#364 ClassProgress and AssignForm boards)', () => {
	it('shows who is done with the chosen assignment, assigns in a sheet and deletes after confirming', async () => {
		vi.mocked(api.groupAssignments).mockResolvedValue([{ ...deck, doneCount: 1, studentCount: 2 }]);
		vi.mocked(api.createAssignment).mockResolvedValue(deck);
		vi.mocked(api.deleteAssignment).mockResolvedValue();
		render(ClassProgress, { props: { groupId: 3 }, context: ctx.context });
		expect(await screen.findByText('1 of 2 students done')).toBeTruthy();
		expect(screen.getByRole('heading', { level: 1, name: 'Class 3B · progress' })).toBeTruthy();
		expect(screen.getByText('ann').closest('.row')?.textContent).toContain('Done');
		expect(screen.getByText('ben').closest('.row')?.textContent).toContain('Not yet');
		await fireEvent.click(screen.getByRole('button', { name: 'Assign something new' }));
		await waitFor(() => expect(loadTargets).toHaveBeenCalledWith('deck', 3, 'en'));
		await fireEvent.click(await screen.findByRole('radio', { name: 'Animals' }));
		await fireEvent.click(screen.getByRole('radio', { name: 'Pick a date' }));
		await fireEvent.input(screen.getByLabelText('Due date (optional)'), { target: { value: '2099-02-01' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Assign' }));
		await waitFor(() =>
			expect(api.createAssignment).toHaveBeenCalledWith(3, {
				kind: 'deck',
				target: '12',
				note: '',
				dueDate: '2099-02-01'
			})
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Delete' }));
		const sheet = await screen.findByRole('dialog', { name: 'Stop assigning Animals?' });
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Delete' }));
		await waitFor(() => expect(api.deleteAssignment).toHaveBeenCalledWith(3, 5));
	});

	it('says what to do when there is nothing to assign', async () => {
		vi.mocked(api.groupAssignments).mockResolvedValue([]);
		vi.mocked(loadTargets).mockResolvedValue([{ label: '', options: [] }]);
		render(ClassProgress, { props: { groupId: 3 }, context: ctx.context });
		expect(await screen.findByText('Nothing is assigned yet.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Assign something new' }));
		expect(await screen.findByText(/No shared deck for this group yet/)).toBeTruthy();
	});
});
