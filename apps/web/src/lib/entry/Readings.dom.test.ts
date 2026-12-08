import { cleanup, render, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Reading, Workspace } from '#lib/api/types.ts';
import { testContext } from '#lib/testing/context.ts';

vi.mock('#lib/components/PlayButton.svelte', () => ({ default: () => ({}) }));

import Readings from './Readings.svelte';

// Hidden romanisation (#284): a page can paint before the workspace list (and with it the romanisation setting) has
// arrived. Until then no romanisation shows: a learner who chose Never must not see it, even for a moment.
const readings: Reading[] = [
	{ type: 'pinyin', value: 'nǐ hǎo', plain: 'ni hao', ord: 0 },
	{ type: 'bopomofo', value: 'ㄋㄧˇ ㄏㄠˇ', plain: 'ㄋㄧˇ ㄏㄠˇ', ord: 1 }
] as Reading[];

afterEach(cleanup);

const text = (): string => (document.body.textContent ?? '').replace(/\s+/g, ' ');

describe('Readings and the romanisation setting', () => {
	it('shows no romanisation while the workspace list is loading, then follows the setting', async () => {
		const ws: Workspace = { id: 1, language: 'zh', name: '', settings: { romanisation: { pinyin: 'never' } }, updatedAt: 't' };
		let answer: (list: Workspace[]) => void = () => {};
		const ctx = testContext({ routes: { 'GET /api/workspaces': () => new Promise<Workspace[]>((resolve) => (answer = resolve)) } });
		const loading = ctx.session.workspaces.load();
		render(Readings, { props: { readings, language: 'zh' }, context: ctx.context });
		expect(ctx.session.workspaces.loading).toBe(true);
		expect(text()).not.toContain('nǐ hǎo');
		expect(text()).not.toContain('ㄋㄧˇ');

		answer([ws]);
		await loading;
		expect(ctx.session.workspaces.loading).toBe(false);
		await waitFor(() => expect(text()).toContain('ㄋㄧˇ'));
		expect(text()).not.toContain('nǐ hǎo');
	});

	it('a failed list load does not keep the readings hidden', async () => {
		const ctx = testContext({ routes: { 'GET /api/workspaces': () => Promise.reject(new Error('offline')) } });
		await ctx.session.workspaces.load().catch(() => undefined);
		render(Readings, { props: { readings, language: 'zh' }, context: ctx.context });
		expect(ctx.session.workspaces.loading).toBe(false);
		expect(text()).toContain('nǐ hǎo');
	});

	it('shows every reading once the workspaces loaded with the defaults', async () => {
		const ctx = testContext();
		const ws: Workspace = { id: 1, language: 'zh', name: '', settings: {}, updatedAt: 't' };
		ctx.session.workspaces.set({ list: [ws], current: ws }, true);
		render(Readings, { props: { readings, language: 'zh' }, context: ctx.context });
		expect(text()).toContain('nǐ hǎo');
		expect(text()).toContain('ㄋㄧˇ');
	});

	it('shows every reading signed out (the defaults)', () => {
		const ctx = testContext({ user: null });
		render(Readings, { props: { readings, language: 'zh' }, context: ctx.context });
		expect(text()).toContain('nǐ hǎo');
	});
});
