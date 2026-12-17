// Pure logic of applying an update from Settings -> Admin -> Updates (#153, #155, docs/contracts/updates/). The
// provider's address and token never reach the client: only its kind and whether it can be used.
import { t, type MessageKey } from '#lib/i18n/index.ts';
import { formatDateTime, formatRelativeFrom } from '#lib/i18n/format.ts';
import type {
	ApplyBlocked,
	ApplyStatus,
	AttemptState,
	ProviderFailure,
	ProviderProblem,
	UpdateAttempt
} from '#lib/api/adminUpdate.ts';
import { reauthError } from './reauth';

/** The image repository when QINQIN_IMAGE is not known. */
export const DEFAULT_REPO = 'ghcr.io/elaktrato/qinqin';

export const PROBLEM_TEXT: Readonly<Record<ProviderProblem, MessageKey>> = {
	unknown_provider: 'admin.update.apply.problem.unknownProvider',
	missing_url: 'admin.update.apply.problem.missingUrl',
	bad_url: 'admin.update.apply.problem.badUrl',
	insecure_url: 'admin.update.apply.problem.insecureUrl',
	blocked_url: 'admin.update.apply.problem.blockedUrl',
	missing_token: 'admin.update.apply.problem.missingToken',
	ambiguous_secret: 'admin.update.apply.problem.ambiguousSecret',
	bad_dir: 'admin.update.apply.problem.badDir'
};

export const FAILURE_TEXT: Readonly<Record<ProviderFailure, MessageKey>> = {
	unreachable: 'admin.update.apply.failure.unreachable',
	blocked: 'admin.update.apply.failure.blocked',
	timeout: 'admin.update.apply.failure.timeout',
	unauthorized: 'admin.update.apply.failure.unauthorized',
	rejected: 'admin.update.apply.failure.rejected',
	not_writable: 'admin.update.apply.failure.notWritable'
};

export const STATE_TEXT: Readonly<Record<AttemptState, MessageKey>> = {
	requested: 'admin.update.apply.state.requested',
	sent: 'admin.update.apply.state.sent',
	rejected: 'admin.update.apply.state.rejected',
	completed: 'admin.update.apply.state.completed',
	older: 'admin.update.apply.state.older',
	timed_out: 'admin.update.apply.state.timedOut'
};

export const BLOCKED_KEYS: Readonly<Record<Exclude<ApplyBlocked, ''>, MessageKey>> = {
	no_provider: 'admin.update.apply.blocked.noProvider',
	provider_misconfigured: 'admin.update.apply.blocked.providerMisconfigured',
	check_disabled: 'admin.update.apply.blocked.checkDisabled',
	no_update: 'admin.update.apply.blocked.noUpdate',
	target_changed: 'admin.update.apply.blocked.targetChanged',
	image_pinned: 'admin.update.apply.blocked.imagePinned',
	update_running: 'admin.update.apply.blocked.updateRunning'
};

function failureText(reason: unknown): string {
	return typeof reason === 'string' && Object.hasOwn(FAILURE_TEXT, reason)
		? t(FAILURE_TEXT[reason as ProviderFailure])
		: t('admin.update.apply.failure.rejected');
}

/** The sentence under the provider: its kind, or why it cannot be used. */
export function providerLine(p: ApplyStatus['provider']): string {
	if (p.problem) {
		const reason = Object.hasOwn(PROBLEM_TEXT, p.problem) ? t(PROBLEM_TEXT[p.problem]) : p.problem;
		return t('admin.update.apply.provider.problem', { reason });
	}
	switch (p.kind) {
		case 'portainer':
			return t('admin.update.apply.provider.portainer');
		case 'watchtower':
			return t('admin.update.apply.provider.watchtower');
		case 'agent':
			return t('admin.update.apply.provider.agent');
		default:
			return t('admin.update.apply.provider.manual');
	}
}

/** Why the update cannot be applied now. */
export function blockedText(b: Exclude<ApplyBlocked, ''>): string {
	return Object.hasOwn(BLOCKED_KEYS, b) ? t(BLOCKED_KEYS[b]) : b;
}

