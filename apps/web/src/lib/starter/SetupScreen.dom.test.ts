// Setup's three steps on screen (#368): each Continue writes what the starter flow writes, through the injected
// writers, and moves the address on.
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const { goto } = vi.hoisted(() => ({ goto: vi.fn(async () => undefined) }));
vi.mock('$app/navigation', () => ({ goto }));
vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('#lib/api/languages.ts', () => ({
	listLanguages: vi.fn(async () => [
		{ code: 'zh', name: 'Chinese', installed: true },
		{ code: 'ja', name: 'Japanese', installed: true }
	])
}));

vi.mock('#lib/api/adminSetup.ts', () => ({ getServerLanguages: vi.fn(), installServerLanguages: vi.fn() }));
vi.mock('#lib/i18n/reloadPage.ts', () => ({ reloadPage: vi.fn() }));

import { getServerLanguages } from '#lib/api/adminSetup.ts';
import { listLanguages } from '#lib/api/languages.ts';
import { setUrl } from '#lib/testing/appState.svelte.ts';
import { setAi, testContext, updateWorkspaces, type TestContext } from '#lib/testing/context.ts';
import type { Workspace } from '#lib/api/types.ts';
import SetupScreen from './SetupScreen.svelte';

const ws = (id: number, language: string): Workspace => ({ id, language, name: '' }) as Workspace;

let ctx: TestContext;
let deps: Record<string, ReturnType<typeof vi.fn>>;
beforeEach(() => {
	ctx = testContext();
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [], current: null }));
	ctx.session.features.set({ list: [], status: 'ready' });
	deps = {
		createWorkspace: vi.fn(async (language: string) => {
			const made = ws(language === 'zh' ? 12 : 13, language);
			updateWorkspaces(ctx.session.workspaces, (s) => ({ list: [...s.list, made], current: made }));
			return made;
		}),
		setAppLanguage: vi.fn(async () => true),
		deleteIfEmpty: vi.fn(async (id: number) => {
			updateWorkspaces(ctx.session.workspaces, (s) => ({ ...s, list: s.list.filter((w) => w.id !== id) }));
		}),
		levelsOf: vi.fn(async () => ({
			scheme: { id: 1, name: 'HSK' },
			data: { levels: [1, 2, 3].map((n) => ({ id: n, name: `HSK ${n}`, entryIds: [n * 10, n * 10 + 1] })) }
		})),
		knownIds: vi.fn(async () => new Set([10])),
		setKnown: vi.fn(async () => undefined),
		markStartAsked: vi.fn(async () => undefined),
		saveGoal: vi.fn(async () => undefined),
		remind: vi.fn(async () => undefined),
		saveFeature: vi.fn(async () => undefined),
		saveCardTypes: vi.fn(async () => undefined),
		setDrills: vi.fn(async () => undefined),
		saveAppearance: vi.fn(async () => undefined),
		today: vi.fn(() => '2026-12-05'),
		languageOf: vi.fn((id: number) => ctx.session.workspaces.list.find((w) => w.id === id)?.language ?? null)
	};
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

const show = () => render(SetupScreen, { props: { deps }, context: ctx.context });

describe('Setup on a fresh server', () => {
	const offer = {
		languages: [{ code: 'zh', packs: 2, bytes: 1000 }],
		meanings: [],
		progress: null,
		failed: false
	};

	it('asks its administrator for the server languages first', async () => {
		vi.mocked(getServerLanguages).mockResolvedValue({ ...offer, state: 'waiting' });
		ctx = testContext({ user: { admin: true } });
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [], current: null }));
		setUrl('/setup');
		show();
		expect(await screen.findByRole('heading', { name: 'Languages on this server' })).toBeTruthy();
	});

	it('goes straight to the steps once the server has its languages', async () => {
		vi.mocked(getServerLanguages).mockResolvedValue({ ...offer, state: 'done' });
		ctx = testContext({ user: { admin: true } });
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [], current: null }));
		setUrl('/setup');
		show();
		expect(await screen.findByRole('heading', { name: 'What are you learning?' })).toBeTruthy();
		expect(screen.queryByRole('heading', { name: 'Languages on this server' })).toBeNull();
	});

	it('never asks a learner', async () => {
		setUrl('/setup');
		show();
		expect(await screen.findByRole('heading', { name: 'What are you learning?' })).toBeTruthy();
		expect(getServerLanguages).not.toHaveBeenCalled();
	});
});

