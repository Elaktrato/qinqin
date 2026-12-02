import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { generate, renderRoutes } from './gen-api-docs.mjs';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');

test('committed wiki API pages match the route fixture and the error catalogue', () => {
	for (const [path, text] of Object.entries(generate(root))) {
		assert.equal(
			readFileSync(resolve(root, path), 'utf8'),
			text,
			`${path} is stale: run node scripts/gen-api-docs.mjs`
		);
	}
});

test('every fixture route appears in the routes page', () => {
	const routes = JSON.parse(readFileSync(resolve(root, 'apps/web/src/lib/pwa/sw/routes.fixture.json'), 'utf8'));
	const page = readFileSync(resolve(root, 'docs/wiki/API-Routes.md'), 'utf8');
	for (const r of routes) {
		const i = r.pattern.indexOf(' ');
		assert.ok(page.includes(`| \`${r.pattern.slice(0, i)}\` | \`${r.pattern.slice(i + 1)}\` | `), r.pattern);
	}
});

test('an unknown access class is refused', () => {
	assert.throws(() => renderRoutes([{ pattern: 'GET /x', access: 'nobody' }]), /unknown access/);
});

test('the routes page has a Token column from tokens-routes.json', () => {
	const tokens = JSON.parse(readFileSync(resolve(root, 'docs/contracts/auth/tokens-routes.json'), 'utf8')).routes;
	const page = readFileSync(resolve(root, 'docs/wiki/API-Routes.md'), 'utf8');
	assert.ok(tokens.length > 20);
	for (const r of tokens) {
		const i = r.pattern.indexOf(' ');
		const label = { any: r.scope, query: `${r.scope} (workspace)`, refused: `${r.scope} (all)` }[r.workspace];
		assert.ok(page.includes(`| \`${r.pattern.slice(0, i)}\` | \`${r.pattern.slice(i + 1)}\` | ${label} |`), r.pattern);
	}
	assert.ok(page.includes('| `POST` | `/api/account/tokens` | — |'));
});

test('a token rule of an unknown kind is refused', () => {
	assert.throws(
		() => renderRoutes([{ pattern: 'GET /x', access: 'user' }], [{ pattern: 'GET /x', scope: 'admin', workspace: 'any' }]),
		/unknown token rule/
	);
	assert.throws(
		() => renderRoutes([{ pattern: 'GET /x', access: 'user' }], [{ pattern: 'GET /y', scope: 'read', workspace: 'any' }]),
		/not a route/
	);
});

test('the routes page has an Owner column from permissions.json', () => {
	const perms = JSON.parse(readFileSync(resolve(root, 'docs/contracts/auth/permissions.json'), 'utf8')).routes;
	const routes = JSON.parse(readFileSync(resolve(root, 'apps/web/src/lib/pwa/sw/routes.fixture.json'), 'utf8'));
	assert.equal(perms.length, routes.length);
	const page = readFileSync(resolve(root, 'docs/wiki/API-Routes.md'), 'utf8');
	assert.ok(page.includes('| `GET` | `/api/library/books/{id}` | read (all) | own object |'));
	assert.ok(page.includes('| `GET` | `/api/rows` | read (workspace) | own workspace |'));
	assert.ok(page.includes('| `GET` | `/api/admin/users` | — | any (admin) |'));
	assert.ok(page.includes('| `GET` | `/api/groups/{id}/members` | — | own group |'));
	for (const p of perms) {
		const i = p.pattern.indexOf(' ');
		assert.match(page, new RegExp(`\\| \`${p.pattern.slice(0, i)}\` \\| \`${p.pattern.slice(i + 1).replace(/[{}]/g, '\\$&')}\` \\| [^|]+ \\| [^|]+ \\|`), p.pattern);
	}
});

test('a permission row of an unknown owner or route is refused', () => {
	assert.throws(() => renderRoutes([{ pattern: 'GET /x', access: 'user' }], [], [{ pattern: 'GET /x', owner: 'team' }]), /unknown owner/);
	assert.throws(() => renderRoutes([{ pattern: 'GET /x', access: 'user' }], [], [{ pattern: 'GET /y', owner: 'self' }]), /not a route/);
	assert.throws(
		() => renderRoutes([{ pattern: 'GET /x', access: 'user' }, { pattern: 'GET /z', access: 'user' }], [], [{ pattern: 'GET /x', owner: 'self' }]),
		/no permission row for GET \/z/
	);
});
