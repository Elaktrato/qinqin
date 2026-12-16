import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { testContext, newSession, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import SpeakingSettings from './SpeakingSettings.svelte';

let ctx: TestContext;

beforeEach(() => {
	globalThis.localStorage?.clear();
	ctx = testContext({ deps: { indexedDB: new IDBFactory() } });
});
afterEach(cleanup);

const keep = () => screen.getByRole('switch', { name: /Keep my recordings/ });

describe('Settings → Sound and speaking: Speaking (#136, SettingsSound)', () => {
	it('shows the microphone state and that recordings stay on this device; Keep is off by default', () => {
		render(SpeakingSettings, { props: { permission: 'granted' }, context: ctx.context });
		expect(screen.getByRole('heading', { name: 'Speaking' })).toBeTruthy();
		expect(screen.getByText('Microphone')).toBeTruthy();
		expect(screen.getByText('Allowed')).toBeTruthy();
		expect(
			screen.getByText('Recordings stay on this device unless you check whether one was understood')
		).toBeTruthy();
		expect(keep().getAttribute('aria-checked')).toBe('false');
	});

	it('How strict: Normal by default, said to be a guide; a pick holds for this person on this device', async () => {
		render(SpeakingSettings, { props: { permission: 'granted' }, context: ctx.context });
		const group = screen.getByRole('radiogroup', { name: 'How strict' });
		expect(group.getAttribute('aria-describedby')).toBeTruthy();
		expect(document.getElementById(group.getAttribute('aria-describedby')!)?.textContent).toBe(
			'The feedback is only a guide. You grade yourself.'
		);
		const radios = screen.getAllByRole('radio');
		expect(radios.map((r) => r.textContent?.trim())).toEqual(['Easy', 'Normal', 'Strict']);
		expect(screen.getByRole('radio', { name: 'Normal' }).getAttribute('aria-checked')).toBe('true');
		expect(ctx.session.speakingStrictness.level).toBe('normal');
		await fireEvent.click(screen.getByRole('radio', { name: 'Strict' }));
		expect(ctx.session.speakingStrictness.level).toBe('strict');
		expect(screen.getByRole('radio', { name: 'Strict' }).getAttribute('aria-checked')).toBe('true');
	});

	it('a microphone not asked for yet says when it will be', () => {
		render(SpeakingSettings, { props: { permission: 'prompt' }, context: ctx.context });
		expect(screen.getByText('Asked the first time you record')).toBeTruthy();
	});

	it('turns keeping on for this person on this device', async () => {
		render(SpeakingSettings, { props: { permission: 'granted' }, context: ctx.context });
		await fireEvent.click(keep());
		expect(keep().getAttribute('aria-checked')).toBe('true');
		expect(ctx.session.recordings.on).toBe(true);
	});

	it('turning it off with takes kept asks first, then deletes them', async () => {
		await ctx.session.recordings.setOn(true);
		await ctx.session.recordings.store!.keep(
			{ workspace: 1, entryId: 2 },
			new Blob(['a']),
			new Date('2026-12-01T00:00:00Z')
		);
		render(SpeakingSettings, { props: { permission: 'granted' }, context: ctx.context });
		await waitFor(() => expect(keep().textContent).toContain('1 kept'));
		await fireEvent.click(keep());
		expect(await screen.findByText('Delete your kept recordings?')).toBeTruthy();
		expect(ctx.session.recordings.on).toBe(true);
		await fireEvent.click(screen.getByRole('button', { name: 'Turn off and delete' }));
		await waitFor(() => expect(keep().getAttribute('aria-checked')).toBe('false'));
		expect(ctx.session.recordings.on).toBe(false);
		expect(await ctx.session.recordings.store!.count()).toBe(0);
	});

	it('signing out deletes the kept takes of that person', async () => {
		const recordings = ctx.session.recordings;
		await recordings.setOn(true);
		await recordings.store!.keep({ workspace: 1, entryId: 2 }, new Blob(['a']), new Date('2026-12-01T00:00:00Z'));
		newSession(ctx, 'signOut');
		await waitFor(async () => expect(await ctx.session.recordings.store!.count()).toBe(0));
		expect(ctx.session.recordings.on).toBe(false);
	});
});
