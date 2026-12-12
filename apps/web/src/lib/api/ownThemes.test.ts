import { afterEach, describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../docs/contracts/themes/own-themes.json';
import {
	deleteOwnTheme,
	importThemeFile,
	listOwnThemes,
	parseImported,
	parseOwnThemes,
	saveOwnTheme,
	themeFileForm
} from './ownThemes';
import type { Theme } from '#lib/theme/types.ts';

const { family: _family, ...valid } = fixture.parse[0].in as unknown as Theme;
void _family;

function answer(body: unknown, status = 200) {
	return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
}

afterEach(() => vi.unstubAllGlobals());

describe('parseOwnThemes', () => {
	it('keeps personal themes, marks them own and drops broken or foreign ones', () => {
		const injected = {
			...valid,
			id: 'own-bad',
			colors: { ...valid.colors, panel: 'url(https://tracker.example/x)' }
		};
		const out = parseOwnThemes({
			themes: [{ ...valid, packId: 'x', builtin: true }, injected, { ...valid, id: 'nord' }, valid],
			limit: 32
		});
		expect(out.limit).toBe(32);
		expect(out.themes.map((t) => t.id)).toEqual(['own-sunset']);
		expect(out.themes[0]).toMatchObject({ own: true, builtin: false, packId: '' });
	});

	it('reads anything else as no themes', () => {
		expect(parseOwnThemes(null)).toEqual({ themes: [], limit: 0 });
		expect(parseOwnThemes({ themes: 'x', limit: -1 })).toEqual({ themes: [], limit: 0 });
	});
});

describe('parseImported', () => {
	it('reads a draft in the theme file form, as the server answers it', () => {
		const out = parseImported({ themes: [{ theme: { ...valid }, checks: [], blocking: [] }] });
		expect(out.map((d) => d.theme.id)).toEqual(['own-sunset']);
	});

	it('measures each draft and drops what is not a personal theme', () => {
		const security = fixture.security.map((c) => ({ theme: c.in }));
		const weak = { ...valid, id: 'own-weak', colors: { ...valid.colors, text: valid.colors.panel } };
		const out = parseImported({ themes: [{ theme: valid }, ...security, { theme: weak }] });
		expect(out.map((d) => d.theme.id)).toEqual(['own-sunset', 'own-weak']);
		expect(out[0].checks).toHaveLength(13); // ten fixed, on-accent, two accents
		expect(out[0].blocking).toEqual([]);
		expect(out[1].blocking.map((c) => `${c.fg}/${c.bg}`)).toEqual(['text/panel', 'text/chrome']);
	});
});

describe('the routes', () => {
	it('lists, saves only the theme members, deletes and imports', async () => {
		const calls: { url: string; init: RequestInit }[] = [];
		vi.stubGlobal(
			'fetch',
			vi.fn(async (url: string, init: RequestInit) => {
				calls.push({ url, init });
				if (url.endsWith('/import')) return answer({ themes: [{ theme: valid }] });
				if (init.method === 'DELETE') return new Response(null, { status: 204 });
				if (init.method === 'PUT') return answer({ ...valid, own: true }, 201);
				return answer({ themes: [valid], limit: 32 });
			})
		);
		expect((await listOwnThemes()).themes).toHaveLength(1);
		await saveOwnTheme({ ...valid, packId: 'x', builtin: false, own: true } as Theme);
		const put = calls.find((c) => c.init.method === 'PUT')!;
		expect(put.url).toBe('/api/themes/own/own-sunset');
		expect(Object.keys(JSON.parse(String(put.init.body))).sort()).toEqual([
			'accents',
			'colors',
			'defaultAccent',
			'id',
			'name',
			'scheme'
		]);
		await deleteOwnTheme('own-sunset');
		expect(calls.at(-1)!.url).toBe('/api/themes/own/own-sunset');
		const drafts = await importThemeFile(new Blob(['[]'], { type: 'application/json' }));
		expect(drafts.map((d) => d.theme.id)).toEqual(['own-sunset']);
		expect(calls.at(-1)!.init.body).toBeInstanceOf(FormData);
	});

	it('keeps a family and nothing else in the file form', () => {
		expect(themeFileForm({ ...valid, family: 'Mine' }).family).toBe('Mine');
		expect('family' in themeFileForm(valid)).toBe(false);
	});
});
