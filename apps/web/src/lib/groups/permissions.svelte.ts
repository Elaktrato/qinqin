// The caller's permissions (#319, GET /api/account/permissions), one per session (record 0009): the pages hide what
// the caller's groups do not allow. The server enforces every key; until the answer is in (or when it fails) every
// key counts as allowed, so nothing disappears offline and the server still refuses what is not.
import type { Api } from '#lib/context/deps.ts';
import type { PermissionDecision, PermissionKey } from '#lib/api/permissions.ts';

export interface PermissionsDeps {
	api: Api;
	/** False once the session ended: a late answer then sets nothing. */
	alive(): boolean;
}

type Decisions = Partial<Record<PermissionKey, PermissionDecision>>;

function parse(raw: unknown): Decisions {
	const perms = (raw as { permissions?: unknown } | null)?.permissions;
	if (typeof perms !== 'object' || perms === null) return {};
	const out: Decisions = {};
	for (const [k, v] of Object.entries(perms as Record<string, unknown>)) {
		const d = v as Partial<PermissionDecision> | null;
		if (d && typeof d.allowed === 'boolean' && typeof d.reason === 'string')
			out[k as PermissionKey] = { allowed: d.allowed, reason: d.reason };
	}
	return out;
}

/**
 * The person's permissions (#319), one per session; every key counts as allowed until the answer is in or when it
 * fails.
 */
export class Permissions {
	readonly #deps: PermissionsDeps;
	#value = $state.raw<{ decisions: Decisions; status: 'idle' | 'loading' | 'ready' | 'error' }>({
		decisions: {},
		status: 'idle'
	});

	constructor(deps: PermissionsDeps) {
		this.#deps = deps;
	}

	get status(): 'idle' | 'loading' | 'ready' | 'error' {
		return this.#value.status;
	}

	/** can reports whether the caller may use key: true until the answer says otherwise. */
	can(key: PermissionKey): boolean {
		return this.#value.decisions[key]?.allowed ?? true;
	}

	/** set replaces the decisions (a test, or the answer of a load). */
	set(decisions: Decisions): void {
		this.#value = { decisions, status: 'ready' };
	}

	/** load fetches the caller's decisions; never throws. */
	async load(): Promise<void> {
		this.#value = { decisions: this.#value.decisions, status: 'loading' };
		try {
			const decisions = parse(await this.#deps.api<unknown>('/api/account/permissions'));
			if (!this.#deps.alive()) return;
			this.set(decisions);
		} catch {
			if (!this.#deps.alive()) return;
			this.#value = { decisions: this.#value.decisions, status: 'error' };
		}
	}
}
