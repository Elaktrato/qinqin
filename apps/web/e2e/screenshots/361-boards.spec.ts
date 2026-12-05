// TEMPORARY (#361, not committed): the board screenshots in qinqin Day and Night at phone width.
import { test, expect } from '../support/fixtures';
import { PHONE } from '../support/layout';

const OUT = '../../docs/superpowers/screenshots/v0.11.0/361';
test.use({ viewport: PHONE, isMobile: true, hasTouch: true, deviceScaleFactor: 1 });

const THEMES = [
	{ id: 'qinqin-day', scheme: 'light', name: 'day' },
	{ id: 'qinqin-night', scheme: 'dark', name: 'night' }
] as const;

for (const t of THEMES) {
	test(`boards ${t.name}`, async ({ page, learner }) => {
		await learner.api.call('PUT', '/api/rows/appearance', { version: 1, mode: t.scheme, [t.scheme]: { theme: t.id, accent: null } });
		await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.zh);
		const char = await learner.entryId('zh', '学');
		const word = await learner.entryId('zh', '学习');
		const boards: [string, string, string][] = [
			['Dictionary', `/search?q=${encodeURIComponent('xue')}`, 'Characters'],
			['DictionaryWords', `/search?q=${encodeURIComponent('xuexi')}`, 'Words'],
			['DictionaryPart', `/search?q=${encodeURIComponent('学')}`, 'Characters'],
			['Entry', `/entry/${word}`, '学习'],
			['Character', `/entry/${char}`, '学'],
			['CharStats', `/entry/${char}/stats`, 'Stats for 学']
		];
		for (const [name, path, heading] of boards) {
			await page.goto(path);
			await expect(page.getByRole('heading', { name: new RegExp(heading) }).first()).toBeAttached();
			await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
			await page.waitForLoadState('networkidle');
			await page.screenshot({ path: `${OUT}/${name}.${t.name}.png`, fullPage: true });
		}
	});
}
