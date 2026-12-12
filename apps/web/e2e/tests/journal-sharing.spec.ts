// Journal sharing (#59) on a phone: the learner shares an entry with a friend, the friend suggests a correction and
// comments (through the API), and the learner sees the notice, opens the shared entry, accepts the correction and
// replies to it. Accepting never edits the entry.

import { randomBytes } from 'node:crypto';
import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { ulid } from '../support/api';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('share an entry, get a correction, accept it and reply', async ({ page, baseURL, admin, learner }) => {
	const tag = randomBytes(3).toString('hex');
	const friend = `lin-${tag}`;
	const password = `e2e-${randomBytes(8).toString('hex')}-Pw!`;
	await admin.post('/api/auth/register', { username: friend, password });
	const login = await fetch(`${baseURL}/api/auth/login`, {
		method: 'POST',
		headers: { 'content-type': 'application/json' },
		body: JSON.stringify({ username: friend, password })
	});
	const { token } = (await login.json()) as { token: string };
	const as = (method: string, path: string, body?: unknown) =>
		fetch(`${baseURL}${path}`, {
			method,
			headers: { authorization: `Bearer ${token}`, 'content-type': 'application/json' },
			body: body === undefined ? undefined : JSON.stringify(body)
		});
	const me = await learner.api.get<{ id: number; username: string }>('/api/auth/me');

	// Friends first: the friend asks, the learner accepts.
	expect((await as('POST', '/api/friend-requests', { name: me.username })).ok).toBe(true);
	const asked = await learner.api.get<{ incoming: { id: number; userId: number }[] }>('/api/friends');
	await learner.api.post(`/api/friend-requests/${asked.incoming[0].id}/accept`);
	const friendId = asked.incoming[0].userId;

	// The learner writes an entry and shares it with the friend.
	const ws = learner.workspaces.ja;
	const id = ulid(Date.now());
	const text = '私は昨日学校を行きました。';
	await learner.api.call('PUT', `/api/journal/entries/${id}?workspace=${ws}`, {
		date: '2026-12-01',
		title: '学校',
		text,
		source: 'typed'
	});
	const shared = await learner.api.call<{ share: { id: number } }>(
		'PUT',
		`/api/journal/entries/${id}/share?workspace=${ws}`,
		{ people: [friendId], groups: [] }
	);
	const shareId = shared.share.id;

	// The friend reads it and suggests a correction of 「を」 by code points, with the text's hash.
	const entry = (await (await as('GET', `/api/journal/shared/${shareId}`)).json()) as {
		text: string;
		textHash: string;
	};
	const start = [...entry.text].indexOf('を');
	expect(
		(
			await as('POST', `/api/journal/shared/${shareId}/corrections`, {
				start,
				end: start + 1,
				textHash: entry.textHash,
				correction: 'に',
				explanation: '',
				kind: 'mistake'
			})
		).status
	).toBe(201);

	// The learner sees the notice, opens the shared journal and the entry.
	await page.goto('/shared-journal');
	await expect(page.getByRole('heading', { level: 1, name: msg('journalShare.title') })).toBeVisible();
	await expect(page.getByRole('list', { name: msg('journalShare.notices.heading') })).toContainText(
		msg('journalShare.notice.correction', { name: friend, title: '学校' })
	);
	await expectNoSidewaysScroll(page, 'the shared journal');
	await page.getByRole('tab', { name: msg('journalShare.list.mine') }).click();
	await page
		.getByRole('list', { name: msg('journalShare.list.mine') })
		.getByRole('link', { name: /学校/ })
		.click();
	const corrections = page.getByRole('list', { name: msg('journalShare.corrections.title') });
	await expect(corrections).toContainText('に');
	await expectNoSidewaysScroll(page, 'a shared entry');
	await page.getByRole('button', { name: msg('journalShare.decide.accept') }).click();
	await expect(page.getByText(msg('journalShare.decided'))).toBeVisible();
	const reply = page.getByRole('form', { name: msg('journalShare.reply.named', { name: friend }) }).first();
	await reply.getByRole('textbox', { name: msg('journalShare.reply.label') }).fill('ありがとう');
	await reply.getByRole('button', { name: msg('journalShare.reply.send') }).click();
	await expect(corrections).toContainText('ありがとう');

	// The entry itself is unchanged.
	const own = await learner.api.get<{ text: string }>(`/api/journal/entries/${id}?workspace=${ws}`);
	expect(own.text).toBe(text);
});
