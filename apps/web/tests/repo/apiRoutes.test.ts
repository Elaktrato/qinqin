// The api() calls name their routes (#458, #593). A call's second type argument names the route of the server's route
// table it reaches, and the type check then holds the call's answer type to the Go answer (lib/api/client.ts,
// lib/api/generated/). This guard keeps the names true and complete: a named route has the call's method and path,
// and every call names its route, unless it reads the answer as unknown (it decodes the answer itself) or reaches a
// route whose answer is not typed JSON (a file, JSON written ahead of time; ApiOtherRoutes). A call that names no
// route and reads a type is an unchecked cast, so its path and method must be literals the guard can match.
import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import {
	answerRoutes,
	apiCalls,
	literalPath,
	matchingRoutes,
	methodOf,
	otherRoutes,
	patternKey,
	type ApiCall
} from './apiCalls';

const root = resolve(__dirname, '../../../..');

/** The shipped web sources: tracked .ts and .svelte under apps/web/src, tests left out. */
function sources(): string[] {
	const out = execFileSync('git', ['ls-files', 'apps/web/src'], { cwd: root, encoding: 'utf8' });
	return out
		.split('\n')
		.filter((p) => /\.(ts|svelte)$/.test(p) && !/\.(test|spec)\.[a-z]+$/.test(p) && !p.includes('/testing/'));
}

/** The findings for the calls against the JSON routes. */
export function routeFindings(calls: ApiCall[], routes: string[], others: string[] = []): string[] {
	const out: string[] = [];
	for (const c of calls) {
		const at = `${c.file}:${c.line}`;
		if (c.route) {
			if (!routes.includes(c.route)) {
				out.push(`${at}: names ${c.route}, which answers no JSON (or is not in the route table)`);
				continue;
			}
			if (c.path === null || c.method === null) {
				out.push(`${at}: names ${c.route} but its path or method is not a literal the guard can check`);
				continue;
			}
			if (!matchingRoutes([c.route], c.method, c.path).length) {
				out.push(`${at}: names ${c.route} but sends ${c.method} ${c.path}`);
			}
			continue;
		}
		if (c.answer.trim() === 'unknown') continue;
		if (c.path === null || c.method === null) {
			out.push(
				`${at}: reads ${c.answer || 'an inferred type'} unchecked; send a literal path and method and name the route, or read unknown and decode it`
			);
			continue;
		}
		const m = matchingRoutes(routes, c.method, c.path);
		if (m.length === 1) {
			out.push(`${at}: reaches ${m[0]}; name it: api<${c.answer || 'T'}, '${m[0]}'>(...)`);
			continue;
		}
		if (m.length === 0 && matchingRoutes(others, c.method, c.path).length > 0) continue;
		const which = m.length > 1 ? `more than one route (${m.join(', ')})` : 'no route of the table';
		out.push(`${at}: reads ${c.answer || 'an inferred type'} from ${c.method} ${c.path}, which matches ${which}`);
	}
	return out;
}

describe('api() route names', () => {
	const generated = readFileSync(resolve(root, 'apps/web/src/lib/api/generated/apiTypes.ts'), 'utf8');
	const routes = answerRoutes(generated);
	const others = otherRoutes(generated);
	const calls = sources().flatMap((f) => apiCalls(f, readFileSync(resolve(root, f), 'utf8')));

	it('reads the route table and the calls', () => {
		expect(routes.length).toBeGreaterThan(400);
		expect(calls.filter((c) => c.route).length).toBeGreaterThan(100);
	});

	it('every named route matches its call, and every call that can name its route does', () => {
		expect(others.length).toBeGreaterThan(10);
		expect(routeFindings(calls, routes, others)).toEqual([]);
	});

	it('flags a wrong method, a wrong path and a call that should name its route', () => {
		const routesHere = ['GET /api/x/{id}', 'POST /api/x/{id}', 'GET /api/y'];
		const src = [
			"api<A, 'GET /api/x/{id}'>(`/api/x/${id}`);",
			"api<A, 'GET /api/x/{id}'>(`/api/x/${id}`, { body: {} });",
			"api<A, 'GET /api/y'>('/api/z');",
			"api<A>('/api/y?q=1');",
			"api<unknown>('/api/y');",
			"api<A, 'GET /api/x/{id}'>(path);",
			"call<A>('/api/y'); this.#api<A>('/api/y'); deps.api('/api/y'); fn.call(this, '/api/y');"
		].join('\n');
		expect(routeFindings(apiCalls('f.ts', src), routesHere)).toEqual([
			'f.ts:2: names GET /api/x/{id} but sends POST /api/x/{}',
			'f.ts:3: names GET /api/y but sends GET /api/z',
			"f.ts:4: reaches GET /api/y; name it: api<A, 'GET /api/y'>(...)",
			'f.ts:6: names GET /api/x/{id} but its path or method is not a literal the guard can check',
			"f.ts:7: reaches GET /api/y; name it: api<A, 'GET /api/y'>(...)",
			"f.ts:7: reaches GET /api/y; name it: api<A, 'GET /api/y'>(...)",
			"f.ts:7: reaches GET /api/y; name it: api<T, 'GET /api/y'>(...)"
		]);
	});

	it('flags a typed call it cannot match, and lets a decoded or untyped-route call be', () => {
		const routesHere = ['GET /api/x/{id}'];
		const others = ['GET /api/file'];
		const src = [
			'api<A>(path);',
			'api(`/api/x/${id}`, { method });',
			'api<unknown>(path);',
			"api<A>('/api/file');",
			"api<A>('/api/nowhere');",
			"api<void>(`/api/x/${id}`, { method: 'DELETE' });",
			'get #api(): Api { return call(); }'
		].join('\n');
		expect(routeFindings(apiCalls('f.ts', src), routesHere, others)).toEqual([
			'f.ts:1: reads A unchecked; send a literal path and method and name the route, or read unknown and decode it',
			'f.ts:2: reads an inferred type unchecked; send a literal path and method and name the route, or read unknown and decode it',
			'f.ts:5: reads A from GET /api/nowhere, which matches no route of the table',
			'f.ts:6: reads void from DELETE /api/x/{}, which matches no route of the table'
		]);
	});

	it('reads paths and methods as the client sends them', () => {
		expect(literalPath('`/api/a/${x.id}/b?c=${d}`')).toBe('/api/a/{}/b');
		expect(literalPath('path')).toBeNull();
		expect(methodOf(undefined)).toBe('GET');
		expect(methodOf("{ method: 'PUT', body: x }")).toBe('PUT');
		expect(methodOf('{ body }')).toBe('POST');
		expect(methodOf('{ auth: false }')).toBe('GET');
		expect(methodOf('options')).toBeNull();
		expect(methodOf('{ method, body }')).toBeNull();
		expect(patternKey('GET /api/a/{id}/b/{x}')).toBe('GET /api/a/{}/b/{}');
		const [call] = apiCalls('f.ts', "api<{ a: Array<B<C>> }, 'GET /api/a'>(`/api/a`, { signal })");
		expect(call).toMatchObject({
			answer: '{ a: Array<B<C>> }',
			route: 'GET /api/a',
			path: '/api/a',
			method: 'GET'
		});
	});
});
