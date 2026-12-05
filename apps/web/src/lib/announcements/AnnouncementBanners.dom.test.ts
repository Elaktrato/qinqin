import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import { testContext } from '#lib/testing/context.ts';
import AnnouncementBanners from './AnnouncementBanners.svelte';

afterEach(cleanup);

const base = { lang: 'en', translations: [], endsAt: null, active: true, dismissed: false, body: 'Body https://example.org' };

describe('AnnouncementBanners', () => {
	it('shows active, undismissed announcements, important first, and dismisses per user', async () => {
		const calls: string[] = [];
		const ctx = testContext({
			routes: {
				'GET /api/announcements': {
					announcements: [
						{ ...base, id: 1, group: { id: 3, name: 'Class 3B' }, severity: 'info', title: 'Homework', startsAt: '2026-12-01T12:00:00Z' },
						{ ...base, id: 2, group: null, severity: 'important', title: 'Maintenance', startsAt: '2026-12-01T09:00:00Z' },
						{ ...base, id: 3, group: null, severity: 'info', title: 'Old', startsAt: '2026-11-01T09:00:00Z', dismissed: true }
					]
				},
				'POST /api/announcements/1/dismiss': (_b: unknown, path: string) => void calls.push(path)
			}
		});
		await ctx.session.announcements.load();
		render(AnnouncementBanners, { props: { session: ctx.session }, context: ctx.context });
		const regions = screen.getAllByRole('region');
		expect(regions.map((r) => r.getAttribute('aria-label'))).toEqual(['Announcement: Maintenance', 'Announcement: Homework']);
		expect(screen.getByText('From Class 3B')).toBeTruthy();
		expect(screen.queryByText('Old')).toBeNull();
		expect(screen.getAllByRole('link')[0].getAttribute('href')).toBe('https://example.org');
		await fireEvent.click(screen.getByRole('button', { name: 'Dismiss “Homework”' }));
		await waitFor(() => expect(screen.getAllByRole('region').length).toBe(1));
		expect(calls).toEqual(['/api/announcements/1/dismiss']);
	});
});
