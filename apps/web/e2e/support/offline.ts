// Offline dictionaries (#455) for the specs that go offline: a server that also holds the sample dictionaries
// zh-mini and ja-mini (plugins/samples; the default server has neither), and the steps that get a browser ready to
// work without a connection.

import { cpSync, mkdirSync, mkdtempSync } from 'node:fs';
import { join } from 'node:path';
import type { BrowserContext, Page, WorkerInfo } from '@playwright/test';
import { repoRoot } from './build';
import { expect, type Learner } from './fixtures';
import { startServer, type RunningServer } from './server';

/** A server called `name` seeded with only the two sample dictionaries: the other samples (courses, level lists) are not wanted. */
export async function startOfflineDictionaryServer(workerInfo: WorkerInfo, name: string): Promise<RunningServer> {
	mkdirSync(workerInfo.project.outputDir, { recursive: true });
	const seed = mkdtempSync(join(workerInfo.project.outputDir, 'offline-dictionary-packs-'));
	for (const pack of ['zh-mini', 'ja-mini'])
		cpSync(join(repoRoot, 'plugins', 'samples', pack), join(seed, pack), { recursive: true });
	return startServer(workerInfo.project.outputDir, name, { seed });
}

/** Every page of the context opens in the workspace of `language`. */
export async function useWorkspace(context: BrowserContext, learner: Learner, language: string): Promise<void> {
	await context.addInitScript(
		(id) => localStorage.setItem('qinqin.workspace', String(id)),
		learner.workspaces[language]
	);
}

/** Online: the worker takes control after a reload, then the app prepares for offline use (no cards yet). */
export async function prepareOffline(page: Page): Promise<void> {
	await page.goto('/');
	await page.evaluate(async () => {
		await navigator.serviceWorker.ready;
	});
	await page.reload();
	await expect.poll(() => page.evaluate(() => navigator.serviceWorker.controller !== null)).toBe(true);
	await page.goto('/settings?tab=about');
	await expect(page.getByText(/Offline: ready - 0 cards saved/)).toBeVisible({ timeout: 30_000 });
}

/** Online: Settings → Dictionaries keeps `name` on this device, and the switch says it is kept. */
export async function keepDictionary(page: Page, name: string): Promise<void> {
	await page.goto('/settings?tab=data');
	const keep = page.getByRole('switch', { name: new RegExp(name.replace(/[()]/g, '\\$&')) });
	await expect(keep).toBeVisible({ timeout: 30_000 });
	await expect(keep).toHaveAttribute('aria-checked', 'false');
	await keep.click();
	await expect(keep).toHaveAttribute('aria-checked', 'true');
	// The server builds the offline files at start; the download starts once they are ready.
	await expect(keep).toContainText(/Kept · /, { timeout: 60_000 });
}

/**
 * Waits until the server has built every offline file the learner sees: GET /api/offline/dictionaries lists at least
 * one dictionary, and every dictionary and stroke row is `ready` (none `building` or `failed`), so a screen drawn from
 * the catalogue shows the same rows in every run.
 */
export async function offlineCatalogueReady(learner: Learner): Promise<void> {
	await expect
		.poll(
			async () => {
				const catalogue = await learner.api.get<{
					dictionaries: { state: string }[];
					strokes: { state: string }[];
				}>('/api/offline/dictionaries');
				const rows = [...catalogue.dictionaries, ...catalogue.strokes];
				return catalogue.dictionaries.length > 0 && rows.every((r) => r.state === 'ready');
			},
			{ message: 'every offline dictionary and stroke file is ready', timeout: 60_000 }
		)
		.toBe(true);
}
