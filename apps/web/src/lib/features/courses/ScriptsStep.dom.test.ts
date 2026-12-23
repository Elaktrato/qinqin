// A course's script lesson: one trainer round in the lesson before Continue; each answer is a `script` event.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import ScriptsStep from './ScriptsStep.svelte';

let ctx: TestContext;
beforeEach(() => {
	ctx = testContext();
	localStorage.clear();
	const ws = { id: 7, language: 'ru', name: '', settings: {}, updatedAt: '' } as never;
	ctx.session.workspaces.set({ list: [ws], current: ws });
	vi.spyOn(ctx.session.events, 'load').mockResolvedValue([] as never);
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
});

describe('the script lesson', () => {
	it('asks a round of the unit’s system before it goes on, recording each answer', async () => {
		const post = vi.spyOn(ctx.session.events, 'post').mockResolvedValue(undefined);
		const ondone = vi.fn();
		const { container } = render(ScriptsStep, { props: { scripts: ['cyrillic'], ondone }, context: ctx.context });
		for (let n = 0; n < 10; n++) {
			expect(screen.queryByRole('button', { name: 'Continue' })).toBeNull();
			const options = await waitFor(() => {
				const list = [...container.querySelectorAll<HTMLButtonElement>('.choice-grid .choice')];
				expect(list.length).toBeGreaterThan(0);
				return list;
			});
			await fireEvent.click(options[0]);
			await fireEvent.click(await screen.findByRole('button', { name: n === 9 ? 'Finish' : 'Next' }));
		}
		await fireEvent.click(await screen.findByRole('button', { name: 'Continue' }));
		expect(ondone).toHaveBeenCalledTimes(1);
		expect(post.mock.calls.flat(2).filter((e) => (e as { type: string }).type === 'script')).toHaveLength(10);
	});

	it('goes on at once when there is no system to practise', async () => {
		const ondone = vi.fn();
		render(ScriptsStep, { props: { scripts: ['nothing'], ondone }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Continue' }));
		expect(ondone).toHaveBeenCalled();
	});
});
