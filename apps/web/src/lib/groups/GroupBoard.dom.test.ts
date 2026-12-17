import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../docs/contracts/group-board/api.json';

vi.mock('#lib/api/groupBoard.ts', () => ({
	loadBoard: vi.fn(),
	setOnBoard: vi.fn()
}));

import * as api from '#lib/api/groupBoard.ts';
import type { Board } from '#lib/api/groupBoard.ts';
import GroupBoard from './GroupBoard.svelte';

let ctx: TestContext = testContext();
const on = fixture.board.answer as Board;
const off = fixture.offBoard.answer as Board;

beforeEach(() => {
	ctx = testContext({ user: { id: 7 } });
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('GroupBoard (docs/contracts/group-board/)', () => {
	it('off the board: the count and Join, which loads the board', async () => {
		vi.mocked(api.loadBoard).mockResolvedValueOnce(off).mockResolvedValueOnce(on);
		vi.mocked(api.setOnBoard).mockResolvedValue(true);
		render(GroupBoard, { props: { groupId: 3 }, context: ctx.context });
		expect(await screen.findByText('3 people are on the board.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Join the board' }));
		expect(api.setOnBoard).toHaveBeenCalledWith(3, true);
		expect(await screen.findByText('1. ann')).toBeTruthy();
	});

	it('on the board: ranked by the chosen measure, this week or last, and Leave', async () => {
		vi.mocked(api.loadBoard).mockResolvedValue(on);
		vi.mocked(api.setOnBoard).mockResolvedValue(false);
		render(GroupBoard, { props: { groupId: 3 }, context: ctx.context });
		expect(await screen.findByText('1. ann')).toBeTruthy();
		expect(screen.getByText('1. ben (you)')).toBeTruthy();
		expect(screen.getByText('cat')).toBeTruthy();
		await fireEvent.click(screen.getByRole('radio', { name: 'Minutes' }));
		expect(await screen.findByText('61 minutes')).toBeTruthy();
		expect(screen.getByText('2. ann')).toBeTruthy();
		await fireEvent.click(screen.getByRole('radio', { name: 'Last week' }));
		await waitFor(() => expect(api.loadBoard).toHaveBeenLastCalledWith(3, 'last'));
		await fireEvent.click(screen.getByRole('button', { name: 'Leave the board' }));
		expect(api.setOnBoard).toHaveBeenCalledWith(3, false);
	});
});
