// Home's start offer ("How would you like to start?") and the edit mode (#493): it is part of Home outside the widget
// grid, so edit mode lists it on its own: × takes it off Home (as "Not now" does: the same keys, per workspace on this
// device), Undo or the hidden list brings it back, and a reload keeps the choice.
import type { MockInstance } from 'vitest';
import { EventLog } from '#lib/events/index.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const { goto } = vi.hoisted(() => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('$app/navigation', () => ({ goto }));
vi.mock('#lib/widgets/layout.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/widgets/layout.ts')>()),
	loadLayout: vi.fn(async () => null),
	saveLayout: vi.fn(async () => undefined)
}));
vi.mock('#lib/widgets/registry.ts', () => ({ allWidgets: vi.fn(() => []) }));
vi.mock('#lib/api/account.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/account.ts')>()),
	getAuthOptions: vi.fn(() => Promise.reject(new Error('offline')))
}));
vi.mock('#lib/milestones/loadMilestones.ts', () => ({ loadMilestones: vi.fn(async () => null), markSeen: vi.fn() }));
vi.mock('#lib/api/starter.ts', () => ({ starterSets: vi.fn(), starterSet: vi.fn() }));
vi.mock('#lib/api/schemes.ts', () => ({ getSchemes: vi.fn() }));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn(),
	onStudyChange: vi.fn(() => () => {})
}));
vi.mock('#lib/features/flashcards/decks/starterSet.ts', () => ({
	addStarterSet: vi.fn(),
	starterSetTarget: (s: { language: string; name: string }) => ({ id: `d-starter-${s.language}`, name: s.name })
}));

import { starterSets } from '#lib/api/starter.ts';
import { getSchemes } from '#lib/api/schemes.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { card, history } from '#lib/testing/study.ts';
import { starterDismissKey } from '#lib/starter/offer.ts';
import { dismissKey } from '#lib/placement/offer.ts';
import Page from './+page.svelte';

let onEventLogChange!: MockInstance<EventLog['onChange']>;
let ctx: TestContext = testContext();

beforeEach(() => {
	localStorage.clear();
	onEventLogChange = vi.spyOn(EventLog.prototype, 'onChange').mockImplementation((() => () => {}) as never);
	ctx = testContext();
	ctx.session.workspaces.set({
		list: [{ id: 1, language: 'zh', name: 'zh', settings: {} } as never],
		current: { id: 1, language: 'zh', name: 'zh', settings: {} } as never
	});
	ctx.session.features.set({ list: [], status: 'ready' });
	vi.mocked(starterSets).mockResolvedValue([
		{
			id: 'starter-zh',
			language: 'zh',
			name: 'Starter words (Chinese)',
			license: 'CC0-1.0',
			attribution: 'x',
			wordCount: 55,
			humanReviewed: false
		}
	]);
	vi.mocked(getSchemes).mockResolvedValue([]);
	vi.mocked(loadStudyHistory).mockResolvedValue(history());
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	onEventLogChange.mockRestore();
	ctx.session.workspaces.set({ list: [], current: null });
	ctx.session.features.set({ list: [], status: 'idle' });
});

const TITLE = 'How would you like to start?';
const offer = () => screen.queryByTestId('start-offer');
const editHeading = () => screen.queryByRole('heading', { level: 2, name: 'Edit home page' });
const panel = () => document.querySelector<HTMLElement>('[data-home-edit-panel]')!;

async function openEdit(): Promise<void> {
	await fireEvent.click(await screen.findByRole('button', { name: 'Edit home page' }));
	await waitFor(() => expect(editHeading()).toBeTruthy());
}

async function done(): Promise<void> {
	await fireEvent.click(screen.getByRole('button', { name: 'Done' }));
	await waitFor(() => expect(editHeading()).toBeNull());
}

