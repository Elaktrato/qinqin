import { api } from './client';

export type UpdateState = 'disabled' | 'unchecked' | 'ok' | 'error';
export type UpdateError = 'offline' | 'rate_limited' | 'bad_response';
export type UpdateRelation = 'available' | 'current' | 'ahead' | 'unknown';

export interface LatestRelease {
	version: string;
	tag: string;
	name: string;
	url: string;
	publishedAt: string;
	prerelease: boolean;
	notes: string;
}

/** GET /api/admin/update (docs/contracts/version/update-check.json `answer`). */
export interface UpdateStatus {
	installed: { version: string; commit: string; buildDate: string };
	settings: { enabled: boolean; prereleases: boolean };
	check: {
		state: UpdateState;
		error?: UpdateError;
		stale: boolean;
		latest: LatestRelease | null;
		update: UpdateRelation;
		checkedAt: string | null;
	};
}

/** GET /api/admin/update: the update check's state and settings. */
export function getUpdateStatus(): Promise<UpdateStatus> {
	return api<UpdateStatus, 'GET /api/admin/update'>('/api/admin/update');
}

/** PATCH /api/admin/update/settings: changes the given update settings. */
export function patchUpdateSettings(patch: Partial<UpdateStatus['settings']>): Promise<UpdateStatus> {
	return api<UpdateStatus, 'PATCH /api/admin/update/settings'>('/api/admin/update/settings', {
		method: 'PATCH',
		body: patch
	});
}

/** POST /api/admin/update/check: checks for a new release now. */
export function checkUpdateNow(): Promise<UpdateStatus> {
	return api<UpdateStatus, 'POST /api/admin/update/check'>('/api/admin/update/check', { method: 'POST' });
}

// Applying an update through the deployment provider (#153, #155, docs/contracts/updates/apply.json).

export type ProviderKind = 'manual' | 'portainer' | 'watchtower' | 'agent';
export type ProviderProblem =
	| 'unknown_provider'
	| 'missing_url'
	| 'bad_url'
	| 'insecure_url'
	| 'blocked_url'
	| 'missing_token'
	| 'ambiguous_secret'
	| 'bad_dir';
export type ApplyBlocked =
	| ''
	| 'no_provider'
	| 'provider_misconfigured'
	| 'check_disabled'
	| 'no_update'
	| 'target_changed'
	| 'image_pinned'
	| 'update_running';
export type ProviderFailure = 'unreachable' | 'blocked' | 'timeout' | 'unauthorized' | 'rejected' | 'not_writable';
export type AttemptState = 'requested' | 'sent' | 'rejected' | 'completed' | 'older' | 'timed_out';
export type ImagePinning = 'unknown' | 'moving' | 'release' | 'other';
/** What an update did with maintenance mode (#380): '' left it alone (it was already on). */
export type AttemptMaintenance = '' | 'on' | 'ended' | 'held';

export interface UpdateAttempt {
	id: number;
	requestedAt: string;
	/** The administrator's username; '' once that administrator was deleted. */
	actor: string;
	provider: Exclude<ProviderKind, 'manual'>;
	from: string;
	target: string;
	image: string;
	backupAt: string | null;
	backupSkipped: boolean;
	state: AttemptState;
	/** A failure kind, or 'older' / 'timed_out'. */
	error?: string;
	finishedAt: string | null;
	resultVersion?: string;
	maintenance: AttemptMaintenance;
}

export interface ApplyStatus {
	/** Never the provider's address or token: only whether it can be used. */
	provider: { kind: ProviderKind; configured: boolean; problem?: ProviderProblem; allowPrivate: boolean };
	image: { ref: string; repo: string; tag: string; pinning: ImagePinning };
	installed: string;
	target: { version: string; tag: string } | null;
	blocked: ApplyBlocked;
	backup: { lastAt: string | null; ageSeconds: number | null; fresh: boolean; maxAgeSeconds: number };
	running: UpdateAttempt | null;
	agent: { nonce: string; state: 'running' | 'done' | 'failed'; at: string; message?: string } | null;
	attempts: UpdateAttempt[];
	seed: {
		available: boolean;
		due: string[];
		running: boolean;
		lastRunAt: string | null;
		lastCount: number;
		failed: boolean;
	};
	waitSeconds: number;
}

export interface ApplyRequest {
	target: string;
	confirm: boolean;
	currentPassword?: string;
	code?: string;
	passkeyConfirmation?: string;
	skipBackup?: boolean;
}

/** GET /api/admin/update/apply: the state of the last update attempt. */
export function getApplyStatus(): Promise<ApplyStatus> {
	return api<ApplyStatus, 'GET /api/admin/update/apply'>('/api/admin/update/apply');
}

/**
 * POST /api/admin/update/apply: starts an update; `waitSeconds` is how long to wait before polling the restarted
 * server.
 */
export function applyUpdate(body: ApplyRequest): Promise<{ attempt: UpdateAttempt; waitSeconds: number }> {
	return api<{ attempt: UpdateAttempt; waitSeconds: number }, 'POST /api/admin/update/apply'>(
		'/api/admin/update/apply',
		{ method: 'POST', body }
	);
}

/** POST /api/admin/update/provider/test: checks that the update provider answers. */
export function testUpdateProvider(): Promise<{ ok: boolean; reason?: ProviderFailure }> {
	return api<{ ok: boolean; reason?: ProviderFailure }, 'POST /api/admin/update/provider/test'>(
		'/api/admin/update/provider/test',
		{ method: 'POST' }
	);
}

/** POST /api/admin/update/seed: starts the data seed run. */
export function runSeed(): Promise<{ seed: ApplyStatus['seed'] }> {
	return api<{ seed: ApplyStatus['seed'] }, 'POST /api/admin/update/seed'>('/api/admin/update/seed', {
		method: 'POST'
	});
}
