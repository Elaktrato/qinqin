// The photo lookup's frame step (#467): what the read button says when the server's capabilities cannot be read
// (the server out of reach), and the server's own default engine when they can. Requests go through a stubbed
// fetch; the photo's object URL is stubbed (jsdom has none).
import { fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { t } from '#lib/i18n/index.ts';
import { setAi, testContext } from '#lib/testing/context.ts';
import PhotoLookup from './PhotoLookup.svelte';

const caps = {
	ai: { available: false, active: null },
	ocr: { available: true, languageReady: true, verticalReady: true, language: 'ja' }
};

beforeEach(() => {
	vi.stubGlobal('URL', Object.assign(URL, { createObjectURL: () => 'blob:photo', revokeObjectURL: () => undefined }));
});
afterEach(() => vi.unstubAllGlobals());

async function choosePhoto(): Promise<void> {
	const input = screen.getByLabelText(t('search.photo.choose'));
	const file = new File(['jpeg'], 'sign.jpg', { type: 'image/jpeg' });
	await fireEvent.change(input, { target: { files: [file] } });
}

describe('PhotoLookup', () => {
	it('reads on this server by default and says so under the read button', async () => {
		vi.stubGlobal(
			'fetch',
			vi.fn(async () => new Response(JSON.stringify(caps), { status: 200 }))
		);
		render(PhotoLookup, { props: { workspaceId: 3, language: 'ja' }, context: testContext().context });
		expect(screen.getByText(t('search.photo.privacy'))).toBeTruthy();
		await choosePhoto();
		expect(await screen.findByText(t('search.photo.offlineNote'))).toBeTruthy();
		expect(screen.getByRole('button', { name: t('search.photo.read') }).hasAttribute('disabled')).toBe(false);
		expect(screen.getByRole('switch', { name: t('search.photo.vertical') })).toBeTruthy();
	});

	it('says that reading needs the server when it cannot be reached, with the read button off', async () => {
		vi.stubGlobal(
			'fetch',
			vi.fn(async () => {
				throw new TypeError('Failed to fetch');
			})
		);
		render(PhotoLookup, { props: { workspaceId: 3, language: 'ja' }, context: testContext().context });
		await choosePhoto();
		expect(await screen.findByText(t('search.photo.offlineText'))).toBeTruthy();
		expect(screen.getByRole('button', { name: t('search.photo.read') }).hasAttribute('disabled')).toBe(true);
	});

	it('keeps the capabilities that were on their way when the connection went (#765)', async () => {
		// The answer's headers are in; its body is still coming when the browser says it is offline.
		let finish: () => void = () => undefined;
		const body = new ReadableStream<Uint8Array>({
			start(controller) {
				finish = () => {
					controller.enqueue(new TextEncoder().encode(JSON.stringify(caps)));
					controller.close();
				};
			}
		});
		vi.stubGlobal(
			'fetch',
			vi.fn(async () => new Response(body, { status: 200 }))
		);
		const ctx = testContext();
		setAi(ctx.session, false);
		render(PhotoLookup, { props: { workspaceId: 3, language: 'ja' }, context: ctx.context });
		await vi.waitFor(() => expect(fetch).toHaveBeenCalledTimes(1));
		await Promise.resolve();
		ctx.app.offline.reportNetworkFailure();
		finish();
		await choosePhoto();
		// Reading still needs the server; the read itself says so. The button stays on.
		expect(await screen.findByText(t('search.photo.offlineNote'))).toBeTruthy();
		expect(screen.getByRole('button', { name: t('search.photo.read') }).hasAttribute('disabled')).toBe(false);
		expect(fetch).toHaveBeenCalledTimes(1);
	});
});
