import { setAi, testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Capabilities } from './types';

vi.mock('$app/navigation', () => ({ goto: vi.fn(async () => {}), beforeNavigate: vi.fn() }));
vi.mock('./api', () => ({
	uploadPhoto: vi.fn(async () => ({ photoId: 'p1' })),
	photoObjectUrl: vi.fn(async () => 'blob:x'),
	transcribe: vi.fn(async () => ({ text: 'きょうは雨でした。', engine: 'offline', unreadable: false })),
	deletePhoto: vi.fn(async () => {}),
	keepPhotoAlive: vi.fn(async () => {})
}));
vi.mock('./photoDraftStore', () => ({ loadDraft: vi.fn(() => null), clearDraft: vi.fn(), saveDraft: vi.fn() }));

import PhotoImport from './PhotoImport.svelte';
import { transcribe } from './api';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
	setAi(ctx.session);
	vi.mocked(transcribe).mockClear();
	URL.revokeObjectURL = vi.fn();
});
afterEach(cleanup);

function caps(language: string, verticalReady?: boolean): Capabilities {
	return {
		ai: { available: false, banner: null } as never,
		ocr: {
			available: true,
			languageReady: true,
			language,
			...(verticalReady === undefined ? {} : { verticalReady })
		}
	};
}

async function pickPhoto(language: string, capabilities: Capabilities): Promise<void> {
	render(PhotoImport, { props: { workspaceId: 1, language, capabilities }, context: ctx.context });
	const input = screen.getByLabelText('Choose a photo') as HTMLInputElement;
	const file = new File([new Uint8Array([0xff, 0xd8, 0xff])], 'page.jpg', { type: 'image/jpeg' });
	Object.defineProperty(input, 'files', { value: [file] });
	await fireEvent.change(input);
	await screen.findByRole('button', { name: 'Read offline' });
}

describe('PhotoImport: Read with (#362 part 2)', () => {
	it('reads with the engine chosen in the underline choice; the note says what the chosen engine does', async () => {
		await pickPhoto('zh', caps('zh'));
		const group = screen.getByRole('radiogroup', { name: 'Read it with' });
		expect(group).toBeTruthy();
		// AI is not set up here: offline is chosen at first.
		expect(screen.getByRole('radio', { name: 'Offline' }).getAttribute('aria-checked')).toBe('true');
		expect(screen.getByText('Runs on the server; the photo goes nowhere else.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('radio', { name: 'AI' }));
		const readAi = screen.getByRole('button', { name: 'Read with AI' }) as HTMLButtonElement;
		expect(readAi.disabled).toBe(true);
		expect(screen.getByText('AI is not available. Set it up in Settings → AI.')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Read offline' })).toBeNull();
		await fireEvent.click(screen.getByRole('radio', { name: 'Offline' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Read offline' }));
		expect(transcribe).toHaveBeenCalledWith(1, 'p1', 'offline', undefined);
	});

	it('offers no AI engine without an AI key: the page is read offline, with no hint about AI', async () => {
		setAi(ctx.session, false);
		await pickPhoto('zh', caps('zh'));
		expect(screen.queryByRole('radiogroup', { name: 'Read it with' })).toBeNull();
		expect(screen.queryByText(/Settings → AI/)).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Read offline' }));
		expect(transcribe).toHaveBeenCalledWith(1, 'p1', 'offline', undefined);
	});
});

describe('PhotoImport: vertical Japanese (#152)', () => {
	it('a ticked box reads the page offline with the vertical model', async () => {
		await pickPhoto('ja', caps('ja', true));
		const box = screen.getByRole('switch', { name: 'Vertical Japanese' }) as HTMLButtonElement;
		expect(box.disabled).toBe(false);
		expect(box.getAttribute('aria-checked')).toBe('false');
		await fireEvent.click(box);
		await fireEvent.click(screen.getByRole('button', { name: 'Read offline' }));
		expect(transcribe).toHaveBeenCalledWith(1, 'p1', 'offline', 'vertical');
	});

	it('an unticked box reads horizontally', async () => {
		await pickPhoto('ja', caps('ja', true));
		await fireEvent.click(screen.getByRole('button', { name: 'Read offline' }));
		expect(transcribe).toHaveBeenCalledWith(1, 'p1', 'offline', undefined);
	});

	it('is disabled with the fallback when the server has no vertical model', async () => {
		await pickPhoto('ja', caps('ja', false));
		const box = screen.getByRole('switch', { name: 'Vertical Japanese' }) as HTMLButtonElement;
		expect(box.disabled).toBe(true);
		expect(screen.getByText(/no model for vertical Japanese/)).toBeTruthy();
	});

	it('is not offered outside a Japanese workspace', async () => {
		await pickPhoto('zh', caps('zh', false));
		expect(screen.queryByRole('switch', { name: 'Vertical Japanese' })).toBeNull();
	});
});
