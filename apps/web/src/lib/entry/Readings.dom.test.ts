import { cleanup, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Reading, Workspace } from '#lib/api/types.ts';
import type { AudioClip } from '#lib/api/audio.ts';
import { testContext } from '#lib/testing/context.ts';

vi.mock('#lib/components/PlayButton.svelte', async () => ({
	default: (await import('./testing/PlayButtonStub.svelte')).default
}));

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
		const ws: Workspace = {
			id: 1,
			language: 'zh',
			name: '',
			settings: { romanisation: { pinyin: 'never' } },
			updatedAt: 't'
		};
		let answer: (list: Workspace[]) => void = () => {};
		const ctx = testContext({
			routes: { 'GET /api/workspaces': () => new Promise<Workspace[]>((resolve) => (answer = resolve)) }
		});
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

// The readings as a table (owner request 2026-12-08): one row per reading type, its label once in the row header,
// then every value of that type in reading order, joined by the list separator of the reading's script.
describe('Readings as a table', () => {
	const signedOut = () => testContext({ user: null }).context;
	const rows = (): HTMLTableRowElement[] =>
		within(screen.getByRole('table', { name: 'Readings' })).getAllByRole('row');
	const cellText = (row: HTMLElement): string =>
		(row.querySelector('td')?.textContent ?? '').replace(/\s+/g, ' ').trim();

	it("groups a character's on and kun readings into one row each, the label once", () => {
		const gun = [
			{ type: 'on', value: 'グン', ord: 0 },
			{ type: 'kun', value: 'む.れる', ord: 1 },
			{ type: 'kun', value: 'む.れ', ord: 2 },
			{ type: 'kun', value: 'むら', ord: 3 },
			{ type: 'kun', value: 'むら.がる', ord: 4 }
		] as Reading[];
		render(Readings, { props: { readings: gun, language: 'ja' }, context: signedOut() });
		const [on, kun, ...rest] = rows();
		expect(rest).toHaveLength(0);
		expect(within(on).getByRole('rowheader').textContent).toBe('On');
		expect(cellText(on)).toBe('グン');
		expect(within(kun).getByRole('rowheader').textContent).toBe('Kun');
		expect(cellText(kun)).toBe('む.れる、む.れ、むら、むら.がる');
		// Each value carries the reading's language; the label inherits the interface's.
		const values = [...kun.querySelectorAll('td .reading')].map((el) => [el.getAttribute('lang'), el.textContent]);
		expect(values).toEqual([
			['ja', 'む.れる'],
			['ja', 'む.れ'],
			['ja', 'むら'],
			['ja', 'むら.がる']
		]);
		expect(within(kun).getByRole('rowheader').hasAttribute('lang')).toBe(false);
		expect(text()).not.toContain('Kun: ');
	});

	it('keeps the reading order (ord), whatever order the readings arrive in', () => {
		const mixed = [
			{ type: 'kun', value: 'むら', ord: 2 },
			{ type: 'on', value: 'グン', ord: 0 },
			{ type: 'kun', value: 'む.れる', ord: 1 }
		] as Reading[];
		render(Readings, { props: { readings: mixed, language: 'ja' }, context: signedOut() });
		expect(rows().map((row) => cellText(row))).toEqual(['グン', 'む.れる、むら']);
	});

	it("shows a word's pinyin and zhuyin in a row each, Latin values joined with a comma", () => {
		const hang = [
			{ type: 'pinyin', value: 'xíng', plain: 'xing2', ord: 0 },
			{ type: 'bopomofo', value: 'ㄒㄧㄥˊ', plain: '', ord: 1 },
			{ type: 'pinyin', value: 'háng', plain: 'hang2', ord: 2 },
			{ type: 'bopomofo', value: 'ㄏㄤˊ', plain: '', ord: 3 }
		] as Reading[];
		render(Readings, { props: { readings: hang, language: 'zh' }, context: signedOut() });
		const [pinyin, zhuyin] = rows();
		expect(within(pinyin).getByRole('rowheader').textContent).toBe('Pinyin');
		expect(cellText(pinyin)).toBe('xíng, háng');
		expect(pinyin.querySelector('td .reading')?.getAttribute('lang')).toBe('zh-Latn-pinyin');
		expect(within(zhuyin).getByRole('rowheader').textContent).toBe('Bopomofo');
		expect(cellText(zhuyin)).toBe('ㄒㄧㄥˊ、ㄏㄤˊ');
		expect(zhuyin.querySelector('td .reading')?.getAttribute('lang')).toBe('zh-Bopo');
	});

	it("shows a Japanese word's kana in a Kana row", () => {
		const kana = [{ type: 'kana', value: 'がっこう', ord: 0 }] as Reading[];
		render(Readings, { props: { readings: kana, language: 'ja' }, context: signedOut() });
		const [row] = rows();
		expect(within(row).getByRole('rowheader').textContent).toBe('Kana');
		expect(cellText(row)).toBe('がっこう');
	});

	it('gives a pack-defined type without a label its values across the row', () => {
		const custom = [{ type: 'jyutping', value: 'hang4', ord: 0 }] as Reading[];
		render(Readings, { props: { readings: custom, language: 'zh' }, context: signedOut() });
		const [row] = rows();
		expect(within(row).queryByRole('rowheader')).toBeNull();
		expect(row.querySelector('td')?.getAttribute('colspan')).toBe('2');
		expect(cellText(row)).toBe('hang4');
	});

	it('leaves out the row of a hidden romanisation (#284)', () => {
		const ctx = testContext();
		const ws: Workspace = {
			id: 1,
			language: 'zh',
			name: '',
			settings: { romanisation: { pinyin: 'never' } },
			updatedAt: 't'
		};
		ctx.session.workspaces.set({ list: [ws], current: ws }, true);
		render(Readings, { props: { readings, language: 'zh' }, context: ctx.context });
		const all = rows();
		expect(all).toHaveLength(1);
		expect(within(all[0]).getByRole('rowheader').textContent).toBe('Bopomofo');
		expect(text()).not.toContain('Pinyin');
		expect(text()).not.toContain('nǐ hǎo');
	});

	it('renders nothing when every reading is hidden', () => {
		const ctx = testContext();
		const ws: Workspace = {
			id: 1,
			language: 'zh',
			name: '',
			settings: { romanisation: { pinyin: 'never', bopomofo: 'never' } },
			updatedAt: 't'
		};
		ctx.session.workspaces.set({ list: [ws], current: ws }, true);
		render(Readings, { props: { readings, language: 'zh' }, context: ctx.context });
		expect(screen.queryByRole('table')).toBeNull();
	});

	it('keeps a play button after each pinyin value, with the clips aligned to the sorted readings', () => {
		const clip = (n: string): AudioClip => ({
			url: `/api/audio/clips/${n}.opus`,
			packId: 'p',
			license: '',
			attribution: '',
			source: ''
		});
		// Out of order on purpose: the audio is aligned with the readings sorted by ord.
		const hang = [
			{ type: 'pinyin', value: 'háng', plain: 'hang2', ord: 2 },
			{ type: 'bopomofo', value: 'ㄒㄧㄥˊ', plain: '', ord: 1 },
			{ type: 'pinyin', value: 'xíng', plain: 'xing2', ord: 0 }
		] as Reading[];
		const slots: Record<number, AudioClip[] | null> = { 0: [clip('xing')], 1: null, 2: [clip('hang')] };
		const audioFor = (reading: Reading, index: number): AudioClip[] | null => {
			expect(reading.type).toBe('pinyin');
			return slots[index];
		};
		render(Readings, {
			props: { readings: hang, language: 'zh', lang: 'zh', word: '行', audioFor },
			context: signedOut()
		});
		const [pinyin, zhuyin] = rows();
		const buttons = within(pinyin).getAllByRole('button');
		expect(buttons.map((b) => [b.getAttribute('aria-label'), b.dataset.clips, b.dataset.lang])).toEqual([
			['行 (xíng)', '/api/audio/clips/xing.opus', 'zh'],
			['行 (háng)', '/api/audio/clips/hang.opus', 'zh']
		]);
		// Each button sits right after its own value, before the separator.
		const xing = pinyin.querySelector('td .reading');
		expect(xing?.textContent).toBe('xíng');
		expect(xing?.closest('.value')?.querySelector('button')).toBe(buttons[0]);
		expect(within(zhuyin).queryAllByRole('button')).toHaveLength(0);
	});

	it('shows no play button without audio', () => {
		render(Readings, { props: { readings, language: 'zh' }, context: signedOut() });
		expect(screen.queryAllByRole('button')).toHaveLength(0);
	});
});
