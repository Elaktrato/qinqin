import { testContext, updateWorkspaces, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, waitFor } from '@testing-library/svelte';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { ReadingPitch } from '#lib/pitch/answer.ts';
import type { Workspace } from '#lib/api/types.ts';

const { getEntryPitch } = vi.hoisted(() => ({ getEntryPitch: vi.fn() }));
vi.mock('#lib/api/pitch.ts', async (original) => ({
	...(await original<typeof import('#lib/api/pitch.ts')>()),
	getEntryPitch
}));

import PitchAccentLine from './PitchAccentLine.svelte';
import EntryPitch from './EntryPitch.svelte';

const source = { packId: 'unidic-pitch', name: 'UniDic accent types', license: 'BSD-3-Clause' };
const hashi: ReadingPitch = {
	reading: 'はし',
	morae: ['は', 'し'],
	accents: [{ downstep: 2, kind: 'odaka', pattern: 'LHL' }],
	source
};
const sakura: ReadingPitch = {
	reading: 'さくら',
	morae: ['さ', 'く', 'ら'],
	accents: [{ downstep: 0, kind: 'heiban', pattern: 'LHHH' }],
	source
};
const ippai: ReadingPitch = {
	reading: 'いっぱい',
	morae: ['い', 'っ', 'ぱ', 'い'],
	accents: [
		{ downstep: 1, kind: 'atamadaka', pattern: 'HLLLL', tag: '副' },
		{ downstep: 0, kind: 'heiban', pattern: 'LHHHH', tag: '名' }
	],
	source
};

afterEach(cleanup);

