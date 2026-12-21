// A Russian workspace for a learner (#711). Russian is not one of the languages a fresh e2e server has set up, and
// only an administrator's workspace adds a language to the server; once the admin has one, the learner may make theirs.

import type { Api } from './api';
import type { Learner } from './fixtures';

/** russianWorkspace makes the learner's Russian workspace (setting Russian up through the admin first) and returns its id. */
export async function russianWorkspace(admin: Api, learner: Learner): Promise<number> {
	if (learner.workspaces.ru !== undefined) return learner.workspaces.ru;
	const mine = await admin.get<{ language: string }[]>('/api/workspaces');
	if (!mine.some((w) => w.language === 'ru'))
		await admin.post('/api/workspaces', { language: 'ru', name: 'Русский' });
	const ws = await learner.api.post<{ id: number }>('/api/workspaces', { language: 'ru', name: 'Русский' });
	learner.workspaces.ru = ws.id;
	return ws.id;
}
