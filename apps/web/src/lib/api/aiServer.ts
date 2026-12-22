// AI provided by the administrator (#342, docs/contracts/ai-server/README.md; server: handlers_admin_ai_server.go):
// one server key everyone the aiServerKey permission allows may use, with monthly budgets per person, per group and
// for everyone together. The key is only ever sent, never read back.

import type { Reauth } from '#lib/admin/reauth.ts';
import { api } from './client';

/** The server key as the admin screen shows it: the provider, a hint of the key and the model. */
export interface ServerKeyInfo {
	provider: string;
	hint: string;
	model: string;
	state: 'ok' | 'undecryptable';
	createdAt: string;
	updatedAt: string;
	lastUsedAt?: string;
}

/** Calls and tokens spent with the server key. */
export interface Spent {
	calls: number;
	inputTokens: number;
	outputTokens: number;
}

export interface ServerAIAdmin {
	key: ServerKeyInfo | null;
	providerName: string;
	usable: boolean;
	/**
	 * Why the key cannot be used: "no_key", "key_undecryptable", "unknown_provider", "provider_disabled", or AI is off on
	 * the server: "no_secret", "invalid_secret", "no_provider".
	 */
	reason: string;
	month: string;
	spent: Spent;
}

/** A budget as set: null inherits, 0 is no limit, else the most a month allows. */
export interface BudgetLimits {
	calls: number | null;
	tokens: number | null;
}

export interface NamedBudget {
	id: number;
	name: string;
	limits: BudgetLimits;
}

export interface PersonSpent {
	id: number;
	name: string;
	spent: Spent;
	/** The person's effective limits (0: no limit). */
	limits: { calls: number; tokens: number };
}

export interface GroupSpent {
	id: number;
	name: string;
	spent: Spent;
}

export interface AIBudgets {
	/** The default for each person. */
	server: BudgetLimits;
	/** Everyone together. */
	total: BudgetLimits;
	groups: NamedBudget[];
	users: NamedBudget[];
	month: string;
	resetsAt: string;
	nearShare: number;
	spent: { total: Spent; people: PersonSpent[]; groups: GroupSpent[] };
}

export type BudgetTarget =
	{ scope: 'server' } | { scope: 'total' } | { scope: 'group'; id: number } | { scope: 'user'; id: number };

export interface ServerKeyInput {
	provider: string;
	/** "" keeps the stored key of the same provider and changes only the model. */
	key: string;
	model: string;
}

/** GET /api/admin/ai/server: the server-wide AI key settings. */
export function getServerAI(): Promise<ServerAIAdmin> {
	return api<ServerAIAdmin, 'GET /api/admin/ai/server'>('/api/admin/ai/server');
}

/** Stores the server key (checked with one call to the provider) or changes its model; the administrator re-authenticates. */
export function putServerAI(input: ServerKeyInput, reauth: Reauth): Promise<ServerAIAdmin> {
	const body: Record<string, unknown> = { provider: input.provider, model: input.model, ...reauth };
	if (input.key !== '') body.key = input.key;
	return api<ServerAIAdmin, 'PUT /api/admin/ai/server'>('/api/admin/ai/server', { method: 'PUT', body });
}

/** DELETE /api/admin/ai/server: removes the server-wide AI key; the administrator re-authenticates. */
export async function deleteServerAI(reauth: Reauth): Promise<void> {
	await api<void, 'DELETE /api/admin/ai/server'>('/api/admin/ai/server', { method: 'DELETE', body: { ...reauth } });
}

/** GET /api/admin/ai/budgets: the AI spending budgets. */
export function getAIBudgets(): Promise<AIBudgets> {
	return api<AIBudgets, 'GET /api/admin/ai/budgets'>('/api/admin/ai/budgets');
}

/** Sets a budget; both null removes it. */
export function setAIBudget(target: BudgetTarget, limits: BudgetLimits): Promise<{ limits: BudgetLimits }> {
	type Out = { limits: BudgetLimits };
	switch (target.scope) {
		case 'server':
			return api<Out, 'PUT /api/admin/ai/budgets/server'>('/api/admin/ai/budgets/server', {
				method: 'PUT',
				body: { limits }
			});
		case 'total':
			return api<Out, 'PUT /api/admin/ai/budgets/total'>('/api/admin/ai/budgets/total', {
				method: 'PUT',
				body: { limits }
			});
		case 'group':
			return api<Out, 'PUT /api/admin/ai/budgets/groups/{id}'>(`/api/admin/ai/budgets/groups/${target.id}`, {
				method: 'PUT',
				body: { limits }
			});
		case 'user':
			return api<Out, 'PUT /api/admin/ai/budgets/users/{id}'>(`/api/admin/ai/budgets/users/${target.id}`, {
				method: 'PUT',
				body: { limits }
			});
	}
}
