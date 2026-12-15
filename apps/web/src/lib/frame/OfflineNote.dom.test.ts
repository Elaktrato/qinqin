import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import OfflineNote from './OfflineNote.svelte';

let ctx: TestContext;
beforeEach(() => {
	ctx = testContext();
});
afterEach(cleanup);

describe("OfflineNote (the Offline board as the frame's note, #356)", () => {
	it('renders nothing when online and calm (but keeps its live region mounted)', () => {
		const { container } = render(OfflineNote, { context: ctx.context });
		const region = container.querySelector('[data-offline-note]')!;
		expect(region.getAttribute('role')).toBe('status');
		expect(region.textContent?.trim()).toBe('');
	});

	it('says offline with a title and one line of why, in words', () => {
		ctx.app.offline.reportNetworkFailure();
		ctx.app.offline.setQueued(2);
		const { container } = render(OfflineNote, { context: ctx.context });
		const region = container.querySelector('[data-offline-note]')!;
		expect(region.textContent).toContain('You’re offline');
		expect(region.textContent).toContain('2 reviews are saved on this device');
		expect(region.getAttribute('aria-live')).not.toBe('assertive');
	});

	it('names the cards added offline beside the reviews (#455)', () => {
		ctx.app.offline.reportNetworkFailure();
		ctx.app.offline.setQueued(5, { reviews: 3, newCards: 2, changes: 0 });
		const { container } = render(OfflineNote, { context: ctx.context });
		expect(container.querySelector('[data-offline-note]')!.textContent).toContain(
			'3 reviews and 2 new cards waiting to be sent'
		);
	});

	it('updates as the state changes', async () => {
		render(OfflineNote, { context: ctx.context });
		ctx.app.offline.reportNetworkFailure();
		expect(await screen.findByText('Study works with saved cards.')).toBeTruthy();
		ctx.app.offline.reportOnline();
		await Promise.resolve();
		expect(screen.queryByText(/offline/)).toBeNull();
	});
});
