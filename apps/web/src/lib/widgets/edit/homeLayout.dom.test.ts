// Home's layout and the heatmap's layout as edit mode saves them (#493; the queue rules from Settings → Home, #100).
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { heldLayout, heldOptions } from '../homeData';
import { HeatmapChoice, HomeLayout } from './homeLayout.svelte.ts';
import type { HeatmapLayout } from '../options';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext({ user: { id: 1 } } as never);
});

function deferred() {
	let resolve!: () => void;
	let reject!: (err: Error) => void;
	const promise = new Promise<void>((res, rej) => {
		resolve = res;
		reject = rej;
	});
	return { promise, resolve, reject };
}

describe('HomeLayout', () => {
	it('a change shows at once, saves, and is held for the session (#290)', async () => {
		const save = vi.fn(async () => {});
		const layout = new HomeLayout(ctx.session, null, save);
		layout.set(['b', 'a']);
		expect(layout.stored).toEqual(['b', 'a']);
		await vi.waitFor(() => expect(layout.saveStatus).toBe('saved'));
		expect(save).toHaveBeenCalledWith(['b', 'a']);
		expect(heldLayout(ctx.session)?.ids).toEqual(['b', 'a']);
	});

	it('one save at a time, and the newest layout is the last one sent', async () => {
		const first = deferred();
		const save = vi.fn<(ids: readonly string[]) => Promise<void>>().mockReturnValueOnce(first.promise).mockResolvedValue(undefined);
		const layout = new HomeLayout(ctx.session, ['a', 'b', 'c'], save);
		layout.set(['b', 'a', 'c']);
		layout.set(['b', 'c', 'a']);
		layout.set(['c', 'b', 'a']);
		expect(save).toHaveBeenCalledTimes(1);
		first.resolve();
		await vi.waitFor(() => expect(layout.saveStatus).toBe('saved'));
		expect(save).toHaveBeenCalledTimes(2);
		expect(save).toHaveBeenLastCalledWith(['c', 'b', 'a']);
	});

	it('a read that lands after a change is ignored; before one it shows', () => {
		const layout = new HomeLayout(ctx.session, null, vi.fn(async () => {}));
		layout.loaded(['x']);
		expect(layout.stored).toEqual(['x']);
		layout.set(['y']);
		layout.loaded(['x']);
		expect(layout.stored).toEqual(['y']);
	});

	it('a failed save keeps the change and says why; Discard goes back to what was confirmed', async () => {
		const layout = new HomeLayout(ctx.session, ['a', 'b'], vi.fn(async () => Promise.reject(new Error('offline'))));
		layout.set(['b']);
		await vi.waitFor(() => expect(layout.saveStatus).toBe('error'));
		expect(layout.stored).toEqual(['b']);
		expect(layout.saveError).not.toBe('');
		layout.discard();
		expect(layout.stored).toEqual(['a', 'b']);
		expect(layout.saveStatus).toBe('idle');
	});
});

describe('HeatmapChoice', () => {
	it('saves the choice and holds it for the heatmap on Home', async () => {
		const choice = new HeatmapChoice(ctx.session, 'garden', vi.fn(async () => {}));
		expect(await choice.choose('month')).toBe(true);
		expect(choice.saved).toBe('month');
		expect(heldOptions(ctx.session)?.heatmapLayout).toBe('month');
	});

	it('a failed save goes back to the confirmed layout and says why', async () => {
		const choice = new HeatmapChoice(ctx.session, 'garden', vi.fn(async () => Promise.reject(new Error('offline'))));
		expect(await choice.choose('week')).toBe(false);
		expect(choice.value).toBe('garden');
		expect(choice.error).toMatch(/Could not save the heatmap layout/);
	});

	it('one save at a time, newest wins; a failed earlier save never resets the choice (#100 review)', async () => {
		const first = deferred();
		const save = vi.fn<(layout: HeatmapLayout) => Promise<void>>().mockReturnValueOnce(first.promise).mockResolvedValue(undefined);
		const choice = new HeatmapChoice(ctx.session, 'garden', save);
		const done = choice.choose('month');
		void choice.choose('week');
		first.reject(new Error('offline'));
		expect(await done).toBe(true);
		expect(save).toHaveBeenLastCalledWith('week');
		expect(choice.value).toBe('week');
		expect(choice.saved).toBe('week');
		expect(choice.error).toBe('');
	});
});
