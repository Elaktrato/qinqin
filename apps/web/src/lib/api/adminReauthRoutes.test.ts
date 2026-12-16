import { beforeEach, describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../docs/contracts/auth/admin-reauth.json';

vi.mock('./client', async (importOriginal) => ({
	...(await importOriginal<typeof import('./client')>()),
	api: vi.fn()
}));

import { api } from './client';
import { removeLanguage } from './adminLanguages';
import { clearUserAIAudio, pruneSafetyExports, removeOrphans } from './adminStorage';
import { deleteCustomProvider } from './ai';
import { deleteServerAI, putServerAI } from './aiServer';
import { uninstallPack } from './packs';
import { actOnReport } from './safety';
import { takeDownSharedDeck } from './sharedDecks';

// #367 part 2 (contract 149): the destructive admin actions the server re-authenticates send the administrator's
// proof to a route docs/contracts/auth/admin-reauth.json lists under `routes`.
const proof = { currentPassword: 'pw', code: '123456' };
const mocked = vi.mocked(api);

function listed(method: string, path: string): { when?: Record<string, unknown> } | undefined {
	return fixture.routes.find((r) => {
		if (r.method !== method) return false;
		const re = new RegExp('^' + r.path.replace(/\{[^}]+\}/g, '[^/]+') + '$');
		return re.test(path);
	});
}

beforeEach(() => {
	mocked.mockReset();
	mocked.mockResolvedValue({ report: {} });
});

describe('re-authenticated admin calls (admin-reauth.json routes)', () => {
	it.each([
		['uninstall a pack', () => uninstallPack('dictionary', 'es-test', proof)],
		['remove a language', () => removeLanguage('pt', proof)],
		['clear AI voice clips', () => clearUserAIAudio(7, proof)],
		['prune safety backups', () => pruneSafetyExports(proof)],
		['remove orphaned files', () => removeOrphans(proof)],
		['take a shared deck down', () => takeDownSharedDeck(3, proof)],
		['remove a shared AI endpoint', () => deleteCustomProvider('custom-abc', proof)],
		['store the server AI key', () => putServerAI({ provider: 'anthropic', key: 'k', model: 'm' }, proof)],
		['remove the server AI key', () => deleteServerAI(proof)],
		['suspend from a report', () => actOnReport({ kind: 'server' }, 5, 'suspend', '', proof)]
	])('%s sends the proof to a listed route', async (_, call) => {
		await call();
		const [path, init] = mocked.mock.calls[0] as [string, { method: string; body: Record<string, unknown> }];
		const route = listed(init.method, path);
		expect(route, `${init.method} ${path}`).toBeDefined();
		expect(init.body).toMatchObject(proof);
		for (const [k, v] of Object.entries(route?.when ?? {})) expect(init.body[k]).toBe(v);
	});

	it('a group admin acting on a report sends no proof, and a server hide needs none', async () => {
		await actOnReport({ kind: 'group', groupId: 2 }, 5, 'warn', 'Be kind.');
		await actOnReport({ kind: 'server' }, 5, 'hide');
		for (const [, init] of mocked.mock.calls as unknown as [string, { body: Record<string, unknown> }][]) {
			expect(init.body).not.toHaveProperty('currentPassword');
		}
	});
});
