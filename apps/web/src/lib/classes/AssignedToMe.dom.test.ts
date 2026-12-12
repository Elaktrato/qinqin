import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/classes.ts', () => ({ myAssignments: vi.fn(), markAssignment: vi.fn() }));

import * as api from '#lib/api/classes.ts';
import type { Assignment } from '#lib/api/classes.ts';
import AssignedToMe from './AssignedToMe.svelte';

let ctx: TestContext = testContext();
const base: Assignment = {
	id: 1,
	groupId: 3,
	groupName: 'Class 3B',
	kind: 'text',
	target: '7',
	title: 'The Fox',
	titles: null,
	available: true,
	note: '',
	dueDate: '2000-01-01',
	createdAt: 't',
	done: null
};

beforeEach(() => (ctx = testContext()));
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('Assigned to me (#187; #364 Assigned board)', () => {
	it('lists what is to do (overdue first) and what is done, each with its group, and marks one done', async () => {
		vi.mocked(api.myAssignments).mockResolvedValue([
			base,
			{
				...base,
				id: 2,
				kind: 'courseUnit',
				target: 'zh-course-mini/hello',
				title: 'Hello',
				titles: { en: 'Hello' },
				dueDate: null,
				done: 'auto'
			},
			{ ...base, id: 3, available: false, title: '', dueDate: null }
		]);
		vi.mocked(api.markAssignment).mockResolvedValue({ ...base, done: 'marked' });
		render(AssignedToMe, { context: ctx.context });
		const fox = await screen.findByRole('link', { name: /The Fox/ });
		expect(fox.getAttribute('href')).toBe('/reader');
		expect(fox.textContent).toContain('Class 3B');
		expect(fox.textContent).toContain('Overdue');
		expect(screen.getByRole('link', { name: /Hello/ }).getAttribute('href')).toBe('/courses/zh-course-mini');
		expect(screen.getByRole('heading', { name: 'To do' })).toBeTruthy();
		expect(screen.getByRole('heading', { name: 'Done' })).toBeTruthy();
		expect(screen.getByText('No longer available')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Mark The Fox done' }));
		await waitFor(() => expect(api.markAssignment).toHaveBeenCalledWith(3, 1, true));
		expect(await screen.findByText('The Fox is marked done.')).toBeTruthy();
	});

	it('says when nothing is assigned', async () => {
		vi.mocked(api.myAssignments).mockResolvedValue([]);
		render(AssignedToMe, { context: ctx.context });
		expect(await screen.findByText('Nothing is assigned to you.')).toBeTruthy();
	});
});