describe('Setup', () => {
	it('step 1: one workspace per chosen language, then step 2 with the workspaces in the address', async () => {
		setUrl('/setup');
		show();
		expect(screen.getByRole('heading', { level: 1, name: 'What are you learning?' })).toBeTruthy();
		expect(screen.getByRole('progressbar', { name: 'Setup' }).getAttribute('aria-valuetext')).toBe('Step 1 of 3');
		const go = screen.getByRole('button', { name: 'Continue' }) as HTMLButtonElement;
		expect(go.disabled).toBe(true);
		await fireEvent.click(await screen.findByRole('checkbox', { name: 'Chinese' }));
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Japanese' }));
		await fireEvent.click(go);
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/setup?step=2&ws=12,13', { replace: true }));
		expect(deps.createWorkspace.mock.calls.map((c) => c[0])).toEqual(['zh', 'ja']);
		// The app language was left as it is: nothing written, no reload.
		expect(deps.setAppLanguage).not.toHaveBeenCalled();
	});

	it('step 1: a language without a dictionary is offered only with a workspace of it', async () => {
		// The server always knows Chinese and Japanese (code languages), also where only Malay was installed.
		vi.mocked(listLanguages).mockResolvedValueOnce([
			{ code: 'zh', name: 'Chinese', installed: false },
			{ code: 'ja', name: 'Japanese', installed: false },
			{ code: 'ms', name: 'Malay', installed: true }
		] as never);
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(30, 'ja')], current: null }));
		setUrl('/setup');
		show();
		expect(await screen.findByRole('checkbox', { name: 'Malay' })).toBeTruthy();
		expect(screen.getByRole('checkbox', { name: 'Japanese (no dictionary installed)' })).toBeTruthy();
		expect(screen.queryByRole('checkbox', { name: /Chinese/ })).toBeNull();
	});

	it('step 1: the default workspaces of languages not picked go while they hold nothing', async () => {
		const de = { ...ws(20, 'de'), settings: {} } as Workspace;
		const pt = { ...ws(21, 'pt'), settings: {} } as Workspace;
		const ru = { ...ws(22, 'ru'), settings: {} } as Workspace;
		const zh = { ...ws(12, 'zh'), settings: {} } as Workspace;
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [de, pt, ru, zh], current: de }));
		deps.deleteIfEmpty = vi.fn(async (id: number) => {
			if (id === 21) throw new Error('not_empty');
			updateWorkspaces(ctx.session.workspaces, (s) => ({ ...s, list: s.list.filter((w) => w.id !== id) }));
		});
		setUrl('/setup');
		show();
		await fireEvent.click(await screen.findByRole('checkbox', { name: 'Chinese' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/setup?step=2&ws=12', { replace: true }));
		expect(deps.createWorkspace).not.toHaveBeenCalled();
		// Portuguese holds something: it stays.
		expect(vi.mocked(deps.deleteIfEmpty).mock.calls.map((c) => c[0])).toEqual([20, 21, 22]);
		expect(ctx.session.workspaces.list.map((w) => w.id)).toEqual([21, 12]);
	});

	it('step 1: a new app language is written after the address moved on (the reload lands on step 2)', async () => {
		setUrl('/setup');
		show();
		await fireEvent.click(await screen.findByRole('checkbox', { name: 'Chinese' }));
		await fireEvent.click(screen.getByRole('radio', { name: 'Deutsch' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
		await waitFor(() => expect(deps.setAppLanguage).toHaveBeenCalledWith('de'));
		expect(goto.mock.invocationCallOrder[0]).toBeLessThan(deps.setAppLanguage.mock.invocationCallOrder[0]);
	});

	it('step 2: "I know some already" declares the levels up to the chosen one as known; "Find my level" waits for the end', async () => {
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(12, 'zh'), ws(13, 'ja')], current: ws(12, 'zh') }));
		setUrl('/setup?step=2&ws=12,13');
		show();
		const zh = await screen.findByRole('radiogroup', { name: 'Where you start in Chinese' });
		await fireEvent.click(await within(zh).findByRole('radio', { name: /I know some already/ }));
		const ja = await screen.findByRole('radiogroup', { name: 'Where you start in Japanese' });
		await fireEvent.click(await within(ja).findByRole('radio', { name: /Find my level/ }));
		await fireEvent.click(await screen.findByRole('radio', { name: 'HSK 2' }));
		expect(screen.getByText(/Words up to and including HSK 2 count as known/)).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/setup?step=3&ws=12,13&check=13'));
		// HSK 1 and 2 minus the one already known; one batch with the scheme's scope.
		expect(deps.setKnown).toHaveBeenCalledWith(
			12,
			[11, 20, 21],
			expect.objectContaining({ source: 'range', scope: 'HSK · HSK 2' })
		);
		expect(deps.setKnown).toHaveBeenCalledTimes(1);
	});

	describe('step 2: the language of the meanings', () => {
		// JMdict (English) and a Japanese–Spanish dictionary; the interface is English.
		beforeEach(() => {
			ctx.session.dictionaries.set([
				{ id: 1, language: 'ja', glossLanguage: 'en' },
				{ id: 2, language: 'ja', glossLanguage: 'es' }
			]);
			deps.setDictionaryOrder = vi.fn(async () => undefined);
		});
		const meanings = () =>
			screen.queryByRole('radiogroup', { name: 'The language of the meanings of Japanese words' });

		it('default kept: asked, nothing written (the order keeps following the interface language)', async () => {
			updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(13, 'ja')], current: ws(13, 'ja') }));
			setUrl('/setup?step=2&ws=13');
			show();
			await waitFor(() => expect(meanings()).toBeTruthy());
			await fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
			await waitFor(() => expect(goto).toHaveBeenCalledWith('/setup?step=3&ws=13'));
			expect(deps.setDictionaryOrder).not.toHaveBeenCalled();
		});

		it('another language chosen: its dictionaries first, the others after them', async () => {
			updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(13, 'ja')], current: ws(13, 'ja') }));
			setUrl('/setup?step=2&ws=13');
			show();
			await waitFor(() => expect(meanings()).toBeTruthy());
			await fireEvent.click(within(meanings()!).getByRole('radio', { name: /Spanish/ }));
			await fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
			await waitFor(() => expect(deps.setDictionaryOrder).toHaveBeenCalledWith(13, [2, 1]));
		});

		it('after going back (the same mount), a workspace whose order Setup wrote is asked again, the choice kept in its state', async () => {
			updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(13, 'ja')], current: ws(13, 'ja') }));
			// The write lands in the workspace's settings, as the real one does.
			deps.setDictionaryOrder = vi.fn(async (id: number, order: number[]) => {
				const stored = { ...ws(id, 'ja'), settings: { dictionaryOrder: order } } as Workspace;
				updateWorkspaces(ctx.session.workspaces, () => ({ list: [stored], current: stored }));
			});
			setUrl('/setup?step=2&ws=13');
			show();
			await waitFor(() => expect(meanings()).toBeTruthy());
			await fireEvent.click(within(meanings()!).getByRole('radio', { name: /Spanish/ }));
			await fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
			await waitFor(() => expect(deps.setDictionaryOrder).toHaveBeenCalledWith(13, [2, 1]));
			setUrl('/setup?step=3&ws=13');
			await screen.findByRole('radio', { name: 'Serious · 40 min' });
			// The stored order changes meanwhile (English first): the screen shows the choice it keeps, not the store's.
			const english = { ...ws(13, 'ja'), settings: { dictionaryOrder: [1, 2] } } as Workspace;
			updateWorkspaces(ctx.session.workspaces, () => ({ list: [english], current: english }));
			// Back.
			setUrl('/setup?step=2&ws=13');
			await waitFor(() => expect(meanings()).toBeTruthy());
			expect(
				within(meanings()!)
					.getByRole('radio', { name: /Spanish/ })
					.getAttribute('aria-checked')
			).toBe('true');
			// English again: the workspace goes back to the order it had (none of its own).
			await fireEvent.click(within(meanings()!).getByRole('radio', { name: /English/ }));
			await fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
			await waitFor(() => expect(deps.setDictionaryOrder).toHaveBeenLastCalledWith(13, []));
		});

		it('a workspace that has a dictionary order is not asked, and its order is not touched', async () => {
			const ordered = { ...ws(13, 'ja'), settings: { dictionaryOrder: [1, 2] } } as Workspace;
			updateWorkspaces(ctx.session.workspaces, () => ({ list: [ordered], current: ordered }));
			setUrl('/setup?step=2&ws=13');
			show();
			await screen.findByRole('radiogroup', { name: 'Where you start in Japanese' });
			expect(meanings()).toBeNull();
			await fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
			await waitFor(() => expect(goto).toHaveBeenCalledWith('/setup?step=3&ws=13'));
			expect(deps.setDictionaryOrder).not.toHaveBeenCalled();
		});
	});

	it('step 3: the daily goal for each new workspace; no reminder outside the Android app', async () => {
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(12, 'zh')], current: ws(12, 'zh') }));
		setUrl('/setup?step=3&ws=12');
		show();
		expect(screen.queryByRole('switch', { name: /Remind me/ })).toBeNull();
		await fireEvent.click(screen.getByRole('radio', { name: 'Serious · 40 min' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Start studying' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/'));
		expect(deps.saveGoal).toHaveBeenCalledWith(12, expect.objectContaining({ version: 1 }));
		const row = deps.saveGoal.mock.calls[0][1];
		expect(JSON.stringify(row)).toContain('"metric":"flashcards:studyTime","target":40');
		expect(deps.remind).not.toHaveBeenCalled();
	});

	it('step 3 (study modes): the default goals (Words, Reading) turn on only their modes; the rest is written off', async () => {
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(12, 'zh')], current: ws(12, 'zh') }));
		setAi(ctx.session, true);
		setUrl('/setup?step=3&ws=12');
		show();
		expect(screen.getByRole('heading', { name: 'How do you want to study?' })).toBeTruthy();
		expect((screen.getByRole('checkbox', { name: /^Learn words/ }) as HTMLInputElement).checked).toBe(true);
		expect((screen.getByRole('checkbox', { name: /^Reading and grammar/ }) as HTMLInputElement).checked).toBe(true);
		expect((screen.getByRole('checkbox', { name: /^Listen and speak/ }) as HTMLInputElement).checked).toBe(false);
		// Every mode is behind "Choose each one".
		expect(screen.queryByRole('switch', { name: /^Reader/ })).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Start studying' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/'));
		// No row means on: only what goes off is written, and Practice stays on (a drill is on).
		expect(deps.saveFeature.mock.calls).toContainEqual(['journal', false]);
		expect(deps.saveFeature.mock.calls.map((c) => c[0])).not.toContain('reader');
		expect(deps.saveFeature.mock.calls.map((c) => c[0])).not.toContain('practice');
		// AI starts on and is shown without "Choose each one"; left on, nothing is written for it.
		expect(screen.getByRole('switch', { name: /^Use AI features/ }).getAttribute('aria-checked')).toBe('true');
		expect(deps.saveFeature.mock.calls.map((c) => c[0])).not.toContain('ai');
		expect(deps.saveCardTypes).toHaveBeenCalledWith(12, ['reverse', 'cloze']);
		expect(deps.setDrills).toHaveBeenCalledWith(12, {
			'tone-pairs': false,
			'measure-words': true,
			'look-alikes': false,
			translation: true,
			'sentence-dictation': false,
			'hear-tones': false,
			'similar-words': true,
			collocations: true
		});
	});

	it('step 3 (study modes): each goal says what it turns on for the languages being set up', async () => {
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(14, 'de')], current: ws(14, 'de') }));
		setUrl('/setup?step=3&ws=14');
		show();
		const words = screen.getByRole('checkbox', { name: /^Learn words/ });
		const listening = screen.getByRole('checkbox', { name: /^Listen and speak/ });
		const text = (el: HTMLElement) => el.closest('label')?.textContent ?? '';
		expect(text(words)).toContain('Der, die or das');
		expect(text(words)).not.toMatch(/Measure words|counters/i);
		expect(text(listening)).not.toMatch(/tone|pitch/i);
	});

	it('step 3 (study modes): "Use AI features" is offered only with an AI key (owner rule)', async () => {
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(12, 'zh')], current: ws(12, 'zh') }));
		setAi(ctx.session, false);
		setUrl('/setup?step=3&ws=12');
		show();
		expect(screen.queryByRole('switch', { name: /^Use AI features/ })).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Start studying' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/'));
		expect(deps.saveFeature.mock.calls.map((c) => c[0])).not.toContain('ai');
	});

	it('step 3 (study modes): "Use AI features" switched off writes the AI switch off', async () => {
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(12, 'zh')], current: ws(12, 'zh') }));
		setAi(ctx.session, true);
		setUrl('/setup?step=3&ws=12');
		show();
		const ai = screen.getByRole('switch', { name: /^Use AI features/ });
		expect(ai.getAttribute('aria-checked')).toBe('true');
		const settled = vi.spyOn(ctx.session.ai, 'whenSettled');
		await fireEvent.click(ai);
		await fireEvent.click(screen.getByRole('button', { name: 'Start studying' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/'));
		expect(deps.saveFeature.mock.calls).toContainEqual(['ai', false]);
		// With the screen's AI switch off the key does not matter: the AI status is not waited for.
		expect(settled).not.toHaveBeenCalled();
	});

	it('step 3 (study modes): the AI translation drill is offered only with an AI key', async () => {
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(12, 'zh')], current: ws(12, 'zh') }));
		setAi(ctx.session, false);
		setUrl('/setup?step=3&ws=12');
		show();
		await fireEvent.click(screen.getByRole('button', { name: 'Choose each one' }));
		expect(screen.getByRole('switch', { name: /^Measure words/ })).toBeTruthy();
		expect(screen.queryByRole('switch', { name: /^Translation/ })).toBeNull();
		setAi(ctx.session, true);
		expect(await screen.findByRole('switch', { name: /^Translation/ })).toBeTruthy();
	});

	it('step 3 (study modes): an area the account switched before keeps its switch', async () => {
		ctx.session.features.set({
			list: [
				{ id: 'journal', enabled: true, updatedAt: '2026-12-01T00:00:00Z' },
				{ id: 'practice', enabled: false, updatedAt: '2026-12-01T00:00:00Z' }
			],
			status: 'ready'
		});
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(12, 'zh')], current: ws(12, 'zh') }));
		setUrl('/setup?step=3&ws=12');
		show();
		await fireEvent.click(screen.getByRole('button', { name: 'Start studying' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/'));
		expect(deps.saveFeature.mock.calls.map((c) => c[0])).not.toContain('journal');
		expect(deps.saveFeature.mock.calls.map((c) => c[0])).not.toContain('practice');
	});

	it('step 3 (study modes) again after going back: the switches it wrote follow the new goals', async () => {
		vi.mocked(deps.saveFeature).mockImplementation(async (id: string, enabled: boolean) => {
			// The store reloads the list after a save: the row now carries a time.
			const list = [
				...ctx.session.features.account.filter((s) => s.id !== id),
				{ id, enabled, updatedAt: 'now' }
			];
			ctx.session.features.set({ list, status: 'ready' });
		});
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(12, 'zh')], current: ws(12, 'zh') }));
		setUrl('/setup?step=3&ws=12');
		show();
		await fireEvent.click(screen.getByRole('button', { name: 'Start studying' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/'));
		expect(deps.saveFeature.mock.calls).toContainEqual(['journal', false]);
		setUrl('/setup?step=3&ws=12');
		await fireEvent.click(await screen.findByRole('checkbox', { name: /^Write/ }));
		await fireEvent.click(screen.getByRole('button', { name: 'Start studying' }));
		await waitFor(() => expect(deps.saveFeature.mock.calls).toContainEqual(['journal', true]));
	});

	it('step 3 (study modes): another goal and a mode switched by hand', async () => {
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(12, 'zh')], current: ws(12, 'zh') }));
		setUrl('/setup?step=3&ws=12');
		show();
		await fireEvent.click(screen.getByRole('checkbox', { name: /^Listen and speak/ }));
		await fireEvent.click(screen.getByRole('button', { name: 'Choose each one' }));
		const reader = screen.getByRole('switch', { name: /^Reader/ });
		expect(reader.getAttribute('aria-checked')).toBe('true');
		await fireEvent.click(reader);
		expect(screen.queryByRole('switch', { name: /^Decks/ })).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Start studying' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/'));
		expect(deps.saveFeature.mock.calls).toContainEqual(['reader', false]);
		expect(deps.saveFeature.mock.calls.map((c) => c[0])).not.toContain('journal');
		expect(deps.saveCardTypes).toHaveBeenCalledWith(12, ['reverse', 'cloze', 'listening', 'dictation', 'speaking']);
		expect(deps.setDrills).toHaveBeenCalledWith(12, expect.objectContaining({ 'tone-pairs': true }));
	});

	it('step 3 (light or dark): the look is saved; Start studying ends on Home (or the placement test)', async () => {
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(12, 'zh')], current: ws(12, 'zh') }));
		setUrl('/setup?step=3&ws=12&check=12');
		show();
		expect(screen.getByRole('heading', { name: 'Pick a look' })).toBeTruthy();
		await fireEvent.click(screen.getByRole('radio', { name: 'Dark' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Start studying' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/settings?tab=known&from=setup#known'));
		expect(deps.saveAppearance).toHaveBeenCalledWith({ mode: 'dark' });
	});

	it('step 3 (light or dark) left as it is writes nothing (the saved mode, themes and accents stay)', async () => {
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(12, 'zh')], current: ws(12, 'zh') }));
		setUrl('/setup?step=3&ws=12');
		show();
		await fireEvent.click(screen.getByRole('button', { name: 'Start studying' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/'));
		expect(deps.saveAppearance).not.toHaveBeenCalled();
	});

	it('step 3 (light or dark) without the changeTheme permission writes no look', async () => {
		ctx.session.permissions.set({ changeTheme: { allowed: false } } as never);
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws(12, 'zh')], current: ws(12, 'zh') }));
		setUrl('/setup?step=3&ws=12');
		show();
		expect(screen.queryByRole('radio', { name: 'Dark' })).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Start studying' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/'));
		expect(deps.saveAppearance).not.toHaveBeenCalled();
	});
});
