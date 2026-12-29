import { testContext, updateWorkspaces, type TestContext } from '#lib/testing/context.ts';
import type { Workspace } from '#lib/api/types.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('#lib/api/client.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/client.ts')>()),
	api: vi.fn()
}));

import { api } from '#lib/api/client.ts';
import type { FeatureSwitch } from '#lib/features/switches.svelte.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import FeatureSettings from './FeatureSettings.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

let server: FeatureSwitch[];

beforeEach(() => {
	server = [
		{ id: 'flashcards', enabled: true },
		{ id: 'reader', enabled: false },
		{ id: 'journal', enabled: true },
		{ id: 'grammar', enabled: false }
	];
	ctx.session.features.set({ list: structuredClone(server), status: 'ready' });
	vi.mocked(api).mockImplementation((async (url: string, init?: { method?: string; body?: { enabled: boolean } }) => {
		if (url === '/api/features') return structuredClone(server);
		const m = /^\/api\/features\/([^/]+)$/.exec(url);
		if (m && init?.method === 'PUT') {
			const row = server.find((s) => s.id === decodeURIComponent(m[1]))!;
			row.enabled = init.body!.enabled;
			return { ...row };
		}
		throw new Error(`unexpected ${url}`);
	}) as never);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	ctx.session.features.set({ list: [], status: 'idle' });
});

describe('Settings -> Features', () => {
	it('lists the core features with the user switch, Stats included (#295)', () => {
		render(FeatureSettings, { context: ctx.context });
		const checked = (name: RegExp) => (screen.getByRole('checkbox', { name }) as HTMLInputElement).checked;
		expect(checked(/Decks/)).toBe(true);
		expect(checked(/Reader/)).toBe(false);
		expect(checked(/Journal/)).toBe(true);
		expect(checked(/Grammar/)).toBe(false);
		expect(checked(/Stats/)).toBe(true);
		// The AI and Community switches come last: no pages of their own, switched here like one.
		const rows = [...document.querySelectorAll('.features li')];
		expect(rows.at(-2)?.textContent).toMatch(/AI features/);
		expect(rows.at(-1)?.textContent).toMatch(/Community/);
		expect(checked(/AI features/)).toBe(true);
		expect(checked(/Community/)).toBe(true);
	});

	it('a switch PUTs {enabled} for the feature and refreshes the shared switches', async () => {
		render(FeatureSettings, { context: ctx.context });
		await fireEvent.click(screen.getByRole('checkbox', { name: /Reader/ }));
		await waitFor(() => expect($state()).toEqual(true));
		expect(vi.mocked(api)).toHaveBeenCalledWith('/api/features/reader', {
			method: 'PUT',
			body: { enabled: true }
		});
		expect(await screen.findByText('Saved')).toBeTruthy();
	});

	it('leaves the screen title to the settings back bar, like every other settings screen', () => {
		render(FeatureSettings, { context: ctx.context });
		expect(screen.queryByRole('heading', { name: 'Features' })).toBeNull();
	});

	it('says what switching off does: hidden for you, nothing deleted', () => {
		render(FeatureSettings, { context: ctx.context });
		expect(screen.getByText(/nothing is deleted/i)).toBeTruthy();
	});

	it('the switches are hairline rows and the view has no primary action (#106)', () => {
		render(FeatureSettings, { context: ctx.context });
		// The eight core features, then the AI switch.
		expect(document.querySelectorAll('.features li').length).toBe(10);
		expect(primaryActions(document.body)).toHaveLength(0);
	});

	it('a failed save puts the switch back and says so', async () => {
		vi.mocked(api).mockRejectedValueOnce(new Error('offline'));
		render(FeatureSettings, { context: ctx.context });
		const decks = screen.getByRole('checkbox', { name: /Decks/ }) as HTMLInputElement;
		await fireEvent.click(decks);
		// The thrown text is never shown (#168): the screen's own sentence is.
		expect((await screen.findByRole('alert')).textContent).toContain('Could not save the switch.');
		expect(decks.checked).toBe(true);
	});
});