describe('Home: the start offer in the edit mode (#493)', () => {
	it('edit mode lists it; × takes it off Home after Done, and it stays off after a reload', async () => {
		render(Page, { context: ctx.context });
		await waitFor(() => expect(offer()).toBeTruthy());
		await openEdit();
		await fireEvent.click(await screen.findByRole('button', { name: `Remove ${TITLE}` }));
		expect(screen.queryByRole('button', { name: `Remove ${TITLE}` })).toBeNull();
		await done();
		await new Promise((r) => setTimeout(r, 20));
		expect(offer()).toBeNull();

		// A reload: the page mounts again and the offer stays off.
		cleanup();
		render(Page, { context: ctx.context });
		await screen.findByRole('button', { name: 'Edit home page' });
		await new Promise((r) => setTimeout(r, 20));
		expect(offer()).toBeNull();
	});

	it('the removal and "Not now" agree: the same keys, and either way the hidden list offers it back', async () => {
		render(Page, { context: ctx.context });
		await waitFor(() => expect(offer()).toBeTruthy());
		await openEdit();
		await fireEvent.click(await screen.findByRole('button', { name: `Remove ${TITLE}` }));
		expect(localStorage.getItem(starterDismissKey(1))).toBe('1');
		expect(localStorage.getItem(dismissKey(1))).toBe('1');
		await done();

		// "Not now" on a fresh render: the same off state, listed among the hidden parts in edit mode.
		cleanup();
		localStorage.clear();
		render(Page, { context: ctx.context });
		await waitFor(() => expect(offer()).toBeTruthy());
		await fireEvent.click(screen.getByRole('button', { name: 'Not now' }));
		expect(offer()).toBeNull();
		expect(localStorage.getItem(starterDismissKey(1))).toBe('1');
		expect(localStorage.getItem(dismissKey(1))).toBe('1');
		await openEdit();
		expect(screen.queryByRole('button', { name: `Remove ${TITLE}` })).toBeNull();
		expect(within(panel()).getByRole('button', { name: `Add ${TITLE}` })).toBeTruthy();
	});

	it('the hidden list brings it back: it shows on Home again after Done and after a reload', async () => {
		localStorage.setItem(starterDismissKey(1), '1');
		localStorage.setItem(dismissKey(1), '1');
		render(Page, { context: ctx.context });
		await openEdit();
		await fireEvent.click(await within(panel()).findByRole('button', { name: `Add ${TITLE}` }));
		expect(await screen.findByRole('button', { name: `Remove ${TITLE}` })).toBeTruthy();
		expect(within(panel()).queryByRole('button', { name: `Add ${TITLE}` })).toBeNull();
		await done();
		await waitFor(() => expect(offer()).toBeTruthy());
		expect(localStorage.getItem(starterDismissKey(1))).toBeNull();
		expect(localStorage.getItem(dismissKey(1))).toBeNull();

		cleanup();
		render(Page, { context: ctx.context });
		await waitFor(() => expect(offer()).toBeTruthy());
	});

	it('Undo after the removal brings it back', async () => {
		render(Page, { context: ctx.context });
		await waitFor(() => expect(offer()).toBeTruthy());
		await openEdit();
		await fireEvent.click(await screen.findByRole('button', { name: `Remove ${TITLE}` }));
		await fireEvent.click(await screen.findByRole('button', { name: 'Undo' }));
		expect(await screen.findByRole('button', { name: `Remove ${TITLE}` })).toBeTruthy();
		await done();
		await waitFor(() => expect(offer()).toBeTruthy());
	});

	it('a workspace with nothing to offer lists nothing for it, shown or hidden', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(history({ cards: [card()] }));
		render(Page, { context: ctx.context });
		await openEdit();
		await new Promise((r) => setTimeout(r, 20));
		expect(screen.queryByRole('button', { name: `Remove ${TITLE}` })).toBeNull();
		expect(within(panel()).queryByRole('button', { name: `Add ${TITLE}` })).toBeNull();
	});
});

// An account made by an administrator, an invite or single sign-on never went through the sign-up page's Setup mark.
describe('Setup for an account that never saw it', () => {
	const fresh = { id: 1, language: 'zh', name: '', settings: {} } as never;

	it('Home opens Setup once on this device while every workspace is an untouched default', async () => {
		ctx.session.workspaces.set({ list: [fresh], current: fresh });
		render(Page, { context: ctx.context });
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/setup', { replace: true }));
		cleanup();
		goto.mockClear();
		render(Page, { context: ctx.context });
		await waitFor(() => expect(offer()).toBeTruthy());
		expect(goto).not.toHaveBeenCalledWith('/setup', { replace: true });
	});

	it('not for a workspace with cards, or one Setup already set up', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(history({ cards: [card()] }));
		ctx.session.workspaces.set({ list: [fresh], current: fresh });
		render(Page, { context: ctx.context });
		await new Promise((r) => setTimeout(r, 20));
		expect(goto).not.toHaveBeenCalledWith('/setup', { replace: true });
		cleanup();
		vi.mocked(loadStudyHistory).mockResolvedValue(history());
		const asked = { id: 1, language: 'zh', name: '', settings: { setupStart: true } } as never;
		ctx.session.workspaces.set({ list: [asked], current: asked });
		render(Page, { context: ctx.context });
		await waitFor(() => expect(offer()).toBeTruthy());
		expect(goto).not.toHaveBeenCalledWith('/setup', { replace: true });
	});
});
