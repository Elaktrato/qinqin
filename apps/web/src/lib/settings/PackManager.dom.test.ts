import { testContext, testUser } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { primaryActions } from '#lib/ui/testing/primary.ts';
import { confirmWithPassword } from '#lib/admin/testing/confirm.ts';
vi.mock('#lib/api/oidc.ts', () => ({
	listLinkedAccounts: vi
		.fn()
		.mockResolvedValue({ available: true, providers: [], links: [], hasPassword: true, passkeys: 0 }),
	startProviderConfirm: vi.fn()
}));
import PackManager from './PackManager.svelte';
import { getSchemes } from '#lib/api/schemes.ts';

let ctx = testContext();
function show(): ReturnType<typeof render> {
	ctx = testContext();
	ctx.app.auth.set({
		token: 't',
		user: testUser({ id: 1, username: 'owner', admin: true, mfa: { totp: false } } as never)
	});
	return render(PackManager, { context: ctx.context });
}

const installed = [
	{
		type: 'dictionary',
		packId: 'cedict',
		name: 'CC-CEDICT',
		version: '1',
		language: 'zh',
		license: 'CC BY-SA 4.0',
		attribution: 'MDBG',
		notice: '',
		updatedAt: '2026-11-01T00:00:00Z'
	},
	{
		type: 'sentences',
		packId: 'zh-demo',
		name: 'Demo sentences',
		version: '1',
		language: 'zh',
		license: 'CC0-1.0',
		attribution: 'x',
		notice: '',
		updatedAt: '2026-11-01T00:00:00Z'
	}
];

const source = (type: string, packId: string) => ({
	type,
	packId,
	name: packId,
	version: '1',
	license: 'x',
	attribution: 'a',
	notice: ''
});
const baseRow = {
	languages: ['zh'],
	formatVersion: 1,
	requires: [],
	optional: false,
	licenseTexts: true,
	updatedAt: '2026-11-16T10:00:00Z',
	deletedAt: null
};
function catalogue(building: boolean, withError = false) {
	return {
		format: 1,
		instanceId: '01JD8Z3Q4M5N6P7R8S9T0V1W2X',
		languages: ['zh'],
		building,
		packages: [
			{
				...baseRow,
				id: 'lexicon.zh',
				type: 'lexicon',
				revision: 3,
				contentHash: `sha256:${'a'.repeat(64)}`,
				sha256: 'b'.repeat(64),
				bytes: 24117248,
				url: '/api/packages/lexicon.zh/3',
				state: 'ready',
				builtAt: '2026-11-16T10:00:00Z',
				sources: [source('dictionary', 'cedict')],
				...(withError ? { error: 'disk full' } : {})
			},
			{
				...baseRow,
				id: 'sentences.zh-demo',
				type: 'sentences',
				requires: ['lexicon.zh'],
				revision: 0,
				contentHash: '',
				sha256: '',
				bytes: 0,
				url: null,
				state: 'building',
				builtAt: null,
				sources: [source('sentences', 'zh-demo')]
			}
		]
	};
}

let cat: () => Response;
const json = (body: unknown, status = 200) =>
	new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });

beforeEach(() => {
	cat = () => json(catalogue(true));
	vi.stubGlobal(
		'fetch',
		vi.fn(async (input: RequestInfo | URL) => {
			const url = new URL(String(input), 'http://localhost');
			if (url.pathname === '/api/admin/packs') return json(installed);
			if (url.pathname === '/api/packages') {
				expect(url.searchParams.get('languages')).toBe('all');
				return cat();
			}
			return json([]);
		})
	);
});
afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

