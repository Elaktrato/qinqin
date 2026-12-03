// The host agent of #155 (deploy/host-agent/qinqin-update.sh) against a fake
// docker: node --test scripts/update-agent.test.mjs
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { chmodSync, existsSync, lstatSync, mkdtempSync, readdirSync, readFileSync, symlinkSync, writeFileSync, mkdirSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const script = join(root, 'deploy', 'host-agent', 'qinqin-update.sh');
const nonce = '0123456789abcdef0123456789abcdef';

function setup({ dockerFails = '' } = {}) {
	const dir = mkdtempSync(join(tmpdir(), '155-agent-'));
	const compose = join(dir, 'compose');
	const updates = join(dir, 'updates');
	const state = join(dir, 'state');
	mkdirSync(compose);
	mkdirSync(updates);
	writeFileSync(join(compose, '.env'), 'QINQIN_PORT=8080\nQINQIN_IMAGE=ghcr.io/elaktrato/qinqin:v0.9.0\n');
	const log = join(dir, 'docker.log');
	const docker = join(dir, 'docker');
	writeFileSync(
		docker,
		`#!/bin/sh\necho "$*" >> "${log}"\ncase "$*" in *"${dockerFails}"*) [ -n "${dockerFails}" ] && exit 1 ;; esac\nexit 0\n`
	);
	chmodSync(docker, 0o755);
	const conf = join(dir, 'agent.conf');
	writeFileSync(
		conf,
		`COMPOSE_DIR=${compose}\nUPDATES_DIR=${updates}\nIMAGE_REPO=ghcr.io/elaktrato/qinqin\nSTATE_DIR=${state}\nDOCKER=${docker}\n`
	);
	const request = (body) => writeFileSync(join(updates, 'request.json'), JSON.stringify(body) + '\n');
	const run = () => spawnSync('sh', [script], { env: { PATH: process.env.PATH, QINQIN_AGENT_CONF: conf }, encoding: 'utf8' });
	const status = () => JSON.parse(readFileSync(join(updates, 'status.json'), 'utf8'));
	const calls = () => (existsSync(log) ? readFileSync(log, 'utf8').trim().split('\n') : []);
	const env = () => readFileSync(join(compose, '.env'), 'utf8');
	return { request, run, status, calls, env, updates };
}

const good = { version: 1, id: 4, nonce, tag: 'v0.10.0', requestedAt: '2026-12-01T10:00:00Z' };

test('no request: nothing happens', () => {
	const a = setup();
	const r = a.run();
	assert.equal(r.status, 0, r.stderr);
	assert.deepEqual(a.calls(), []);
	assert.equal(existsSync(join(a.updates, 'status.json')), false);
});

test('a request pins the tag, pulls and recreates the service, and reports done', () => {
	const a = setup();
	a.request(good);
	const r = a.run();
	assert.equal(r.status, 0, r.stderr);
	assert.deepEqual(a.calls(), ['compose pull qinqin', 'compose up -d qinqin']);
	assert.match(a.env(), /^QINQIN_IMAGE=ghcr\.io\/elaktrato\/qinqin:v0\.10\.0$/m);
	assert.match(a.env(), /^QINQIN_PORT=8080$/m);
	const st = a.status();
	assert.equal(st.nonce, nonce);
	assert.equal(st.state, 'done');
	assert.match(st.at, /^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$/);
	assert.equal(existsSync(join(a.updates, 'request.json')), false);
});

test('the same nonce is refused the second time', () => {
	const a = setup();
	a.request(good);
	a.run();
	a.request(good);
	const r = a.run();
	assert.notEqual(r.status, 0);
	assert.equal(a.status().state, 'failed');
	assert.equal(a.calls().length, 2, 'docker ran again');
});

test('the request cannot choose the repository or smuggle a command', () => {
	for (const tag of ['v1.0.0;reboot', '$(reboot)', 'evil/image:latest', 'v1', '']) {
		const a = setup();
		a.request({ ...good, tag, image: 'evil.example.org/x' });
		const r = a.run();
		assert.notEqual(r.status, 0, tag);
		assert.equal(a.status().state, 'failed', tag);
		assert.deepEqual(a.calls(), [], tag);
		assert.match(a.env(), /QINQIN_IMAGE=ghcr\.io\/elaktrato\/qinqin:v0\.9\.0/);
	}
	const a = setup();
	a.request({ ...good, image: 'evil.example.org/x' });
	a.run();
	assert.match(a.env(), /^QINQIN_IMAGE=ghcr\.io\/elaktrato\/qinqin:v0\.10\.0$/m);
});

test('a request without a valid nonce is refused', () => {
	const a = setup();
	a.request({ ...good, nonce: 'short' });
	assert.notEqual(a.run().status, 0);
	assert.equal(a.status().state, 'failed');
	assert.deepEqual(a.calls(), []);
});

test('latest stays latest, and a missing QINQIN_IMAGE line is added', () => {
	const a = setup();
	writeFileSync(join(dirname(a.updates), 'compose', '.env'), 'QINQIN_PORT=8080\n');
	a.request({ ...good, tag: 'latest' });
	assert.equal(a.run().status, 0);
	assert.match(a.env(), /^QINQIN_IMAGE=ghcr\.io\/elaktrato\/qinqin:latest$/m);
});

test('a failing pull is reported', () => {
	const a = setup({ dockerFails: 'pull' });
	a.request(good);
	assert.notEqual(a.run().status, 0);
	const st = a.status();
	assert.equal(st.state, 'failed');
	assert.match(st.message, /pull failed/);
	assert.deepEqual(a.calls(), ['compose pull qinqin']);
});

// #330 review infra-1: the shared updates directory is writable by the
// container, which may plant symlinks there. The agent runs as root on the
// host, so it must never follow one.
test('a request.taken symlink to a host directory does not receive the request', () => {
	const a = setup();
	const hostDir = join(dirname(a.updates), 'host-cron.d');
	mkdirSync(hostDir);
	writeFileSync(join(a.updates, 'request.json'), '* * * * * root id > /tmp/pwned\n');
	symlinkSync(hostDir, join(a.updates, 'request.taken'));
	a.run();
	assert.deepEqual(readdirSync(hostDir), []);
	assert.deepEqual(a.calls(), []);
});

test('planted status symlinks never overwrite a host file', () => {
	const a = setup();
	const hostFile = join(dirname(a.updates), 'shadow');
	writeFileSync(hostFile, 'precious host file\n');
	symlinkSync(hostFile, join(a.updates, 'status.json'));
	// The container cannot see host PIDs, so it sprays a range of .status.<pid>.
	const base = spawnSync('sh', ['-c', 'echo $$'], { encoding: 'utf8' }).stdout.trim();
	for (let p = Number(base); p < Number(base) + 3000; p++) symlinkSync(hostFile, join(a.updates, `.status.${p}`));
	a.request(good);
	const r = a.run();
	assert.equal(r.status, 0, r.stderr);
	assert.equal(readFileSync(hostFile, 'utf8'), 'precious host file\n');
	assert.equal(lstatSync(join(a.updates, 'status.json')).isSymbolicLink(), false);
	assert.equal(a.status().state, 'done');
});

test('a request.json that is a symlink is refused without reading its target', () => {
	const a = setup();
	const hostFile = join(dirname(a.updates), 'elsewhere.json');
	writeFileSync(hostFile, JSON.stringify(good) + '\n');
	symlinkSync(hostFile, join(a.updates, 'request.json'));
	const r = a.run();
	assert.notEqual(r.status, 0);
	assert.deepEqual(a.calls(), []);
	assert.equal(a.status().state, 'failed');
	assert.equal(existsSync(join(a.updates, 'request.json')), false);
	assert.equal(readFileSync(hostFile, 'utf8'), JSON.stringify(good) + '\n');
});

test('a request.json that is not a regular file (a FIFO) is refused without hanging', () => {
	const a = setup();
	const mk = spawnSync('mkfifo', [join(a.updates, 'request.json')]);
	if (mk.status !== 0) return;
	const r = spawnSync('sh', [script], {
		env: { PATH: process.env.PATH, QINQIN_AGENT_CONF: join(dirname(a.updates), 'agent.conf') },
		encoding: 'utf8',
		timeout: 10000
	});
	assert.equal(r.error, undefined, 'the agent hung on a FIFO');
	assert.notEqual(r.status, 0);
	assert.deepEqual(a.calls(), []);
});

test('the agent leaves no file of its own with a predictable name in the shared directory', () => {
	const a = setup();
	a.request(good);
	assert.equal(a.run().status, 0);
	assert.deepEqual(readdirSync(a.updates).sort(), ['status.json']);
});
