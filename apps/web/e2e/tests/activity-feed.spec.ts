// The group activity feed (#335) on a phone: a member switches on streaks and shares with the group, the preview shows
// their seen 7-day streak, and the learner (another member) sees it in the group's feed and applauds once. Fresh
// accounts and a fresh group; the server is shared by the specs. The milestone row is written as the client writes a
// seen milestone (docs/contracts/milestones/ "The seen rows").

import { randomBytes } from 'node:crypto';
import { expect, test } from '../support/fixtures';
import { Api, sessionState } from '../support/api';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('a member shares a streak with the group; another member sees it and applauds', async ({
	page,
	browser,
	baseURL,
	admin,
	learner
}) => {
	const tag = randomBytes(3).toString('hex');
	const username = `feed-${tag}`;
	const password = `e2e-${randomBytes(8).toString('hex')}-Pw!`;
	await admin.post('/api/auth/register', { username, password });
	const login = await fetch(`${baseURL}/api/auth/login`, {
		method: 'POST',
		headers: { 'content-type': 'application/json' },
		body: JSON.stringify({ username, password })
	});
	const mate = new Api(baseURL!, ((await login.json()) as { token: string }).token);
	const mateId = (await mate.get<{ id: number }>('/api/auth/me')).id;
	const me = await learner.api.get<{ id: number }>('/api/auth/me');
	const { group } = await admin.post<{ group: { id: number } }>('/api/admin/groups', { name: `Feed ${tag}` });
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${me.id}`, { role: 'member' });
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${mateId}`, { role: 'member' });

	// The mate's seen 7-day streak, reached today, in a workspace of theirs.
	const ws = await mate.post<{ id: number }>('/api/workspaces', { language: 'ja', name: '日本語' });
	const day = new Date().toISOString().slice(0, 10);
	await mate.call('PUT', `/api/rows/milestone:streak:7?workspace=${ws.id}`, {
		version: 1,
		id: 'streak:7',
		seenAt: new Date().toISOString(),
		reachedDay: day
	});

	// The mate, a plain member, goes from the still quiet group's page to Your sharing (the way there must not wait for
	// shared items), switches streaks on and shares with the group; the preview shows the streak.
	const ctx = await browser.newContext({
		viewport: PHONE,
		hasTouch: true,
		isMobile: true,
		storageState: await sessionState(baseURL!, username, password)
	});
	const matePage = await ctx.newPage();
	await matePage.goto(`/groups/${group.id}`);
	await matePage
		.getByRole('region', { name: msg('groups.feed.title') })
		.getByRole('link', { name: msg('groups.feed.mine.title') })
		.click();
	await expect(matePage.getByRole('tab', { name: msg('groups.feed.mine.title') })).toHaveAttribute(
		'aria-selected',
		'true'
	);
	await matePage.getByRole('checkbox', { name: msg('groups.feed.kind.streak'), exact: true }).check();
	const line = msg('groups.feed.item.streak', { name: username, n: 7 });
	await expect(
		matePage.getByRole('region', { name: msg('groups.feed.preview.title') }).getByText(line)
	).toBeVisible();
	await matePage.getByRole('switch', { name: msg('groups.feed.mine.group') }).click();
	await matePage.getByRole('button', { name: msg('groups.feed.mine.save'), exact: true }).click();
	await expect(matePage.getByRole('status').filter({ hasText: msg('groups.feed.mine.saved') })).toBeVisible();
	await expectNoSidewaysScroll(matePage, 'the milestones page with the sharing form');
	await ctx.close();

	// The learner sees it and applauds once.
	await page.goto(`/groups/${group.id}`);
	await expect(page.getByRole('region', { name: msg('groups.feed.title') }).getByText(line)).toBeVisible();
	await page.getByRole('button', { name: msg('groups.feed.clapNamed', { name: username, count: 0 }) }).click();
	await expect(
		page.getByRole('button', { name: msg('groups.feed.clapNamed', { name: username, count: 1 }) })
	).toHaveAttribute('aria-pressed', 'true');
	await expectNoSidewaysScroll(page, 'the group feed');
});
