import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import { testContext } from '#lib/testing/context.ts';

vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('#lib/api/branding.ts', async (real) => ({
	...(await real<typeof import('#lib/api/branding.ts')>()),
	getLegalPage: vi.fn(),
	acceptTerms: vi.fn()
}));

import { goto } from '$app/navigation';
import { acceptTerms, getLegalPage } from '#lib/api/branding.ts';
import TermsAcceptScreen from './TermsAcceptScreen.svelte';

// The terms screen (#339): accepting frees the session, and so does an administrator who stopped asking meanwhile.

const page = {
	kind: 'terms',
	lang: 'en',
	body: '# Terms\n\nBe kind.',
	updatedAt: '2026-12-15T00:00:00Z',
	langs: ['en'],
	version: 2
};

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

async function shown() {
	const ctx = testContext();
	const loadMe = vi.spyOn(ctx.app.auth, 'loadMe').mockResolvedValue(undefined as never);
	vi.mocked(getLegalPage).mockResolvedValue(page as never);
	render(TermsAcceptScreen, { context: ctx.context });
	expect(await screen.findByText('Be kind.')).toBeTruthy();
	return loadMe;
}

describe('TermsAcceptScreen', () => {
	it('accepts the version shown and enters the app', async () => {
		const loadMe = await shown();
		vi.mocked(acceptTerms).mockResolvedValue(undefined as never);
		await fireEvent.click(screen.getByRole('button', { name: 'Accept and continue' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/', { replace: true }));
		expect(acceptTerms).toHaveBeenCalledWith(2);
		expect(loadMe).toHaveBeenCalled();
	});

	it('enters the app when the server no longer asks for the terms', async () => {
		const loadMe = await shown();
		vi.mocked(acceptTerms).mockRejectedValue(
			new ApiError(409, JSON.stringify({ error: 'terms_not_required', message: 'x' }))
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Accept and continue' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/', { replace: true }));
		expect(loadMe).toHaveBeenCalled();
		expect(screen.queryByRole('alert')).toBeNull();
	});
});
