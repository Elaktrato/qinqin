import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/defaults.ts', () => ({
	getDefaults: vi.fn(),
	putDefaults: vi.fn(),
	applyDefaults: vi.fn()
}));
vi.mock('#lib/api/languages.ts', () => ({
	listLanguages: vi.fn(async () => [{ code: 'zh', name: 'Chinese', installed: true, kind: 'code' }])
}));
vi.mock('#lib/api/schemes.ts', () => ({ getSchemes: vi.fn(async () => []) }));

import * as api from '#lib/api/defaults.ts';
import DefaultsEditor from './DefaultsEditor.svelte';

let ctx: TestContext = testContext();
const answer = (profile: object) => ({ profile, fields: [], settingsKeys: [] });

beforeEach(() => {
	ctx = testContext();
	vi.mocked(api.getDefaults).mockResolvedValue(answer({ version: 1, interfaceLanguage: 'de' }) as never);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('DefaultsEditor (#314)', () => {
	it('saves what was chosen: a feature off and a workspace with the Starter deck', async () => {
		vi.mocked(api.putDefaults).mockImplementation(async (_scope, profile) => answer(profile) as never);
		render(DefaultsEditor, { props: { scope: { kind: 'group', groupId: 3 } }, context: ctx.context });
		const journal = await screen.findByRole('combobox', { name: 'Journal' });
		await fireEvent.change(journal, { target: { value: 'off' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Add workspace' }));
		await fireEvent.click(await screen.findByRole('button', { name: 'Add the Starter deck' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Save defaults' }));
		await waitFor(() =>
			expect(api.putDefaults).toHaveBeenCalledWith(
				{ kind: 'group', groupId: 3 },
				{
					version: 1,
					interfaceLanguage: 'de',
					features: { journal: false },
					workspaces: [{ language: 'zh', name: '', decks: [{ type: 'starter' }] }]
				}
			)
		);
		await screen.findByText(/New members get these from now on/);
	});

	it('applies to existing members only after a preview, with the fields the profile sets', async () => {
		vi.mocked(api.applyDefaults).mockImplementation(async (_scope, _fields, preview) => ({
			users: 4,
			applied: !preview
		}));
		render(DefaultsEditor, { props: { scope: { kind: 'server' } }, context: ctx.context });
		const field = await screen.findByRole('checkbox', { name: 'Interface language' });
		expect((field as HTMLInputElement).checked).toBe(true);
		const apply = screen.getByRole('button', { name: 'Apply' }) as HTMLButtonElement;
		expect(apply.disabled).toBe(true);
		await fireEvent.click(screen.getByRole('button', { name: 'Check how many' }));
		await screen.findByText('This changes 4 people.');
		expect(api.applyDefaults).toHaveBeenLastCalledWith({ kind: 'server' }, ['interfaceLanguage'], true);
		await fireEvent.click(apply);
		await screen.findByText('Applied for 4 people.');
		expect(api.applyDefaults).toHaveBeenLastCalledWith({ kind: 'server' }, ['interfaceLanguage'], false);
	});
});
