import { testContext, type TestContext } from '#lib/testing/context.ts';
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
	vi.mocked(transcribe).mockClear();
	URL.revokeObjectURL = vi.fn();
});
afterEach(cleanup);

function caps(language: string, verticalReady?: boolean): Capabilities {
	return {
		ai: { available: false, banner: null } as never,
		ocr: { available: true, languageReady: true, language, ...(verticalReady === undefined ? {} : { verticalReady }) }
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

describe('PhotoImport: vertical Japanese (#152)', () => {
	it('a ticked box reads the page offline with the vertical model', async () => {
		await pickPhoto('ja', caps('ja', true));
		const box = screen.getByRole('checkbox', { name: 'Vertical Japanese' }) as HTMLInputElement;
		expect(box.disabled).toBe(false);
		expect(box.checked).toBe(false);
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
		const box = screen.getByRole('checkbox', { name: 'Vertical Japanese' }) as HTMLInputElement;
		expect(box.disabled).toBe(true);
		expect(screen.getByText(/no model for vertical Japanese/)).toBeTruthy();
	});

	it('is not offered outside a Japanese workspace', async () => {
		await pickPhoto('zh', caps('zh', false));
		expect(screen.queryByRole('checkbox', { name: 'Vertical Japanese' })).toBeNull();
	});
});