describe('Settings > Data: package state per pack', () => {
	it('shows each pack its package (revision, size in MB, state) and that packages are being built', async () => {
		show();
		const item = (await screen.findByText('CC-CEDICT', { selector: '.label' })).closest('li')!;
		await waitFor(() => expect(within(item).getByText(/lexicon\.zh: revision 3, 23\.0 MB, ready/)).toBeTruthy());
		const sentences = screen.getByText('Demo sentences', { selector: '.label' }).closest('li')!;
		expect(within(sentences).getByText(/sentences\.zh-demo: being built/)).toBeTruthy();
		// the building notice is a status (#106)
		expect(screen.getByRole('status').textContent).toContain('Packages are being built');
	});

	it('shows the build error text of a package', async () => {
		cat = () => json(catalogue(false, true));
		show();
		await screen.findByText('CC-CEDICT', { selector: '.label' });
		await waitFor(() => expect(screen.getByText(/disk full/)).toBeTruthy());
		expect(screen.queryByText('Packages are being built')).toBeNull();
	});

	it('keeps the pack list when the catalogue cannot be read', async () => {
		cat = () => json({ nope: 1 });
		show();
		await screen.findByText('CC-CEDICT', { selector: '.label' });
		await waitFor(() => expect(screen.getByText(/package state is not available/i)).toBeTruthy());
		expect(screen.getByText('Demo sentences', { selector: '.label' })).toBeTruthy();
	});
});

describe('Settings > Data in the lighter look (#106)', () => {
	it('groups follow TYPE_ORDER: a strokes pack sits under Stroke data, before Themes', async () => {
		vi.mocked(fetch).mockImplementation((async (input: RequestInfo | URL) => {
			const url = new URL(String(input), 'http://localhost');
			if (url.pathname === '/api/admin/packs')
				return json([
					{ ...installed[0], type: 'theme', packId: 'paper', name: 'Paper themes' },
					{
						type: 'strokes',
						packId: 'hanzi-writer-strokes',
						name: 'Hanzi Writer stroke data',
						version: '1',
						language: 'zh',
						license: 'Arphic',
						attribution: 'x',
						notice: '',
						updatedAt: '2026-11-01T00:00:00Z'
					},
					installed[0],
					installed[1]
				]);
			if (url.pathname === '/api/packages') return json(catalogue(false));
			return json([]);
		}) as never);
		show();
		await screen.findByText('Hanzi Writer stroke data', { selector: '.label' });
		const labels = [...document.querySelectorAll('h2[id^="packs-"]')]
			.filter((h) => h.id !== 'packs-available' && h.id !== 'packs-upload')
			.map((h) => h.textContent?.trim());
		expect(labels).toEqual(['Dictionaries', 'Sentences', 'Stroke data', 'Themes']);
		const stroke = screen.getByRole('heading', { name: 'Stroke data' }).closest('section')!;
		expect(within(stroke).getByText('Hanzi Writer stroke data', { selector: '.label' })).toBeTruthy();
	});

	it('the install form has one primary, Upload; an uninstall is red text', async () => {
		show();
		const upload = await screen.findByRole('button', { name: 'Upload' });
		expect(primaryActions(document.body)).toEqual([upload]);
		const uninstall = await screen.findByRole('button', { name: /Uninstall CC-CEDICT/ });
		expect(uninstall.className).toContain('plain');
		expect(uninstall.className).toContain('danger');
	});

	it('uninstall opens the confirm sheet; Escape cancels', async () => {
		show();
		await fireEvent.click(await screen.findByRole('button', { name: /Uninstall CC-CEDICT/ }));
		const dialog = await screen.findByRole('dialog', { name: 'Uninstall CC-CEDICT?' });
		await fireEvent.keyDown(dialog, { key: 'Escape' });
		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
	});

	it('uninstalling re-authenticates: the proof goes with the request (#367)', async () => {
		show();
		await fireEvent.click(await screen.findByRole('button', { name: /Uninstall CC-CEDICT/ }));
		await confirmWithPassword('Uninstall CC-CEDICT?', 'Uninstall');
		await waitFor(() => {
			const call = vi
				.mocked(fetch)
				.mock.calls.find(
					([u, init]) => String(u).includes('/api/admin/packs/dictionary/cedict') && init?.method === 'DELETE'
				);
			expect(call).toBeDefined();
			expect(JSON.parse(String(call?.[1]?.body))).toEqual({ currentPassword: 'own-pw' });
		});
	});

	it('an uninstall makes the session read the scheme list again (#593)', async () => {
		show();
		const schemeReads = () =>
			vi
				.mocked(fetch)
				.mock.calls.filter(([u]) => new URL(String(u), 'http://localhost').pathname === '/api/schemes').length;
		await getSchemes(ctx.session.caches.schemeList);
		await getSchemes(ctx.session.caches.schemeList);
		expect(schemeReads()).toBe(1);

		await fireEvent.click(await screen.findByRole('button', { name: /Uninstall CC-CEDICT/ }));
		await confirmWithPassword('Uninstall CC-CEDICT?', 'Uninstall');
		await screen.findByText('Uninstalled CC-CEDICT.');

		await getSchemes(ctx.session.caches.schemeList);
		expect(schemeReads()).toBe(2);
	});

	it('an uninstall makes the session read the installed dictionaries again (their meaning languages)', async () => {
		show();
		const dictionaryReads = () =>
			vi
				.mocked(fetch)
				.mock.calls.filter(([u]) => new URL(String(u), 'http://localhost').pathname === '/api/dictionaries')
				.length;
		const before = dictionaryReads();
		await fireEvent.click(await screen.findByRole('button', { name: /Uninstall CC-CEDICT/ }));
		await confirmWithPassword('Uninstall CC-CEDICT?', 'Uninstall');
		await screen.findByText('Uninstalled CC-CEDICT.');
		await waitFor(() => expect(dictionaryReads()).toBeGreaterThan(before));
	});
});

