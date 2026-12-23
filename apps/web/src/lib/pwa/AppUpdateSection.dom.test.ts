// Settings → About, the Android app's own updates (#731): only in the app with an updater; the line, Update, the
// release notes and the switch.
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { AppUpdateStatus } from '#lib/native/appUpdate.ts';
import { testContext } from '#lib/testing/context.ts';
import AppUpdateSection from './AppUpdateSection.svelte';

const READY: AppUpdateStatus = {
	enabled: true,
	installed: '0.14.0',
	checkedAt: 1,
	available: { version: '0.15.0', notes: '', page: 'https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0' },
	notice: false,
	phase: 'idle',
	progress: 0,
	error: null,
	canInstall: true
};

afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
});

describe('AppUpdateSection', () => {
	it('shows nothing without an updater (a browser, an older app, a store build)', () => {
		const ctx = testContext();
		const { container } = render(AppUpdateSection, { context: ctx.context });
		expect(container.textContent?.trim()).toBe('');
	});

	it('names the new version after Later too, with Update, the notes and the switch', async () => {
		const ctx = testContext();
		const update = vi.spyOn(ctx.app.appUpdate, 'update').mockResolvedValue();
		const setEnabled = vi.spyOn(ctx.app.appUpdate, 'setEnabled').mockResolvedValue();
		ctx.app.appUpdate.status = READY;
		render(AppUpdateSection, { context: ctx.context });
		expect(screen.getByText('Version 0.15.0 is ready')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Update' }));
		expect(update).toHaveBeenCalledTimes(1);
		expect(screen.getByRole('link', { name: 'Release notes' }).getAttribute('href')).toBe(READY.available!.page);
		const sw = screen.getByRole('switch', { name: /Check for app updates/ });
		expect(sw.getAttribute('aria-checked')).toBe('true');
		await fireEvent.click(sw);
		expect(setEnabled).toHaveBeenCalledWith(false);
	});

	it('up to date: the version and when it was checked, no button', () => {
		const ctx = testContext();
		ctx.app.appUpdate.status = { ...READY, available: null };
		render(AppUpdateSection, { context: ctx.context });
		expect(screen.getByText('qinqin 0.14.0')).toBeTruthy();
		expect(screen.getByText(/^Up to date\. Last checked /)).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Update' })).toBeNull();
	});

	it('asks for Android’s permission with Allow', async () => {
		const ctx = testContext();
		const allow = vi.spyOn(ctx.app.appUpdate, 'allowInstalls').mockResolvedValue();
		ctx.app.appUpdate.status = { ...READY, canInstall: false };
		render(AppUpdateSection, { context: ctx.context });
		await fireEvent.click(screen.getByRole('button', { name: 'Allow' }));
		expect(allow).toHaveBeenCalledTimes(1);
	});
});
