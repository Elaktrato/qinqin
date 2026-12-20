import { describe, expect, it } from 'vitest';
import type { AppUpdateStatus } from '#lib/native/appUpdate.ts';
import { appUpdateAbout, appUpdateBanner, EXCERPT_MAX, notesExcerpt, plainNotes } from './appUpdateView';

// #731: what the notice and Settings → About say about the Android app's update, from the shell's status.

const READY: AppUpdateStatus = {
	enabled: true,
	installed: '0.14.0',
	checkedAt: Date.UTC(2027, 0, 10, 12),
	available: {
		version: '0.15.0',
		notes: '## Changed\n\n- **Russian.** A new [study language](https://example.org).\n- `Faster` sync.',
		page: 'https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0'
	},
	notice: true,
	phase: 'idle',
	progress: 0,
	error: null,
	canInstall: true
};

describe('the release notes as plain text', () => {
	it('drops the Markdown marks and empty lines', () => {
		expect(plainNotes(READY.available!.notes)).toEqual([
			'Changed',
			'• Russian. A new study language.',
			'• Faster sync.'
		]);
		expect(plainNotes('<b>bold</b> and <!-- note --> text\r\n1. first')).toEqual(['bold and text', '1. first']);
		expect(plainNotes('a <<script>script> b\n<!-- open')).toEqual(['a script b']);
		expect(plainNotes('<!-- one\ntwo -->\nAndroid < 8 and > 7')).toEqual(['Android 8 and 7']);
	});

	it('cuts the excerpt at a line end, or at a word with an ellipsis', () => {
		const lines = Array.from({ length: 20 }, (_, i) => `- line number ${i} of the release notes`);
		const excerpt = notesExcerpt(lines.join('\n'));
		expect(excerpt.length).toBeLessThanOrEqual(EXCERPT_MAX + 1);
		expect(excerpt.endsWith('…')).toBe(true);
		expect(
			excerpt
				.split('\n')
				.slice(0, -1)
				.every((l) => l.startsWith('• line number'))
		).toBe(true);
		const long = notesExcerpt('word '.repeat(200));
		expect(long.length).toBeLessThanOrEqual(EXCERPT_MAX + 1);
		expect(long.endsWith('word…')).toBe(true);
		expect(notesExcerpt('')).toBe('');
		expect(notesExcerpt('Short.')).toBe('Short.');
	});
});

describe('the notice', () => {
	it('names the version, shows the notes, offers Update and Later', () => {
		const b = appUpdateBanner(READY)!;
		expect(b.heading).toBe('Version 0.15.0 is ready');
		expect(b.lines).toEqual(['Changed\n• Russian. A new study language.\n• Faster sync.']);
		expect(b.action).toEqual({ label: 'Update', run: 'update' });
		expect(b.later).toBe('Later');
	});

	it('is absent without an update, after Later, and in a build that never checks', () => {
		expect(appUpdateBanner(null)).toBeNull();
		expect(appUpdateBanner({ ...READY, notice: false })).toBeNull();
		expect(appUpdateBanner({ ...READY, available: null, notice: false })).toBeNull();
	});

	it('asks for Android’s permission first', () => {
		const b = appUpdateBanner({ ...READY, canInstall: false })!;
		expect(b.lines.at(-1)).toBe('Android needs your permission for qinqin to install updates.');
		expect(b.action).toEqual({ label: 'Allow', run: 'allow' });
	});

	it('shows the download and the install prompt without a button', () => {
		const d = appUpdateBanner({ ...READY, phase: 'downloading', progress: 42 })!;
		expect(d.lines).toEqual(['Downloading… 42 %']);
		expect(d.action).toBeNull();
		expect(d.later).toBeNull();
		const i = appUpdateBanner({ ...READY, phase: 'installing' })!;
		expect(i.lines).toEqual(['Android asks you to confirm the update.']);
		expect(i.action).toBeNull();
	});

	it('says what failed and links the release page', () => {
		for (const [error, text] of [
			['sha', 'The downloaded file did not match its checksum, so it was not installed.'],
			['certificate', 'The downloaded file is not signed with qinqin’s key, so it was not installed.'],
			['network', 'The download did not finish. Check the connection, or get the update from the release page.']
		] as const) {
			const b = appUpdateBanner({ ...READY, error })!;
			expect(b.lines).toEqual([text]);
			expect(b.action).toEqual({ label: 'Release page', href: READY.available!.page });
			expect(b.later).toBe('Later');
		}
	});

	it('after a cancelled prompt offers Update again', () => {
		const b = appUpdateBanner({ ...READY, error: 'cancelled' })!;
		expect(b.lines.at(-1)).toBe('The update was not installed. You can try again.');
		expect(b.action).toEqual({ label: 'Update', run: 'update' });
	});
});

describe('Settings → About', () => {
	it('is absent in a build that never checks', () => {
		expect(appUpdateAbout(null)).toBeNull();
	});

	it('names a ready update with its Update action and notes', () => {
		const a = appUpdateAbout(READY)!;
		expect(a.label).toBe('Version 0.15.0 is ready');
		expect(a.action).toEqual({ label: 'Update', run: 'update' });
		expect(a.page).toBe(READY.available!.page);
		expect(a.enabled).toBe(true);
	});

	it('says up to date, not checked yet, or off', () => {
		const current = appUpdateAbout({ ...READY, available: null, notice: false })!;
		expect(current.label).toBe('qinqin 0.14.0');
		expect(current.sub).toMatch(/^Up to date\. Last checked /);
		expect(current.action).toBeNull();
		expect(appUpdateAbout({ ...READY, available: null, notice: false, checkedAt: null })!.sub).toBe(
			'Not checked yet.'
		);
		expect(appUpdateAbout({ ...READY, available: null, notice: false, enabled: false })!.sub).toBe(
			'Checks are off.'
		);
	});

	it('still offers the update after Later, and shows a failure', () => {
		expect(appUpdateAbout({ ...READY, notice: false })!.action).toEqual({ label: 'Update', run: 'update' });
		expect(appUpdateAbout({ ...READY, error: 'space' })!.sub).toBe(
			'There is not enough free space for the download.'
		);
	});
});