describe('Settings > Data: a speech pack whose files are missing (speech/fetch.json)', () => {
	it('says so in the installed list, under Natural voice, and Available to install offers the reinstall', async () => {
		const speech = {
			type: 'speech',
			packId: 'kokoro-ja',
			name: 'Kokoro Japanese voice',
			version: '1.0-1939ad2a',
			language: 'ja',
			license: 'Apache-2.0 AND BSD-3-Clause',
			attribution: 'Kokoro-82M v1.0 by hexgrad',
			notice: '',
			updatedAt: '2026-12-09T00:00:00Z'
		};
		const offered = {
			id: 'kokoro-ja',
			type: 'speech',
			language: 'ja',
			name: 'Kokoro Japanese voice',
			version: '1.0-1939ad2a',
			bytes: 109893156,
			license: 'Apache-2.0 AND BSD-3-Clause',
			attribution: 'Kokoro-82M v1.0 by hexgrad',
			installed: true,
			filesMissing: true,
			state: 'idle'
		};
		vi.mocked(fetch).mockImplementation((async (input: RequestInfo | URL) => {
			const url = new URL(String(input), 'http://localhost');
			if (url.pathname === '/api/admin/packs') return json([installed[0], speech]);
			if (url.pathname === '/api/admin/packs/available') return json({ enabled: true, packs: [offered] });
			if (url.pathname === '/api/packages') return json(catalogue(false));
			return json([]);
		}) as never);
		show();
		const group = (await screen.findByRole('heading', { name: 'Natural voice' })).closest('section')!;
		await waitFor(() =>
			expect(within(group).getByText('Files missing: reinstall it from Available to install')).toBeTruthy()
		);
		const available = screen.getByRole('heading', { name: 'Available to install' }).closest('section')!;
		expect(within(available).getByText('Files missing: reinstall')).toBeTruthy();
		expect(within(available).getByRole('button', { name: 'Install Kokoro Japanese voice' })).toBeTruthy();
		// The dictionary has no such line.
		const dict = screen.getByText('CC-CEDICT', { selector: '.label' }).closest('li')!;
		expect(within(dict).queryByText(/Files missing/)).toBeNull();
	});
});
