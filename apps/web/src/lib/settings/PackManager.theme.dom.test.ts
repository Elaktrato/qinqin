import { testContext, testUser } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { StagedPack } from '#lib/api/packs.ts';

const staged: StagedPack = {
	token: 'tok',
	expiresAt: '2026-11-17T12:00:00Z',
	manifest: {
		id: 'paper-themes',
		name: 'Paper themes',
		version: '1.0',
		type: 'theme',
		language: '',
		license: 'MIT',
		attribution: '© 2026 Paper',
		notice: '',
		format: 'themes-json'
	},
	replaces: null,
	files: 3,
	bytes: 2048,
	themes: [
		{
			id: 'paper',
			name: 'Paper',
			family: '',
			scheme: 'light',
			checks: [
				{ fg: 'text', bg: 'panel', min: 4.5, ratio: 9.1, pass: true },
				{ fg: 'accent:sky', bg: 'panel', min: 3, ratio: 2.47, pass: false }
			],
			failing: 1
		},
		{
			id: 'ink',
			name: 'Ink',
			family: '',
			scheme: 'dark',
			checks: [{ fg: 'text', bg: 'panel', min: 4.5, ratio: 11, pass: true }],
			failing: 0
		}
	]
};

vi.mock('#lib/api/packs.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/packs.ts')>()),
	listPacks: vi.fn(async () => [
		{
			type: 'theme',
			packId: 'old-themes',
			name: 'Old themes',
			version: '1',
			language: '',
			license: 'MIT',
			attribution: 'x',
			notice: '',
			updatedAt: ''
		}
	]),
	stagePack: vi.fn(async () => staged),
	discardStaged: vi.fn(async () => {})
}));

import { primaryActions } from '#lib/ui/testing/primary.ts';
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));
import PackManager from './PackManager.svelte';

let ctx = testContext();
function show(): ReturnType<typeof render> {
	ctx = testContext();
	ctx.app.auth.set({
		token: 't',
		user: testUser({ id: 1, username: 'owner', admin: true, mfa: { totp: false } } as never)
	});
	return render(PackManager, { context: ctx.context });
}

beforeEach(() => {
	vi.stubGlobal(
		'fetch',
		vi.fn(
			async () =>
				new Response('{"format":1,"packages":[],"languages":[],"building":false}', {
					status: 200,
					headers: { 'content-type': 'application/json' }
				})
		)
	);
});
afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

async function stage(): Promise<HTMLElement> {
	const { container } = show();
	const input = container.querySelector('input[type="file"]') as HTMLInputElement;
	const file = new File(['zip'], 'paper.zip', { type: 'application/zip' });
	Object.defineProperty(input, 'files', { value: [file] });
	await fireEvent.change(input);
	const upload = screen.getAllByRole('button').find((b) => /upload/i.test(b.textContent ?? ''));
	if (upload) await fireEvent.click(upload);
	return screen.findByRole('region', { name: 'Review before installing' });
}

describe('Settings > Data: a staged theme pack', () => {
	it('shows a contrast table per theme with the result in words, and no language line', async () => {
		const review = await stage();
		expect(within(review).queryByText('Language')).toBeNull();
		const tables = within(review).getAllByRole('table');
		expect(tables).toHaveLength(2);
		expect(within(tables[0]).getByRole('columnheader', { name: 'Pair' })).toBeTruthy();
		const row = within(tables[0]).getByRole('row', { name: /Accent sky on panel/ });
		expect(within(row).getByText('2.47:1')).toBeTruthy();
		expect(within(row).getByText('3:1')).toBeTruthy();
		expect(within(row).getByText('Below')).toBeTruthy();
		expect(within(tables[0]).getByText('Passes')).toBeTruthy();
		expect(within(review).getByText('Paper (light): 1 check is below its minimum.')).toBeTruthy();
		expect(within(review).getByText('Ink (dark): every check passes.')).toBeTruthy();
		expect(within(review).getByText(/1 check is below its minimum\. The pack may still be installed/)).toBeTruthy();
	});

	it('lists installed theme packs under Themes', async () => {
		show();
		expect(await screen.findByRole('heading', { name: 'Themes' })).toBeTruthy();
		expect(screen.getByText('Old themes', { selector: '.label' })).toBeTruthy();
	});

	it("the review's one primary is Install, in a raised Panel, with a .ui-table per theme (#106)", async () => {
		const { container } = show();
		expect(primaryActions(document.body).map((b) => b.textContent?.trim())).toEqual(['Upload']);
		const input = container.querySelector('input[type="file"]') as HTMLInputElement;
		const file = new File(['zip'], 'paper.zip', { type: 'application/zip' });
		Object.defineProperty(input, 'files', { value: [file] });
		await fireEvent.change(input);
		await fireEvent.click(screen.getByRole('button', { name: 'Upload' }));
		const review = await screen.findByRole('region', { name: 'Review before installing' });
		expect(primaryActions(document.body).map((b) => b.textContent?.trim())).toEqual(['Install']);
		// the licence under review reads as one object to copy from
		expect(review.querySelector('.panel.raised')?.textContent).toContain('MIT');
		for (const table of within(review).getAllByRole('table'))
			expect(table.classList.contains('ui-table')).toBe(true);
	});
});
