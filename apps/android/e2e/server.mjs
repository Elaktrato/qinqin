// The driver's own qinqin server (#35): started from E2E_BIN on 127.0.0.1:<port> over a throw-away data directory,
// stopped and started again by the offline steps, and an API client per token.
import { jsLiteral } from './jsLiteral.mjs';
import { spawn } from 'node:child_process';
import { createWriteStream } from 'node:fs';
import { join } from 'node:path';
import { OUT } from './lib.mjs';
import { waitFor, withDeadline } from './waits.mjs';

/** The API client of one token: GET without a body, POST JSON with one; throws on an error status. */
export const apiClient = (host, token) => async (path, body) => {
	const res = await fetch(host + path, {
		method: body === undefined ? 'GET' : 'POST',
		headers: {
			authorization: `Bearer ${token}`,
			...(body === undefined ? {} : { 'content-type': 'application/json' })
		},
		body: body === undefined ? undefined : JSON.stringify(body)
	});
	const text = await res.text();
	if (!res.ok) throw new Error(`${path}: ${res.status} ${text.slice(0, 200)}`);
	return text === '' ? null : JSON.parse(text);
};

/** A fetch with the token's Authorization header (uploads, PUTs): answers the Response. */
export const rawClient =
	(host, token) =>
	async (path, init = {}) =>
		fetch(host + path, { ...init, headers: { authorization: `Bearer ${token}`, ...(init.headers || {}) } });

/** The review events of a workspace, all pages. */
export async function reviewEvents(api, workspace) {
	const out = [];
	let path = `/api/events?limit=500&workspace=${workspace}`;
	for (;;) {
		const page = await api(path);
		out.push(...page.events.filter((e) => e.type === 'review'));
		if (!page.more || !page.next) return out;
		path = `/api/events?page=${encodeURIComponent(page.next)}&workspace=${workspace}`;
	}
}

/**
 * pulled: waits until a pull round of the workspace ships every card id in `ids`. Rows stamped within the second of a
 * pull arrive only with the next round, so a client that loads right after a push may miss them; this is the
 * condition the old fixed 2.5 s pause stood for.
 */
export function pulled(api, workspace, ids, { timeout = 10_000 } = {}) {
	return waitFor(
		'the pushed cards in a pull round',
		async () => {
			const page = await api(`/api/sync/pull?v=2&collections=cards&limit=2000&workspace=${workspace}`);
			const shipped = new Set(page.collections.cards.map((c) => c.id));
			return ids.every((id) => shipped.has(id));
		},
		{ timeout, interval: 150 }
	);
}

/** login: a token for the user, through the API; throws with the answer (token removed) when refused. */
export async function login(host, username, password, deviceName) {
	const body = await (
		await fetch(`${host}/api/auth/login`, {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({ username, password, deviceName })
		})
	).json();
	if (body.status !== 'ok' || !body.token)
		throw new Error(`login ${username}: ${jsLiteral({ ...body, token: undefined })}`);
	return body.token;
}

/** createServer: start() resolves once /healthz answers; stop() once the process exited (10 s at most). */
export function createServer({ bin, port, dataDir, env }) {
	const host = `http://127.0.0.1:${port}`;
	let proc = null;
	const start = () => {
		const log = createWriteStream(join(OUT, 'server.log'), { flags: 'a' });
		proc = spawn(bin, ['serve', '--addr', `127.0.0.1:${port}`, '--data', dataDir], {
			env,
			stdio: ['ignore', 'pipe', 'pipe'],
			detached: true
		});
		proc.stdout.pipe(log, { end: false });
		proc.stderr.pipe(log, { end: false });
		return waitFor('the server', async () => (await fetch(`${host}/healthz`)).ok, {
			timeout: 60_000,
			interval: 200
		});
	};
	const stop = async () => {
		if (!proc || proc.exitCode !== null) return;
		const exited = new Promise((r) => proc.once('exit', r));
		try {
			process.kill(-proc.pid, 'SIGTERM');
		} catch {
			// Already gone.
		}
		// The exit event is the wait; 10 s caps it (the process group is killed on the driver's exit anyway).
		await withDeadline(exited, 10_000);
	};
	/** up: /healthz answers OK. reachable: anything answers at all (the offline steps want nothing to). */
	const up = () =>
		fetch(`${host}/healthz`).then(
			(r) => r.ok,
			() => false
		);
	const reachable = () =>
		fetch(`${host}/healthz`).then(
			() => true,
			() => false
		);
	process.on('exit', () => {
		try {
			if (proc?.pid) process.kill(-proc.pid, 'SIGKILL');
		} catch {
			// Gone.
		}
	});
	return { host, start, stop, up, reachable };
}