describe('PitchAccentLine (#281)', () => {
	it('is one named image per accent, with the reading in kana, the kind and the drop', () => {
		const view = render(PitchAccentLine, { readings: [hashi, sakura] });
		const imgs = view.getAllByRole('img');
		expect(imgs.map((i) => i.getAttribute('aria-label'))).toEqual([
			'Pitch of はし: odaka, drops after mora 2',
			'Pitch of さくら: heiban, no drop'
		]);
		expect(view.getByRole('group', { name: 'Pitch accent' })).toBeTruthy();
	});

	it('draws the line over the high morae and the drop on the mora before the fall', () => {
		const view = render(PitchAccentLine, { readings: [hashi] });
		const morae = [...view.container.querySelectorAll('.mora')];
		expect(morae.map((m) => m.textContent)).toEqual(['は', 'し']);
		expect(morae.map((m) => m.classList.contains('high'))).toEqual([false, true]);
		expect(morae.map((m) => m.classList.contains('drop'))).toEqual([false, true]);
		expect(view.container.querySelector('.particle')?.classList.contains('high')).toBe(false);
	});

	it('runs a heiban line on to the particle', () => {
		const view = render(PitchAccentLine, { readings: [sakura] });
		expect(view.container.querySelector('.particle')?.classList.contains('high')).toBe(true);
		expect(view.container.querySelector('.drop')).toBeNull();
	});

	it('draws every accent of a reading with its tag, and names the tag', () => {
		const view = render(PitchAccentLine, { readings: [ippai] });
		expect(view.getAllByRole('img').map((i) => i.getAttribute('aria-label'))).toEqual([
			'Pitch of いっぱい (副): atamadaka, drops after mora 1',
			'Pitch of いっぱい (名): heiban, no drop'
		]);
		expect([...view.container.querySelectorAll('.tag')].map((t) => t.textContent)).toEqual(['副', '名']);
	});

	it('credits each source pack once', () => {
		const view = render(PitchAccentLine, { readings: [hashi, sakura] });
		expect([...view.container.querySelectorAll('.pitch-credit')].map((c) => c.textContent)).toEqual([
			'Pitch accent from UniDic accent types (BSD-3-Clause)'
		]);
		const bare = render(PitchAccentLine, { readings: [hashi], credit: false });
		expect(bare.container.querySelector('.pitch-credit')).toBeNull();
	});

	it('hides the kana from screen readers inside the named image (read once)', () => {
		const view = render(PitchAccentLine, { readings: [hashi] });
		const img = view.getByRole('img');
		expect(img.getAttribute('lang')).toBe('ja');
		for (const m of img.querySelectorAll('.mora, .particle')) expect(m.getAttribute('aria-hidden')).toBe('true');
	});

	it('draws nothing for no readings', () => {
		const view = render(PitchAccentLine, { readings: [] });
		expect(view.container.querySelector('[data-testid="pitch-lines"]')).toBeNull();
	});

	it('does not move and uses tokens only (reduced motion, themes, forced colours)', () => {
		const src = readFileSync(join(__dirname, 'PitchAccentLine.svelte'), 'utf8');
		expect(src).not.toMatch(/animation|transition|<animate/);
		const style = src.slice(src.indexOf('<style>'));
		expect(style).not.toMatch(/#[0-9a-f]{3,8}\b|rgb\(|hsl\(/i);
		expect(style).toMatch(/currentColor/);
	});
});

let ctx: TestContext;
function open(
	props: { entryId: number; language: string; reading?: string | null },
	settings: Record<string, unknown> = {}
) {
	ctx = testContext();
	const ws: Workspace = { id: 4, language: 'ja', name: '', settings, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	return render(EntryPitch, { props, context: ctx.context });
}

describe('EntryPitch (#281)', () => {
	beforeEach(() => {
		getEntryPitch.mockReset();
	});

	it("draws the entry's lines, asking once per entry for the session", async () => {
		getEntryPitch.mockResolvedValue([hashi]);
		const view = open({ entryId: 9, language: 'ja' });
		await view.findByRole('img', { name: 'Pitch of はし: odaka, drops after mora 2' });
		cleanup();
		const again = render(EntryPitch, { props: { entryId: 9, language: 'ja' }, context: ctx.context });
		await again.findByRole('img');
		expect(getEntryPitch).toHaveBeenCalledTimes(1);
	});

	it('asks nothing with the switch off', async () => {
		getEntryPitch.mockResolvedValue([hashi]);
		const view = open({ entryId: 9, language: 'ja' }, { visualAids: { pitchAccent: false } });
		await Promise.resolve();
		expect(getEntryPitch).not.toHaveBeenCalled();
		expect(view.queryByRole('img')).toBeNull();
	});

	it('asks nothing for a word that is not Japanese', async () => {
		const view = open({ entryId: 9, language: 'zh-Hans' });
		await Promise.resolve();
		expect(getEntryPitch).not.toHaveBeenCalled();
		expect(view.queryByRole('img')).toBeNull();
	});

	it('draws only the pinned reading of a card', async () => {
		getEntryPitch.mockResolvedValue([hashi, sakura]);
		const view = open({ entryId: 9, language: 'ja', reading: 'さくら' });
		await view.findByRole('img');
		expect(view.getAllByRole('img').map((i) => i.getAttribute('aria-label'))).toEqual([
			'Pitch of さくら: heiban, no drop'
		]);
	});

	it('shows no romaji, whether romaji is hidden or shown (hidden romanisation)', async () => {
		getEntryPitch.mockResolvedValue([hashi]);
		for (const romaji of ['never', 'always']) {
			const view = open({ entryId: 9, language: 'ja' }, { romanisation: { romaji } });
			const img = await view.findByRole('img');
			expect(img.textContent).not.toMatch(/[A-Za-z]/);
			expect(img.getAttribute('aria-label')).not.toMatch(/hashi/i);
			cleanup();
		}
	});

	it('shows nothing when the request fails', async () => {
		getEntryPitch.mockRejectedValue(new Error('offline'));
		const view = open({ entryId: 9, language: 'ja' });
		await waitFor(() => expect(getEntryPitch).toHaveBeenCalled());
		expect(view.queryByRole('img')).toBeNull();
	});
});
