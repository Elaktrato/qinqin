// LoadState and resource() (#403): a screen's content and its states in one place (design §5 "States").
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { describe, expect, it, vi } from 'vitest';
import LoadState from './LoadState.svelte';
import { Resource } from './resource.svelte';
import ResourceHarness from './testing/ResourceHarness.svelte';

const httpError = (status: number, code?: string) => Object.assign(new Error(`HTTP ${status}`), { status, code });
const list = createRawSnippet((value: () => string[]) => ({
	render: () => `<p data-testid="content">${value().join(', ')}</p>`
}));

async function shown(r: Resource<string[]>, props: Record<string, unknown> = {}) {
	await r.load().catch(() => {});
	return render(LoadState<string[]>, { resource: r, children: list, ...props });
}

describe('LoadState', () => {
	it('loading is the grey lines, announced once', () => {
		const r = new Resource<string[]>(() => new Promise(() => {}));
		void r.load();
		render(LoadState<string[]>, { resource: r, children: list, shape: 'text', count: 2 });
		expect(screen.getByRole('status').getAttribute('aria-busy')).toBe('true');
		expect(screen.queryByTestId('content')).toBeNull();
	});

	it('ready shows the content', async () => {
		await shown(new Resource(async () => ['学', '习']));
		expect(screen.getByTestId('content').textContent).toBe('学, 习');
	});

	it('an error is announced with the screen’s line and Try again', async () => {
		const loader = vi.fn().mockRejectedValueOnce(httpError(500)).mockResolvedValueOnce(['ok']);
		await shown(new Resource<string[]>(loader), {
			errorText: (e: unknown) => `failed ${(e as { status: number }).status}`
		});
		const alert = screen.getByRole('alert');
		expect(alert.textContent).toContain('Couldn’t load this');
		expect(alert.textContent).toContain('failed 500');
		await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
		expect(await screen.findByTestId('content')).toBeTruthy();
		expect(loader).toHaveBeenCalledTimes(2);
	});

	it('empty is the screen’s own words; without them the content shows the empty value', async () => {
		await shown(new Resource(async () => [] as string[]), {
			empty: { title: 'No words yet', text: 'Add one while you read.' }
		});
		expect(screen.getByRole('heading', { name: 'No words yet' })).toBeTruthy();
		expect(screen.getByText('Add one while you read.')).toBeTruthy();
		document.body.innerHTML = '';
		await shown(new Resource(async () => [] as string[]));
		expect(screen.getByTestId('content').textContent).toBe('');
	});

	it('not found and no workspace use the catalogue defaults; the screen may give its own', async () => {
		await shown(new Resource<string[]>(async () => Promise.reject(httpError(404))), {
			level: 1,
			notFound: { action: { label: 'Back to decks', href: '/decks' } }
		});
		expect(screen.getByRole('heading', { level: 1, name: 'This isn’t here any more' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Back to decks' })).toBeTruthy();
		document.body.innerHTML = '';
		await shown(new Resource<string[]>(async () => Promise.reject(httpError(404, 'workspace_not_found'))), {
			layout: 'inline'
		});
		expect(screen.getByRole('heading', { name: 'Choose a workspace first' })).toBeTruthy();
	});

	it('a failed refresh keeps the content and says so quietly, with Try again', async () => {
		const loader = vi
			.fn()
			.mockResolvedValueOnce(['a'])
			.mockRejectedValueOnce(httpError(503))
			.mockResolvedValueOnce(['b']);
		const r = new Resource<string[]>(loader);
		await shown(r);
		await r.reload();
		await waitFor(() => expect(screen.getByText('Could not refresh. Showing what was loaded last.')).toBeTruthy());
		expect(screen.getByTestId('content').textContent).toBe('a');
		await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
		// (A raw snippet does not re-render; the harness tests below show the content following the value.)
		await waitFor(() => expect(r.value).toEqual(['b']));
		await waitFor(() => expect(screen.queryByText('Could not refresh. Showing what was loaded last.')).toBeNull());
		expect(loader).toHaveBeenCalledTimes(3);
	});
});

describe('resource() in a component', () => {
	it('loads at once, again when the key changes (aborting the old load), and aborts when the component goes', async () => {
		const signals: AbortSignal[] = [];
		const loader = vi.fn((id: number, signal: AbortSignal) => {
			signals.push(signal);
			return id === 1 ? new Promise<string[]>(() => {}) : Promise.resolve([`word ${id}`]);
		});
		const { rerender, unmount } = render(ResourceHarness, { loader });
		expect(loader).toHaveBeenCalledWith(1, expect.anything());
		await rerender({ loader, id: 2 });
		expect(signals[0].aborted).toBe(true);
		expect((await screen.findByRole('list', { name: 'Words' })).textContent).toContain('word 2');
		await rerender({ loader, id: 3 });
		await waitFor(() => expect(screen.getByRole('list', { name: 'Words' }).textContent).toContain('word 3'));
		const pending = new Promise<string[]>(() => {});
		loader.mockImplementationOnce((_id, signal) => (signals.push(signal), pending));
		await rerender({ loader, id: 4 });
		unmount();
		expect(signals.at(-1)!.aborted).toBe(true);
	});

	it('the gate shows switched off or no workspace without a request, and loads once it opens', async () => {
		const loader = vi.fn(async () => ['学']);
		const { rerender } = render(ResourceHarness, { loader, gate: 'off' });
		expect(screen.getByRole('heading', { name: 'Words are switched off' })).toBeTruthy();
		await rerender({ loader, gate: 'no-workspace' });
		expect(screen.getByRole('heading', { name: 'Choose a workspace first' })).toBeTruthy();
		expect(loader).not.toHaveBeenCalled();
		await rerender({ loader, gate: null });
		expect((await screen.findByRole('list', { name: 'Words' })).textContent).toContain('学');
	});

	it('an empty answer shows the empty state', async () => {
		render(ResourceHarness, { loader: async () => [] });
		expect(await screen.findByRole('heading', { name: 'No words yet' })).toBeTruthy();
	});
});