describe('Settings -> Features in a workspace', () => {
	let ws: Workspace;
	beforeEach(() => {
		ws = { id: 7, language: 'zh', name: '', settings: { features: { journal: false } }, updatedAt: '' };
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
		vi.mocked(api).mockImplementation((async (url: string, init?: { method?: string; body?: unknown }) => {
			if (url === '/api/workspaces/7' && init?.method === 'PUT') {
				const patch = (init.body as { settings: { features: Record<string, boolean | null> } }).settings
					.features;
				const features = { ...(ws.settings.features as Record<string, boolean>) };
				for (const [id, on] of Object.entries(patch)) {
					if (on === null) delete features[id];
					else features[id] = on;
				}
				ws = { ...ws, settings: { features } };
				return ws;
			}
			if (url === '/api/workspaces') return [ws];
			throw new Error(`unexpected ${url}`);
		}) as never);
	});

	it("shows the workspace's switches by default and marks its own", () => {
		render(FeatureSettings, { context: ctx.context });
		const journal = screen.getByRole('checkbox', { name: /Journal/ }) as HTMLInputElement;
		expect(journal.checked).toBe(false);
		expect(screen.getAllByText('Only in this workspace')).toHaveLength(1);
		expect(ctx.session.features.list.find((s) => s.id === 'journal')?.enabled).toBe(false);
		expect(ctx.session.features.account.find((s) => s.id === 'journal')?.enabled).toBe(true);
	});

	it('a switch in the workspace writes the workspace setting, not the account', async () => {
		render(FeatureSettings, { context: ctx.context });
		await fireEvent.click(screen.getByRole('checkbox', { name: /Decks/ }));
		await screen.findByText('Saved');
		expect(vi.mocked(api)).toHaveBeenCalledWith('/api/workspaces/7', {
			method: 'PUT',
			body: { settings: { features: { flashcards: false } } }
		});
		expect(ctx.session.features.list.find((s) => s.id === 'flashcards')?.enabled).toBe(false);
	});

	it("back to the account's value removes the workspace's own switch", async () => {
		render(FeatureSettings, { context: ctx.context });
		await fireEvent.click(screen.getByRole('checkbox', { name: /Journal/ }));
		await screen.findByText('Saved');
		expect(vi.mocked(api)).toHaveBeenCalledWith('/api/workspaces/7', {
			method: 'PUT',
			body: { settings: { features: { journal: null } } }
		});
		expect(screen.queryByText('Only in this workspace')).toBeNull();
	});

	it("marks a stored switch even when it matches the account's, and describes the checkbox with it", () => {
		ws = { ...ws, settings: { features: { journal: false, reader: false } } };
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
		render(FeatureSettings, { context: ctx.context });
		expect(screen.getAllByText('Only in this workspace')).toHaveLength(2);
		const reader = screen.getByRole('checkbox', { name: /Reader/ });
		expect(reader.getAttribute('aria-describedby')).toBe('feature-own-reader');
		expect(screen.getByRole('checkbox', { name: /Decks/ }).getAttribute('aria-describedby')).toBeNull();
	});

	it('another workspace clears what was said about the last one', async () => {
		render(FeatureSettings, { context: ctx.context });
		await fireEvent.click(screen.getByRole('checkbox', { name: /Decks/ }));
		await screen.findByText('Saved');
		const other: Workspace = { id: 8, language: 'ja', name: '', settings: {}, updatedAt: '' };
		updateWorkspaces(ctx.session.workspaces, (st) => ({ list: [...st.list, other], current: other }));
		await waitFor(() => expect(screen.queryByText('Saved')).toBeNull());
	});

	it('a save that fails after another workspace was chosen says nothing there and shows its switch', async () => {
		let reject: (e: Error) => void = () => {};
		vi.mocked(api).mockImplementationOnce((() => new Promise((_, r) => (reject = r))) as never);
		render(FeatureSettings, { context: ctx.context });
		const journal = screen.getByRole('checkbox', { name: /Journal/ }) as HTMLInputElement;
		await fireEvent.click(journal);
		const other: Workspace = { id: 8, language: 'ja', name: '', settings: {}, updatedAt: '' };
		updateWorkspaces(ctx.session.workspaces, (st) => ({ list: [...st.list, other], current: other }));
		reject(new Error('offline'));
		await waitFor(() =>
			expect((screen.getByRole('checkbox', { name: /Journal/ }) as HTMLInputElement).disabled).toBe(false)
		);
		expect(screen.queryByRole('alert')).toBeNull();
		expect((screen.getByRole('checkbox', { name: /Journal/ }) as HTMLInputElement).checked).toBe(true);
	});

	it('a save answered after the scope changed says nothing under the other scope', async () => {
		let resolve: (v: unknown) => void = () => {};
		vi.mocked(api).mockImplementationOnce((() => new Promise((r) => (resolve = r))) as never);
		render(FeatureSettings, { context: ctx.context });
		await fireEvent.click(screen.getByRole('checkbox', { name: /Decks/ }));
		await fireEvent.click(screen.getByRole('radio', { name: 'All workspaces' }));
		resolve({ ...ws, settings: { features: { journal: false, flashcards: false } } });
		await waitFor(() =>
			expect((screen.getByRole('checkbox', { name: /Decks/ }) as HTMLInputElement).disabled).toBe(false)
		);
		expect(screen.queryByText('Saved')).toBeNull();
	});

	it('All workspaces switches the account', async () => {
		render(FeatureSettings, { context: ctx.context });
		await fireEvent.click(screen.getByRole('radio', { name: 'All workspaces' }));
		const journal = screen.getByRole('checkbox', { name: /Journal/ }) as HTMLInputElement;
		expect(journal.checked).toBe(true);
		expect(screen.queryByText('Only in this workspace')).toBeNull();
	});
});

function $state(): boolean | undefined {
	return ctx.session.features.list.find((p) => p.id === 'reader')?.enabled;
}