/** How old the newest backup is, and whether an update can use it. */
export function backupLine(b: ApplyStatus['backup']): string {
	const need = t('admin.update.apply.backup.needed');
	if (b.lastAt === null || b.ageSeconds === null) return `${t('admin.update.apply.backup.none')} ${need}`;
	const now = Date.now();
	const line = t('admin.update.apply.backup.age', { when: formatRelativeFrom(now - b.ageSeconds * 1000, now) });
	return b.fresh ? line : `${line} ${need}`;
}

/** The apply sheet's own choices; the administrator's proof is the confirm sheet's (#367). */
export interface ApplyForm {
	confirm: boolean;
	skipBackup: boolean;
	busy: boolean;
}

/** Whether "Update now" may be pressed; the server checks everything again. */
export function canSubmit(s: ApplyStatus, f: ApplyForm): boolean {
	return s.blocked === '' && s.target !== null && f.confirm && !f.busy && (s.backup.fresh || f.skipBackup);
}

function repoOf(image: ApplyStatus['image']): string {
	return image.repo || DEFAULT_REPO;
}

/** The image to set by hand: the release tag of the target (a moving tag would work too, but this one is exact). */
export function manualImage(s: ApplyStatus): string {
	return `${repoOf(s.image)}:${s.target ? s.target.tag : 'latest'}`;
}

/** The image of the version before an attempt: the way back (with the backup). */
export function rollbackImage(a: UpdateAttempt, image: ApplyStatus['image']): string {
	return `${repoOf(image)}:v${a.from}`;
}

/** One line of the update log. */
export function attemptLine(a: UpdateAttempt): string {
	const parts = [a.actor || t('admin.update.apply.log.deletedUser')];
	if (a.backupSkipped) parts.push(t('admin.update.apply.log.backupSkipped'));
	const reason = a.state === 'rejected' ? failureText(a.error) : '';
	parts.push(t(STATE_TEXT[a.state] ?? 'admin.update.apply.state.sent', { version: a.resultVersion ?? '', reason }));
	if (a.maintenance === 'held') parts.push(t('admin.update.apply.log.maintenanceHeld'));
	return t('admin.update.apply.log.line', {
		when: formatDateTime(a.requestedAt),
		from: a.from,
		target: a.target,
		rest: parts.join(t('admin.update.apply.log.separator'))
	});
}

/** The sentence for a refused apply; reauth refusals use their own wording. */
export function applyErrorText(code: string | undefined, body: Readonly<Record<string, unknown>>): string {
	switch (code) {
		case 'provider_failed':
			return t('admin.update.apply.error.providerFailed', { reason: failureText(body.reason) });
		case 'update_unavailable':
			return typeof body.reason === 'string' && Object.hasOwn(BLOCKED_KEYS, body.reason)
				? blockedText(body.reason as Exclude<ApplyBlocked, ''>)
				: t('admin.update.apply.error.generic');
		case 'backup_required':
			return t('admin.update.apply.error.backupRequired');
		case 'update_running':
			return t('admin.update.apply.blocked.updateRunning');
		case 'confirm_required':
			return t('admin.update.apply.error.confirmRequired');
	}
	return reauthError(code, t('admin.update.apply.error.generic'));
}

export interface WaitOptions {
	from: string;
	waitMs: number;
	intervalMs: number;
	fetchVersion: () => Promise<string>;
	now?: () => number;
	sleep?: (ms: number) => Promise<void>;
	signal?: AbortSignal;
	/** Each poll: the version that answered, or 'down'. */
	onTick?: (seen: string) => void;
}

export type WaitOutcome = { outcome: 'back'; version: string } | { outcome: 'timeout' } | { outcome: 'aborted' };

/** Polls GET /api/version (signed in: only then does it name the version) until another version than `from` answers, the wait ends, or it is aborted. */
export async function waitForVersion(o: WaitOptions): Promise<WaitOutcome> {
	const now = o.now ?? Date.now;
	const sleep = o.sleep ?? ((ms: number) => new Promise<void>((r) => setTimeout(r, ms)));
	const end = now() + o.waitMs;
	while (!o.signal?.aborted) {
		let seen = 'down';
		try {
			seen = await o.fetchVersion();
		} catch {
			// The server is restarting.
		}
		if (o.signal?.aborted) break;
		o.onTick?.(seen);
		if (seen !== 'down' && seen !== o.from) return { outcome: 'back', version: seen };
		if (now() >= end) return { outcome: 'timeout' };
		await sleep(o.intervalMs);
	}
	return { outcome: 'aborted' };
}
