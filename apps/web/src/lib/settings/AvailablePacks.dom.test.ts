import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/speech/fetch.json';
import type { AvailablePack } from '#lib/api/adminSpeech.ts';
import AvailablePacks from './AvailablePacks.svelte';

// Server admin → Packs → Available to install (docs/contracts/speech/fetch.json, plan task D3): the licence check
// gates Install, the progress goes fetching → checking → installing → Installed with Cancel, the error texts, a pack
// whose files are missing, and fetching switched off.

const listed = fx.available.answers[0].answer.packs as AvailablePack[];
const zh = listed.find((p) => p.id === 'kokoro-zh')!;
const ja = listed.find((p) => p.id === 'kokoro-ja')!;
const CONFIRM = 'I have read the licence and attribution above and this server may use the data under these terms';

const json = (body: unknown, status = 200) =>
	body === undefined
		? new Response(null, { status: 204 })
		: new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });

interface Call {
	method: string;
	path: string;
	body: unknown;
}

let packs: AvailablePack[];
let enabled: boolean;
let start: () => Response;
// The progress answers in order; each waits until the test lets it through (step()).
let steps: unknown[];
let release: (() => void) | null;
let calls: Call[];

async function step(): Promise<void> {
	await waitFor(() => expect(release).not.toBeNull());
	const go = release!;
	release = null;
	go();
}

beforeEach(() => {
	packs = listed.map((p) => ({ ...p }));
	enabled = true;
	start = () => json({ state: 'fetching', done: 0, total: zh.bytes }, 202);
	steps = [];
	release = null;
	calls = [];
	vi.stubGlobal(
		'fetch',
		vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
			const url = new URL(String(input), 'http://localhost');
			const method = init?.method ?? 'GET';
			calls.push({
				method,
				path: url.pathname,
				body: typeof init?.body === 'string' ? JSON.parse(init.body) : undefined
			});
			if (url.pathname === '/api/admin/packs/available') return json({ enabled, packs: enabled ? packs : [] });
			if (url.pathname.startsWith('/api/admin/packs/available/')) {
				if (method === 'POST') return start();
				if (method === 'DELETE') return json(undefined);
				await new Promise<void>((r) => (release = r));
				return json(steps.shift());
			}
			return json({ error: 'not_found', message: 'x' }, 404);
		})
	);
});
afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

function show() {
	const onlist = vi.fn();
	const oninstalled = vi.fn();
	render(AvailablePacks, { props: { onlist, oninstalled, pollMs: 0 } });
	return { onlist, oninstalled };
}

const item = async (name: string) => (await screen.findByText(name, { selector: '.label' })).closest('li')!;

async function openAndTick(): Promise<HTMLElement> {
	const li = await item('Kokoro Chinese voice');
	await fireEvent.click(within(li).getByRole('button', { name: 'Install Kokoro Chinese voice' }));
	await fireEvent.click(within(li).getByRole('switch', { name: CONFIRM }));
	return li;
}

