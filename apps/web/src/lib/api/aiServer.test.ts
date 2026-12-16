import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/ai-server/api.json';
import { answerWith, keys, members, requestOf, type Wire } from '#lib/testing/contract.ts';
import type { AiStatus, BudgetStatus, ServerAI } from './ai';
import { getAiStatus } from './ai';
import {
	deleteServerAI,
	getAIBudgets,
	getServerAI,
	putServerAI,
	setAIBudget,
	type AIBudgets,
	type PersonSpent,
	type ServerAIAdmin,
	type ServerKeyInfo,
	type Spent
} from './aiServer';

// docs/contracts/ai-server/api.json (#342): the answers of admin-provided AI as the web client reads them. The
// server's test (server/internal/api/contract_ai_server_test.go) answers the same fixture.

const SPENT = members<Spent>({ calls: true, inputTokens: true, outputTokens: true });

afterEach(() => vi.unstubAllGlobals());

describe('ai-server/api.json', () => {
	it('GET /api/ai/status carries the source, the server AI and the budget', async () => {
		const answer = fx.status.answer as unknown as Wire<AiStatus>;
		const fetchMock = answerWith(answer);
		const st = await getAiStatus();
		expect(requestOf(fetchMock).url.pathname).toBe('/api/ai/status');
		expect(st.source).toBe('server');
		expect(st.key).toBeNull();
		expect(st.active?.provider).toBe(st.server?.provider);
		const server: Wire<ServerAI> = fx.status.answer.server;
		expect(keys(server)).toEqual(
			members<ServerAI>({ provider: true, name: true, model: true, vision: true, structured: true, speech: true })
		);
		const budget: Wire<BudgetStatus> = fx.status.answer.budget;
		expect(keys(budget)).toEqual(
			members<BudgetStatus>({ month: true, resetsAt: true, calls: true, tokens: true, exhausted: true })
		);
		expect(keys(budget.calls)).toEqual(['limit', 'used']);
	});

	it('GET /api/admin/ai/server reads a stored key and no key', async () => {
		const some: Wire<ServerAIAdmin> = fx.server.answer;
		const none = fx.server.none as unknown as Wire<ServerAIAdmin>;
		const fetchMock = answerWith(some, none);
		expect(await getServerAI()).toEqual(some);
		expect(await getServerAI()).toEqual(none);
		expect(requestOf(fetchMock).url.pathname).toBe('/api/admin/ai/server');
		const want = members<ServerAIAdmin>({
			key: true,
			providerName: true,
			usable: true,
			reason: true,
			month: true,
			spent: true
		});
		expect(keys(some)).toEqual(want);
		expect(keys(none)).toEqual(want);
		expect(keys(some.spent)).toEqual(SPENT);
		expect(keys(fx.server.answer.key)).toEqual(
			members<ServerKeyInfo>({
				provider: true,
				hint: true,
				model: true,
				state: true,
				createdAt: true,
				updatedAt: true,
				lastUsedAt: true
			})
		);
	});

	it('PUT and DELETE /api/admin/ai/server send the body and the proof', async () => {
		const fetchMock = answerWith(fx.server.answer, undefined);
		const proof = { currentPassword: 'pw' };
		const { provider, key, model } = fx.putServer.body;
		await putServerAI({ provider, key, model }, proof);
		let req = requestOf(fetchMock, 0);
		expect(req.method).toBe('PUT');
		expect(req.url.pathname).toBe('/api/admin/ai/server');
		expect(keys(req.body as object)).toEqual(keys(fx.putServer.body));

		await deleteServerAI(proof);
		req = requestOf(fetchMock, 1);
		expect(req.method).toBe('DELETE');
		expect(keys(req.body as object)).toEqual(keys(fx.deleteServer.body));
	});

	it('a model change sends no key', async () => {
		const fetchMock = answerWith(fx.server.answer);
		await putServerAI({ provider: 'anthropic', key: '', model: 'm' }, { currentPassword: 'pw' });
		expect(requestOf(fetchMock).body).not.toHaveProperty('key');
	});

	it('GET /api/admin/ai/budgets reads every budget and the spending', async () => {
		const answer: Wire<AIBudgets> = fx.budgets.answer;
		answerWith(answer);
		expect(await getAIBudgets()).toEqual(answer);
		expect(keys(answer)).toEqual(
			members<AIBudgets>({
				server: true,
				total: true,
				groups: true,
				users: true,
				month: true,
				resetsAt: true,
				nearShare: true,
				spent: true
			})
		);
		const person: Wire<PersonSpent> = answer.spent.people[0];
		expect(keys(person)).toEqual(members<PersonSpent>({ id: true, name: true, spent: true, limits: true }));
		expect(keys(answer.spent.total)).toEqual(SPENT);
	});

	it('PUT a budget goes to its scope', async () => {
		const fetchMock = answerWith(fx.setBudget.answer);
		const limits = fx.setBudget.body.limits;
		expect(await setAIBudget({ scope: 'group', id: 2 }, limits)).toEqual(fx.setBudget.answer);
		await setAIBudget({ scope: 'user', id: 5 }, limits);
		await setAIBudget({ scope: 'server' }, limits);
		await setAIBudget({ scope: 'total' }, limits);
		const paths = [0, 1, 2, 3].map((n) => requestOf(fetchMock, n).url.pathname);
		expect(paths).toEqual([
			new URL(fx.setBudget.request.split(' ')[1], 'http://x').pathname,
			'/api/admin/ai/budgets/users/5',
			'/api/admin/ai/budgets/server',
			'/api/admin/ai/budgets/total'
		]);
		expect(requestOf(fetchMock).body).toEqual(fx.setBudget.body);
	});
});
