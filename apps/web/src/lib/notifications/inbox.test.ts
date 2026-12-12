import { describe, expect, it, vi } from 'vitest';
import { InboxState } from './inbox.svelte.ts';

describe('InboxState', () => {
	it('loads on start, again when the tab is visible, keeps the count on failure', async () => {
		const listeners: (() => void)[] = [];
		const doc = {
			visibilityState: 'visible' as DocumentVisibilityState,
			addEventListener: (_: string, f: () => void) => listeners.push(f),
			removeEventListener: vi.fn()
		};
		const api = vi
			.fn()
			.mockResolvedValueOnce({ unread: 3 })
			.mockRejectedValueOnce(new Error('offline'))
			.mockResolvedValueOnce({ unread: 'x' });
		const inbox = new InboxState({ api: api as never, alive: () => true, document: doc as never });
		await inbox.refresh();
		expect(api).not.toHaveBeenCalled();
		inbox.start();
		await vi.waitFor(() => expect(inbox.unread).toBe(3));
		listeners[0]();
		await vi.waitFor(() => expect(api).toHaveBeenCalledTimes(2));
		expect(inbox.unread).toBe(3);
		await inbox.refresh();
		expect(inbox.unread).toBe(0);
		inbox.set(5);
		expect(inbox.unread).toBe(5);
		inbox.dispose();
		expect(doc.removeEventListener).toHaveBeenCalled();
	});
});