describe('AvailablePacks', () => {
	it('lists each pack with its language, size, licence and attribution as stated, and hands the list on', async () => {
		const { onlist } = show();
		const li = await item('Kokoro Chinese voice');
		expect(li.textContent).toContain('kokoro-zh');
		expect(li.textContent).toMatch(/1\.1-zh-6cc0f0d2 · 128\sMB/);
		expect(li.textContent).toContain('Apache-2.0');
		expect(li.textContent).toContain(
			'Kokoro-82M v1.1-zh by hexgrad (ONNX: onnx-community); Chinese data by LongMaoData'
		);
		expect((await item('Kokoro Japanese voice')).textContent).toContain('Apache-2.0 AND BSD-3-Clause');
		await waitFor(() => expect(onlist).toHaveBeenCalledWith(packs));
	});

	it('Install opens the licence check; the box gates Install; the licence goes as shown', async () => {
		show();
		const li = await item('Kokoro Chinese voice');
		await fireEvent.click(within(li).getByRole('button', { name: 'Install Kokoro Chinese voice' }));
		expect(li.querySelector('.panel.raised')?.textContent).toContain('Apache-2.0');
		const install = within(li).getByRole('button', { name: 'Install' }) as HTMLButtonElement;
		expect(install.disabled).toBe(true);
		await fireEvent.click(within(li).getByRole('switch', { name: CONFIRM }));
		expect(install.disabled).toBe(false);
		await fireEvent.click(install);
		await waitFor(() =>
			expect(calls.find((c) => c.method === 'POST')).toEqual({
				method: 'POST',
				path: '/api/admin/packs/available/kokoro-zh',
				body: { license: 'Apache-2.0' }
			})
		);
	});

	it('Cancel closes the licence check without fetching', async () => {
		show();
		const li = await item('Kokoro Chinese voice');
		await fireEvent.click(within(li).getByRole('button', { name: 'Install Kokoro Chinese voice' }));
		await fireEvent.click(within(li).getByRole('button', { name: 'Cancel' }));
		expect(within(li).queryByRole('switch')).toBeNull();
		expect(calls.some((c) => c.method === 'POST')).toBe(false);
	});

	it('shows the progress: downloading, checking, installing, then Installed', async () => {
		const { oninstalled } = show();
		const done = fx.progress.answers[1].answer;
		steps = [
			fx.progress.answers[0].answer,
			{ ...done, state: 'verifying' },
			{ ...done, state: 'installing' },
			done
		];
		const li = await openAndTick();
		await fireEvent.click(within(li).getByRole('button', { name: 'Install' }));
		const status = await within(li).findByRole('status');
		expect(status.textContent).toMatch(/Downloading… 0 B of 128\sMB \(0 %\)/);
		expect(within(li).getByRole('button', { name: 'Cancel the download of Kokoro Chinese voice' })).toBeTruthy();
		await step();
		await waitFor(() =>
			expect(within(li).getByRole('status').textContent).toMatch(/Downloading… 52\sMB of 128\sMB \(40 %\)/)
		);
		await step();
		await waitFor(() => expect(within(li).getByRole('status').textContent).toContain('Checking the files…'));
		await step();
		await waitFor(() => expect(within(li).getByRole('status').textContent).toContain('Installing…'));
		packs = packs.map((p): AvailablePack => (p.id === 'kokoro-zh' ? { ...p, installed: true, state: 'done' } : p));
		await step();
		expect(await screen.findByText('Kokoro Chinese voice is installed.')).toBeTruthy();
		const after = await item('Kokoro Chinese voice');
		await waitFor(() => expect(within(after).getByText('Installed')).toBeTruthy());
		expect(within(after).queryByRole('button', { name: /Install/ })).toBeNull();
		expect(oninstalled).toHaveBeenCalledOnce();
	});

	it('Cancel during the download stops it: DELETE, then nothing installed', async () => {
		show();
		steps = [fx.progress.answers[3].answer];
		const li = await openAndTick();
		await fireEvent.click(within(li).getByRole('button', { name: 'Install' }));
		await fireEvent.click(
			await within(li).findByRole('button', { name: 'Cancel the download of Kokoro Chinese voice' })
		);
		await waitFor(() =>
			expect(calls.some((c) => c.method === 'DELETE' && c.path === '/api/admin/packs/available/kokoro-zh')).toBe(
				true
			)
		);
		await step();
		expect(await screen.findByText('Download cancelled. Nothing was installed.')).toBeTruthy();
	});

	it('a failed download says what failed and that nothing was installed', async () => {
		show();
		steps = [fx.progress.answers[2].answer];
		const li = await openAndTick();
		await fireEvent.click(within(li).getByRole('button', { name: 'Install' }));
		await step();
		expect((await within(li).findByRole('alert')).textContent).toBe(
			'The pack could not be downloaded or did not match its checksum. Nothing was installed.'
		);
	});

	it("a refused start shows the code's text: another fetch running", async () => {
		start = () => json({ error: 'fetch_busy', message: 'x' }, 409);
		show();
		const li = await openAndTick();
		await fireEvent.click(within(li).getByRole('button', { name: 'Install' }));
		expect((await within(li).findByRole('alert')).textContent).toBe(
			'The server is already fetching a pack. Try again when it has finished.'
		);
	});

	it('an installed pack reads Installed; one whose files are gone offers the reinstall', async () => {
		packs = packs.map((p): AvailablePack =>
			p.id === 'kokoro-ja' ? { ...p, installed: true, filesMissing: true } : { ...p, installed: true }
		);
		show();
		const jaItem = await item('Kokoro Japanese voice');
		expect(within(jaItem).getByText('Files missing: reinstall')).toBeTruthy();
		expect(within(jaItem).getByRole('button', { name: 'Install Kokoro Japanese voice' }).textContent?.trim()).toBe(
			'Reinstall'
		);
		const zhItem = await item('Kokoro Chinese voice');
		expect(within(zhItem).getByText('Installed')).toBeTruthy();
		expect(within(zhItem).queryByRole('button')).toBeNull();
		expect(ja.license).toBe('Apache-2.0 AND BSD-3-Clause');
	});

	it('with fetching off it explains QINQIN_PACK_FETCH and how to install from a folder', async () => {
		enabled = false;
		show();
		const code = await screen.findByText('QINQIN_PACK_FETCH', { selector: 'code' });
		expect(code.closest('p')?.textContent).toContain('This server does not fetch packs');
		expect(screen.getByText('qinqin seed --packs', { selector: 'code' })).toBeTruthy();
		expect(screen.queryByRole('button')).toBeNull();
	});
});
