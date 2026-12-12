// The shared pieces of the screenshot specs (#402): the clock and seed, the two widths, the bundled themes, the
// worker's learner `mei` and how a theme is painted. Not a spec itself; baselines.spec.ts and offline.spec.ts use it.
// A shot's PNG path is the project's snapshotPathTemplate ({testDir}/baselines/{arg}{ext}): theme and screen only,
// never the spec's file name, so a shot keeps its baseline whichever spec takes it.

import { readFileSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import { Api, login, sessionState } from '../support/api';
import { repoRoot } from '../support/build';
import { test as base, type Learner } from '../support/fixtures';
import { PHONE } from '../support/layout';

/** The instant every page's clock starts at (a Tuesday morning in UTC, the suite's time zone). */
export const NOW = new Date('2026-12-01T09:30:00Z');
export const SEED = 402;

/** The widths: the phone the suite guards (360 px) and a desktop. */
export const WIDTHS = {
	phone: { viewport: PHONE, isMobile: true, hasTouch: true },
	desktop: { viewport: { width: 1280, height: 800 }, isMobile: false, hasTouch: false }
} as const;
export type Width = keyof typeof WIDTHS;

export interface Theme {
	id: string;
	scheme: 'light' | 'dark';
}

/** The bundled themes (server/internal/themes/builtin/<pack>/themes.json), pack by pack in name order. */
function bundledPacks(): { pack: string; themes: Theme[] }[] {
	const dir = join(repoRoot, 'server', 'internal', 'themes', 'builtin');
	return readdirSync(dir, { withFileTypes: true })
		.filter((d) => d.isDirectory())
		.map((d) => d.name)
		.sort()
		.map((pack) => ({ pack, themes: JSON.parse(readFileSync(join(dir, pack, 'themes.json'), 'utf8')) as Theme[] }));
}

const packs = bundledPacks();
const all = packs.flatMap((p) => p.themes);
const theme = (id: string): Theme => {
	const t = all.find((x) => x.id === id);
	if (!t) throw new Error(`no bundled theme ${id}`);
	return t;
};
/** qinqin Day and Night: every core screen. */
export const MAIN = [theme('qinqin-day'), theme('qinqin-night')];
/** Home only: the qinqin pack's other themes, and the first theme of every other bundled pack. */
export const PACKS = packs.flatMap((p) =>
	p.pack === 'qinqin' ? p.themes.filter((t) => !MAIN.includes(t)) : p.themes.slice(0, 1)
);

/** One learner per worker, always called `mei`: a name on screen is the same in every run. */
export const test = base.extend<Record<never, never>, { baselineLearner: Learner }>({
	baselineLearner: [
		async ({ server, admin }, use) => {
			const username = 'mei';
			const password = 'baseline-Passw0rd!';
			await admin.post('/api/auth/register', { username, password });
			const api = new Api(server.url, await login(server.url, username, password));
			const list = await api.get<{ id: number; language: string }[]>('/api/workspaces');
			const workspaces = Object.fromEntries(list.map((w) => [w.language, w.id]));
			const entryId = async (language: string, written: string) => {
				const hits = await api.get<{ id: number; written: string }[]>(
					`/api/search?q=${encodeURIComponent(written)}&lang=${language}`
				);
				const hit = hits.find((h) => h.written === written);
				if (!hit) throw new Error(`no ${language} entry ${written} in the fixture packs`);
				return hit.id;
			};
			const browserState = await sessionState(server.url, username, password);
			await use({ username, password, api, workspaces, entryId, browserState });
		},
		{ scope: 'worker' }
	],
	learner: async ({ baselineLearner }, use) => {
		await use(baselineLearner);
	}
});

/** Paints `t` through the person's appearance row: its scheme's slot holds it and the mode follows the scheme. */
export async function useTheme(learner: Learner, t: Theme): Promise<void> {
	await learner.api.call('PUT', '/api/rows/appearance', {
		version: 1,
		mode: t.scheme,
		[t.scheme]: { theme: t.id, accent: null }
	});
}
