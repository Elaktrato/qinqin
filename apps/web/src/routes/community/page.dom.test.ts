// /community, the Community place (#356): the community pages as tiles; Friends and Challenges follow `social`.
import { cleanup, render, screen, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import { testContext } from '#lib/testing/context.ts';
import Page from './+page.svelte';

afterEach(() => cleanup());

const names = () => within(screen.getByRole('list')).getAllByRole('link').map((a) => [a.textContent?.trim(), a.getAttribute('href')]);

describe('/community', () => {
	it('lists Friends, Groups, Challenges, Assigned to me, Shared journal and Announcements when social is allowed', () => {
		const ctx = testContext();
		Object.defineProperty(ctx.session.permissions, 'can', { value: () => true });
		render(Page, { context: ctx.context });
		expect(screen.getByRole('heading', { level: 1, name: 'Community' })).toBeTruthy();
		expect(names()).toEqual([
			['Friends', '/friends'],
			['Groups', '/groups'],
			['Challenges', '/challenges'],
			['Assigned to me', '/assignments'],
			['Shared journal', '/shared-journal'],
			['Announcements', '/announcements']
		]);
	});

	it('without social: no Friends and no Challenges', () => {
		const ctx = testContext();
		Object.defineProperty(ctx.session.permissions, 'can', { value: (key: string) => key !== 'social' });
		render(Page, { context: ctx.context });
		expect(names().map(([n]) => n)).toEqual(['Groups', 'Assigned to me', 'Shared journal', 'Announcements']);
	});
});
