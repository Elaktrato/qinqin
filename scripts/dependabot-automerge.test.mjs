// node --test scripts/dependabot-automerge.test.mjs
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { MIN_AGE_MS, isMajor, majorUpdates, verdict, versionChanges } from './dependabot-automerge.mjs';

const repo = 'o/r';
const now = Date.parse('2026-12-08T12:00:00Z');
const old = new Date(now - MIN_AGE_MS - 1000).toISOString();
const pr = (over = {}) => ({
	user: { login: 'dependabot[bot]' },
	draft: false,
	head: { repo: { full_name: repo } },
	title: 'build(deps): bump @axe-core/playwright from 4.14.0 to 4.14.1 in /apps/web in the npm group',
	body: '',
	...over,
});
const ok = { status: 'completed', conclusion: 'success', name: 'x' };
const base = { repo, runs: [ok], checks: [ok], statuses: [], commitDate: old, now };

test('versionChanges reads the title and the Bumps/Updates lines only', () => {
	const body = [
		'Bumps the npm group with 2 updates:',
		'Updates `vitest` from 4.1.12 to 4.2.0',
		'Updates `jsdom` from 29.1.1 to 31.0.1',
		'- Changelog: migrate from 3.0.0 to 4.0.0',
	].join('\n');
	assert.deepEqual(versionChanges('bump the npm group with 2 updates', body), [
		{ from: '4.1.12', to: '4.2.0' },
		{ from: '29.1.1', to: '31.0.1' },
	]);
	assert.deepEqual(versionChanges('ci(deps): bump actions/checkout from v7.0.1 to v7.1.0', ''), [
		{ from: '7.0.1', to: '7.1.0' },
	]);
	assert.deepEqual(versionChanges('x', 'Bumps [vitest](https://x) from 4.1.12 to 5.1.2.'), [
		{ from: '4.1.12', to: '5.1.2' },
	]);
});

test('isMajor: leading number, 0.x minors, digests are not majors', () => {
	assert.equal(isMajor('5.9.3', '7.0.2'), true);
	assert.equal(isMajor('4.14.0', '4.14.1'), false);
	assert.equal(isMajor('0.3.1', '0.4.0'), true);
	assert.equal(isMajor('0.3.1', '0.3.2'), false);
	assert.equal(isMajor('9.9.2', '9.9.3'), false);
	assert.equal(isMajor('abc1234', 'def5678'), false);
});

test('majorUpdates finds a major hidden in a group body', () => {
	assert.deepEqual(majorUpdates('bump the npm group', 'Updates `jsdom` from 29.1.1 to 31.0.1'), ['29.1.1 → 31.0.1']);
	assert.deepEqual(majorUpdates('build(docker): bump node from `aaa` to `bbb`', ''), []);
});

test('a real grouped Docker pull request (#386): tag minors, no major', () => {
	const title = 'build(docker): bump the docker group with 2 updates';
	const body = [
		'Bumps the docker group with 2 updates: golang and alpine.',
		'',
		'Updates `golang` from 1.26-alpine to 1.27-alpine',
		'',
		'Updates `alpine` from 3.22 to 3.24',
	].join('\n');
	assert.deepEqual(versionChanges(title, body), [
		{ from: '1.26-alpine', to: '1.27-alpine' },
		{ from: '3.22', to: '3.24' },
	]);
	assert.deepEqual(majorUpdates(title, body), []);
	assert.deepEqual(majorUpdates(title, 'Updates `node` from 22-alpine to 24-alpine'), ['22-alpine → 24-alpine']);
});

test('verdict marks a held-back major so it can be labelled', () => {
	const v = verdict({ ...base, pr: pr({ title: 'build(deps): bump typescript from 5.9.3 to 7.0.2' }) });
	assert.equal(v.merge, false);
	assert.equal(v.major, true);
	assert.equal(verdict({ ...base, pr: pr(), runs: [] }).major, undefined);
});

test('verdict merges a green minor/patch Dependabot pull request', () => {
	assert.deepEqual(verdict({ ...base, pr: pr() }), { merge: true });
});

test('verdict waits on anything that is not green, not Dependabot or a major', () => {
	const no = (args) => assert.equal(verdict({ ...base, ...args }).merge, false);
	no({ pr: pr({ user: { login: 'someone' } }) });
	no({ pr: pr({ draft: true }) });
	no({ pr: pr({ head: { repo: { full_name: 'fork/r' } } }) });
	no({ pr: pr({ title: 'build(deps): bump typescript from 5.9.3 to 7.0.2 in /apps/web' }) });
	no({ pr: pr(), commitDate: new Date(now - 1000).toISOString() });
	no({ pr: pr(), runs: [] });
	no({ pr: pr(), checks: [] });
	no({ pr: pr(), runs: [{ ...ok, status: 'in_progress', conclusion: null }] });
	no({ pr: pr(), checks: [ok, { ...ok, conclusion: 'failure' }] });
	no({ pr: pr(), checks: [{ ...ok, status: 'queued', conclusion: null }] });
	no({ pr: pr(), statuses: [{ state: 'pending', context: 'ci' }] });
});

test('verdict accepts skipped and neutral checks', () => {
	const checks = [ok, { ...ok, conclusion: 'skipped' }, { ...ok, conclusion: 'neutral' }];
	assert.deepEqual(verdict({ ...base, pr: pr(), checks }), { merge: true });
});
