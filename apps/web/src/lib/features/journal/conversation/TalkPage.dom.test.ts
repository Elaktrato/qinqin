import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/navigation', () => ({ goto: vi.fn(async () => {}) }));
vi.mock('./conversations', async (importOriginal) => ({
	...(await importOriginal<typeof import('./conversations')>()),
	listConversations: vi.fn(),
	startConversation: vi.fn()
}));
vi.mock('../IdeasPanel.svelte', async () => ({ default: (await import('./EmptyStub.test.svelte')).default }));

import { goto } from '$app/navigation';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import { listConversations, startConversation } from './conversations';
import TalkPage from './TalkPage.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

const gate = { enabled: true, hint: null, settingsLink: false };

describe('TalkPage', () => {
	it('starts a conversation with a topic and the level of the latest one', async () => {
		vi.mocked(listConversations).mockResolvedValue([
			{
				id: 'c1',
				topic: '周末',
				level: 'intermediate',
				messageCount: 3,
				createdAt: '',
				updatedAt: '2026-11-24T08:00:00Z'
			}
		]);
		vi.mocked(startConversation).mockResolvedValue({
			id: 'c2',
			topic: '学校',
			level: 'intermediate',
			createdAt: '',
			updatedAt: '',
			messages: []
		});
		render(TalkPage, { props: { workspaceId: 3, gate, studyLang: 'zh-Hans' }, context: ctx.context });
		const open = await screen.findByRole('link', { name: /周末/ });
		expect(open.getAttribute('href')).toBe('/journal/talk/c1');
		expect(open.textContent).toContain('3 messages');
		await waitFor(() =>
			expect(screen.getByRole('radio', { name: 'Intermediate' }).getAttribute('aria-checked')).toBe('true')
		);
		expect(screen.getByText(/last 12 messages/)).toBeTruthy();
		await fireEvent.input(screen.getByRole('textbox', { name: 'Topic (optional)' }), {
			target: { value: ' 学校 ' }
		});
		const start = screen.getByRole('button', { name: 'Start' });
		expect(primaryActions(document.body)).toEqual([start]);
		await fireEvent.click(start);
		expect(startConversation).toHaveBeenCalledWith(3, '学校', 'intermediate');
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/journal/talk/c2'));
	});

	it('without AI (gate off) lists the conversations started before, with no start form', async () => {
		vi.mocked(listConversations).mockResolvedValue([
			{
				id: 'c1',
				topic: '周末',
				level: 'beginner',
				messageCount: 3,
				createdAt: '',
				updatedAt: '2026-11-24T08:00:00Z'
			}
		]);
		render(TalkPage, {
			props: { workspaceId: 3, gate: { ...gate, enabled: false, off: true }, studyLang: 'zh-Hans' },
			context: ctx.context
		});
		expect((await screen.findByRole('link', { name: /周末/ })).getAttribute('href')).toBe('/journal/talk/c1');
		expect(screen.queryByRole('form')).toBeNull();
		expect(screen.queryByRole('textbox')).toBeNull();
		expect(screen.queryByRole('button', { name: 'Start' })).toBeNull();
		expect(screen.queryByRole('radio')).toBeNull();
	});

	it('keeps a level the learner picked before the list loaded', async () => {
		let resolve!: (l: never[]) => void;
		vi.mocked(listConversations).mockImplementation(() => new Promise((r) => (resolve = r as never)));
		render(TalkPage, { props: { workspaceId: 3, gate, studyLang: 'zh-Hans' }, context: ctx.context });
		await fireEvent.click(screen.getByRole('radio', { name: 'Advanced' }));
		resolve([
			{ id: 'c1', topic: '', level: 'elementary', messageCount: 1, createdAt: '', updatedAt: '2026-11-24' }
		] as never);
		await screen.findByRole('link', { name: /without a topic/ });
		expect(screen.getByRole('radio', { name: 'Advanced' }).getAttribute('aria-checked')).toBe('true');
	});

	it('shows a refused start by its error code', async () => {
		vi.mocked(listConversations).mockResolvedValue([]);
		const { ApiError } = await import('#lib/api/client.ts');
		vi.mocked(startConversation).mockRejectedValue(
			new ApiError(409, JSON.stringify({ error: 'conversation_limit', message: 'x' }))
		);
		render(TalkPage, { props: { workspaceId: 3, gate, studyLang: 'zh-Hans' }, context: ctx.context });
		expect(await screen.findByText('No open conversations.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Start' }));
		expect((await screen.findByRole('alert')).textContent).toContain('You have 20 open conversations.');
	});
});
