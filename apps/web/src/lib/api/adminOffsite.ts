// Off-site backups (#233, docs/contracts/offsite-backup/README.md; server: handlers_admin_offsite.go). No answer
// carries the credential, the passphrase, the private key or the local directory's path.
import { api } from './client';

export type OffsiteTarget = 's3' | 'webdav' | 'local';
export type OffsiteFrequency = 'daily' | 'weekly';
export type SecretState = 'set' | 'none' | 'undecryptable';
export type RunKind = 'backup' | 'restore_test';
export type RunStatus = 'running' | 'ok' | 'failed';

export interface OffsiteS3 {
	endpoint: string;
	region: string;
	bucket: string;
	prefix: string;
	pathStyle: boolean;
	accessKeyId: string;
}

export interface OffsiteWebDAV {
	url: string;
	username: string;
}

export interface OffsiteSettings {
	enabled: boolean;
	target: OffsiteTarget;
	s3: OffsiteS3;
	webdav: OffsiteWebDAV;
	secret: SecretState;
	frequency: OffsiteFrequency;
	weekday: number;
	time: string;
	timeZone: string;
	keep: number;
	key: { id: string; createdAt: string } | null;
	updatedAt: string;
}

export interface OffsiteRun {
	id: number;
	kind: RunKind;
	trigger: 'schedule' | 'manual';
	target: string;
	status: RunStatus;
	error: string;
	object: string;
	bytes: number;
	startedAt: string;
	finishedAt: string | null;
}

/** GET /api/admin/offsite-backup. */
export interface OffsiteAnswer {
	settings: OffsiteSettings;
	environment: { secretAvailable: boolean; localDir: boolean; allowPrivate: boolean };
	status: {
		running: OffsiteRun | null;
		lastSuccess: OffsiteRun | null;
		lastFailure: OffsiteRun | null;
		lastRestoreTest: OffsiteRun | null;
		nextRunAt: string | null;
		/** A restore turned the schedule off (#579); absent before contract 180. */
		pausedByRestore?: boolean;
	};
	runs: OffsiteRun[];
}

/** PUT /api/admin/offsite-backup. `secret` absent keeps the stored one. */
export interface OffsitePut {
	enabled: boolean;
	target: OffsiteTarget;
	s3: OffsiteS3;
	webdav: OffsiteWebDAV;
	secret?: string;
	frequency: OffsiteFrequency;
	weekday: number;
	time: string;
	timeZone: string;
	keep: number;
	currentPassword?: string;
	code?: string;
	passkeyConfirmation?: string;
}

const obj = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);
const str = (v: unknown): v is string => typeof v === 'string';
const num = (v: unknown): v is number => typeof v === 'number' && Number.isFinite(v);

function parseRun(v: unknown): OffsiteRun | null {
	if (!obj(v)) return null;
	if (
		!num(v.id) ||
		!str(v.kind) ||
		!str(v.trigger) ||
		!str(v.target) ||
		!str(v.status) ||
		!str(v.error) ||
		!str(v.object)
	)
		return null;
	if (!num(v.bytes) || !str(v.startedAt) || !(v.finishedAt === null || str(v.finishedAt))) return null;
	if (!['backup', 'restore_test'].includes(v.kind) || !['running', 'ok', 'failed'].includes(v.status)) return null;
	return v as unknown as OffsiteRun;
}

function optRun(v: unknown): OffsiteRun | null | undefined {
	return v === null ? null : (parseRun(v) ?? undefined);
}

/** Checks the shape of a GET answer: null when it is not one. */
export function parseOffsite(raw: unknown): OffsiteAnswer | null {
	if (!obj(raw) || !obj(raw.settings) || !obj(raw.environment) || !obj(raw.status) || !Array.isArray(raw.runs))
		return null;
	const s = raw.settings;
	if (
		typeof s.enabled !== 'boolean' ||
		!['s3', 'webdav', 'local'].includes(s.target as string) ||
		!obj(s.s3) ||
		!obj(s.webdav)
	)
		return null;
	if (
		!['set', 'none', 'undecryptable'].includes(s.secret as string) ||
		!['daily', 'weekly'].includes(s.frequency as string)
	)
		return null;
	if (!num(s.weekday) || !str(s.time) || !str(s.timeZone) || !num(s.keep) || !(s.key === null || obj(s.key)))
		return null;
	const st = raw.status;
	const runs = raw.runs.map(parseRun);
	if (runs.some((r) => r === null)) return null;
	const recs = [st.running, st.lastSuccess, st.lastFailure, st.lastRestoreTest].map(optRun);
	if (recs.some((r) => r === undefined) || !(st.nextRunAt === null || str(st.nextRunAt))) return null;
	if (!(st.pausedByRestore === undefined || typeof st.pausedByRestore === 'boolean')) return null;
	return raw as unknown as OffsiteAnswer;
}

/** GET /api/admin/offsite-backup: the off-site backup settings and recent runs. */
export function getOffsite(): Promise<OffsiteAnswer> {
	return api<OffsiteAnswer, 'GET /api/admin/offsite-backup'>('/api/admin/offsite-backup');
}

/** PUT /api/admin/offsite-backup: saves the off-site backup settings. */
export function putOffsite(body: OffsitePut): Promise<OffsiteAnswer> {
	return api<OffsiteAnswer, 'PUT /api/admin/offsite-backup'>('/api/admin/offsite-backup', { method: 'PUT', body });
}

/** POST /api/admin/offsite-backup/key: sets a new encryption passphrase; the administrator re-authenticates. */
export function newOffsiteKey(body: {
	passphrase: string;
	currentPassword?: string;
	code?: string;
	passkeyConfirmation?: string;
}): Promise<OffsiteAnswer> {
	return api<OffsiteAnswer, 'POST /api/admin/offsite-backup/key'>('/api/admin/offsite-backup/key', {
		method: 'POST',
		body
	});
}

/** POST /api/admin/offsite-backup/run: starts a backup run now; returns its id. */
export function runOffsite(): Promise<{ run: number }> {
	return api<{ run: number }, 'POST /api/admin/offsite-backup/run'>('/api/admin/offsite-backup/run', {
		method: 'POST'
	});
}

/** POST /api/admin/offsite-backup/restore-test: starts a test restore with the passphrase; returns the run id. */
export function testOffsiteRestore(passphrase: string): Promise<{ run: number }> {
	return api<{ run: number }, 'POST /api/admin/offsite-backup/restore-test'>(
		'/api/admin/offsite-backup/restore-test',
		{ method: 'POST', body: { passphrase } }
	);
}
