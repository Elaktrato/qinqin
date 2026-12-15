import { describe, expect, it, vi } from 'vitest';

// A chunk that cannot be fetched (offline, or the version that named it was replaced by a deploy).
vi.mock('#lib/settings/SettingsAbout.svelte', () => {
	throw new TypeError('Failed to fetch dynamically imported module');
});

import { load } from './+page.ts';

const at = (href: string) => load({ url: new URL(href, 'http://localhost') } as Parameters<typeof load>[0]);

describe('the Settings load', () => {
	it('brings the open screen with the route; the list loads none', async () => {
		expect(await at('/settings')).toEqual({ loaded: null });
		expect(await at('/settings?tab=nope')).toEqual({ loaded: null });
		const data = (await at('/settings?tab=workspaces#new-workspace')) as { loaded: { screen: string } };
		expect(data.loaded.screen).toBe('workspaces');
	});

	it('fails the navigation when a chunk cannot be fetched, so SvelteKit reloads after a deploy or shows Reload', async () => {
		await expect(at('/settings?tab=about')).rejects.toThrow();
	});
});
