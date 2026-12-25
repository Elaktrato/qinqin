// AI voices (#301), on a 360 px phone, with the server's fake provider and the learner's own key: Settings →
// Workspaces → Audio has the AI voice switched off by default; switching it on picks the provider with voices, says
// what is sent and kept, plays a sample (made once, then from the cache) and clears the AI audio. A listening card on
// a device without a voice speaks with the AI voice instead of saying it has no sound. Without an AI key the AI voice
// is not offered at all.

import type { Page } from '@playwright/test';
import { expect, seedRandom, test, type Learner } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { addCards } from '../support/study';
import { fakeVoice } from '../support/voice';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

interface Usage {
	bytes: number;
	clips: number;
	capBytes: number;
}

const usage = (learner: Learner) => learner.api.get<Usage>('/api/ai/speech');

/** The aiVoice setting the server holds for the workspace Settings showed (the only one that has one). */
async function aiVoiceSetting(learner: Learner): Promise<unknown> {
	const list = await learner.api.get<{ id: number; settings: Record<string, unknown> | null }[]>('/api/workspaces');
	return list.map((w) => w.settings?.aiVoice).find((v) => v !== undefined);
}

async function openAudioSettings(page: Page): Promise<void> {
	await page.goto('/settings?tab=sound');
	await expect(page.getByRole('heading', { name: 'AI voice' })).toBeVisible();
}

test('the AI voice is off by default; switched on it plays a sample from the learner’s key and clears its audio', async ({
	page,
	learner
}) => {
	await learner.api.call('PUT', '/api/ai/keys/openai', { key: 'sk-fake-good-key-e2e301' });
	await openAudioSettings(page);
	const toggle = page.getByRole('checkbox', { name: 'Use an AI voice where there is no recording' });
	await expect(toggle).toBeEnabled();
	await expect(toggle).not.toBeChecked();
	await expect(page.getByRole('combobox', { name: 'Provider' })).toHaveCount(0);
	await expect(page.getByText(/Made by AI/)).toBeVisible();
	await expectNoSidewaysScroll(page, 'the AI voice settings, off');

	await toggle.click();
	await expect(page.getByRole('combobox', { name: 'Provider' })).toHaveValue('openai');
	await expect(page.getByRole('combobox', { name: 'Voice' })).toHaveValue('coral');
	await expect(
		page.getByText(
			'Only the text to be spoken is sent to OpenAI, with your key. Nothing else about you or your study is sent.'
		)
	).toBeVisible();
	await expectNoSidewaysScroll(page, 'the AI voice settings, on');
	// The switch reaches the server with the workspace's settings.
	await expect.poll(() => aiVoiceSetting(learner)).toMatchObject({ enabled: true, provider: 'openai' });

	await page.getByRole('combobox', { name: 'Voice' }).selectOption('nova');
	await expect.poll(() => aiVoiceSetting(learner)).toMatchObject({ voice: 'nova' });

	// Listen: the sample is made once with the learner's key, then the server answers it from the cache.
	await page.getByRole('button', { name: 'Listen' }).click();
	await expect.poll(async () => (await usage(learner)).clips).toBe(1);
	await expect(
		page.getByText(/^AI audio stored on this server for your account: [\d.]+ (B|kB|MB) of 200 MB$/)
	).toBeVisible();
	await expect(page.getByRole('button', { name: 'Listen' })).toBeEnabled();
	await page.getByRole('button', { name: 'Listen' }).click();
	await expect(page.getByRole('button', { name: 'Listen' })).toBeEnabled();
	expect((await usage(learner)).clips).toBe(1);

	await page.getByRole('button', { name: 'Clear AI audio' }).click();
	await expect(page.getByRole('status').filter({ hasText: 'AI audio cleared.' })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Clear AI audio' })).toHaveCount(0);
	expect((await usage(learner)).clips).toBe(0);
});

test('without an AI key the AI voice is not offered, and nothing points to the AI settings', async ({
	page,
	learner
}) => {
	await page.goto('/settings?tab=sound');
	await expect(page.getByTestId('speaking-settings')).toBeVisible();
	await expect(page.getByRole('heading', { name: 'AI voice' })).toHaveCount(0);
	await expect(page.getByRole('checkbox', { name: 'Use an AI voice where there is no recording' })).toHaveCount(0);
	await expect(page.getByRole('link', { name: 'Open AI settings' })).toHaveCount(0);
	await expectNoSidewaysScroll(page, 'the sound settings without an AI key');
	expect((await usage(learner)).clips).toBe(0);
});

test('a listening card on a device without a voice speaks with the AI voice', async ({ page, learner }) => {
	await fakeVoice(page, false);
	await learner.api.call('PUT', '/api/ai/keys/openai', { key: 'sk-fake-good-key-e2e301b' });
	await learner.api.call('PUT', `/api/workspaces/${learner.workspaces.ja}`, {
		settings: { aiVoice: { enabled: true, provider: 'openai' } }
	});
	await addCards(
		learner,
		'ja',
		[
			{ kind: 'vocab', written: '水', reviewedDaysAgo: 3 },
			{ kind: 'listening', written: '水' }
		],
		['listening']
	);
	await seedRandom(page, 301);
	await page.goto('/study');
	const modal = page.getByRole('dialog', { name: 'Study' });
	await expect(modal.getByRole('switch', { name: /^Listening/ })).toBeChecked();
	await modal.getByRole('button', { name: /^Start · / }).click();
	await expect(page).toHaveURL(/\/study\/session$/);

	const card = page.getByRole('article', { name: /^Listen card/ });
	const play = card.getByRole('button', { name: /^(Play the word|Play again)$/ });
	await expect(play).toBeVisible();
	await expect(card.getByText('No sound for this word on this device')).toHaveCount(0);
	await play.click();
	// The clip of the word was made with the learner's key and kept on the server.
	await expect.poll(async () => (await usage(learner)).clips).toBeGreaterThanOrEqual(1);
	await expectNoSidewaysScroll(page, 'the listening card with an AI voice');
});
