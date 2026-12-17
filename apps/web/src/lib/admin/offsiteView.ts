// Pure logic of Settings -> Admin -> Backup -> Off-site backups (#233, docs/contracts/offsite-backup/). The secret
// access key, the WebDAV password and the passphrase are only ever typed in, sent once and forgotten: no answer
// carries them.
import { labelRecord, t } from '#lib/i18n/index.ts';
import { formatDateTime, formatWeekday } from '#lib/i18n/format.ts';
import type {
	OffsiteAnswer,
	OffsiteFrequency,
	OffsitePut,
	OffsiteRun,
	OffsiteS3,
	OffsiteSettings,
	OffsiteTarget,
	OffsiteWebDAV
} from '#lib/api/adminOffsite.ts';
import { apiErrorText } from '#lib/api/apiErrors.ts';
import { formatSize } from './storageView';

/** The contract's passphrase limits (characters; surrounding space does not count towards the minimum). */
export const PASSPHRASE_MIN = 12;
export const PASSPHRASE_MAX = 1024;
export const KEEP_MAX = 90;

/** The words of each run error code (the contract's `runErrors`). */
export const RUN_ERROR_TEXT: Readonly<Record<string, string>> = labelRecord({
	not_configured: 'admin.offsite.error.notConfigured',
	secret_unavailable: 'admin.offsite.error.secretUnavailable',
	no_key: 'admin.offsite.error.noKey',
	local_dir_unavailable: 'admin.offsite.error.localDirUnavailable',
	insufficient_storage: 'admin.offsite.error.insufficientStorage',
	too_large: 'admin.offsite.error.tooLarge',
	target_blocked: 'admin.offsite.error.targetBlocked',
	target_unreachable: 'admin.offsite.error.targetUnreachable',
	target_tls: 'admin.offsite.error.targetTls',
	target_denied: 'admin.offsite.error.targetDenied',
	target_not_found: 'admin.offsite.error.targetNotFound',
	target_error: 'admin.offsite.error.targetError',
	backup_failed: 'admin.offsite.error.backupFailed',
	interrupted: 'admin.offsite.error.interrupted',
	wrong_passphrase: 'admin.offsite.error.wrongPassphrase',
	no_backup: 'admin.offsite.error.noBackup',
	key_missing: 'admin.offsite.error.keyMissing',
	corrupt: 'admin.offsite.error.corrupt'
});

/** The words of each field invalid_offsite_setting names (the contract's `settingFields`). */
export const FIELD_TEXT: Readonly<Record<string, string>> = labelRecord({
	target: 'admin.offsite.field.target',
	endpoint: 'admin.offsite.field.endpoint',
	region: 'admin.offsite.field.region',
	bucket: 'admin.offsite.field.bucket',
	prefix: 'admin.offsite.field.prefix',
	accessKeyId: 'admin.offsite.field.accessKeyId',
	url: 'admin.offsite.field.url',
	username: 'admin.offsite.field.username',
	schedule: 'admin.offsite.field.schedule',
	keep: 'admin.offsite.field.keep'
});

export const TARGET_LABELS: Readonly<Record<OffsiteTarget, string>> = labelRecord({
	s3: 'admin.offsite.target.s3',
	webdav: 'admin.offsite.target.webdav',
	local: 'admin.offsite.target.local'
});

/** The form: the saved settings plus what the administrator types. */
export interface OffsiteDraft {
	enabled: boolean;
	target: OffsiteTarget;
	s3: OffsiteS3;
	webdav: OffsiteWebDAV;
	/** keep: send nothing (the stored one stays); replace: send `secret`. */
	secretChoice: 'keep' | 'replace';
	secret: string;
	frequency: OffsiteFrequency;
	weekday: number;
	time: string;
	timeZone: string;
	keep: number;
}

/** The off-site backup form for the stored settings; secrets start empty, with a stored secret kept unless replaced. */
export function draftFrom(s: OffsiteSettings): OffsiteDraft {
	return {
		enabled: s.enabled,
		target: s.target,
		s3: { ...s.s3 },
		webdav: { ...s.webdav },
		secretChoice: s.secret === 'set' ? 'keep' : 'replace',
		secret: '',
		frequency: s.frequency,
		weekday: s.weekday,
		time: s.time,
		timeZone: s.timeZone,
		keep: s.keep
	};
}

/** The PUT body without the re-authentication. */
export function payloadFrom(d: OffsiteDraft): Omit<OffsitePut, 'currentPassword' | 'code'> {
	const body: Omit<OffsitePut, 'currentPassword' | 'code'> = {
		enabled: d.enabled,
		target: d.target,
		s3: {
			...d.s3,
			endpoint: d.s3.endpoint.trim(),
			region: d.s3.region.trim(),
			bucket: d.s3.bucket.trim(),
			accessKeyId: d.s3.accessKeyId.trim()
		},
		webdav: { url: d.webdav.url.trim(), username: d.webdav.username.trim() },
		frequency: d.frequency,
		weekday: d.frequency === 'weekly' ? d.weekday : 0,
		time: d.time,
		timeZone: d.timeZone,
		keep: d.keep
	};
	if (d.target !== 'local' && d.secretChoice === 'replace') body.secret = d.secret;
	return body;
}

/**
 * Whether the server will ask for the secret again (secret_reentry_required): a remote target whose kind or
 * address fields differ from the saved ones (the prefix does not count), or a stored secret it cannot read.
 */
export function needsSecretAgain(saved: OffsiteSettings, d: OffsiteDraft): boolean {
	if (d.target === 'local' || saved.secret === 'none') return false;
	if (saved.secret === 'undecryptable' || saved.target !== d.target) return true;
	if (d.target === 's3') {
		const a = saved.s3;
		const b = d.s3;
		return (
			a.endpoint !== b.endpoint.trim().replace(/\/$/, '') ||
			a.region !== b.region.trim() ||
			a.bucket !== b.bucket.trim() ||
			a.pathStyle !== b.pathStyle ||
			a.accessKeyId !== b.accessKeyId.trim()
		);
	}
	const url = d.webdav.url.trim();
	return (
		saved.webdav.url !== (url.endsWith('/') ? url : `${url}/`) || saved.webdav.username !== d.webdav.username.trim()
	);
}

/** What is wrong with a new passphrase and its repetition: '' when nothing. */
export function passphraseProblem(p: string, again: string): '' | 'short' | 'long' | 'mismatch' {
	if ([...p.trim()].length < PASSPHRASE_MIN) return 'short';
	if ([...p].length > PASSPHRASE_MAX) return 'long';
	if (p !== again) return 'mismatch';
	return '';
}

/** The sentence of a passphrase problem ('' for none). */
export function passphraseText(problem: '' | 'short' | 'long' | 'mismatch'): string {
	if (problem === 'short') return t('admin.offsite.passphrase.short');
	if (problem === 'long') return t('admin.offsite.passphrase.long');
	if (problem === 'mismatch') return t('admin.offsite.passphrase.mismatch');
	return '';
}

/** The time zones to choose from: UTC first, then the saved one and the browser's list, sorted. */
export function zoneList(supported: readonly string[] | undefined, current: string): string[] {
	const rest = new Set((supported ?? []).filter((z) => z !== 'UTC'));
	if (current && current !== 'UTC') rest.add(current);
	return ['UTC', ...[...rest].sort()];
}

/** The weekdays 0 (Sunday) to 6 with their names in the interface language. */
export function weekdayOptions(): { value: number; label: string }[] {
	// A week of learner days from Sunday 2026-11-29: formatWeekday names a day without any zone shift.
	const days = ['2026-11-29', '2026-11-30', '2026-12-01', '2026-12-02', '2026-12-03', '2026-12-04', '2026-12-05'];
	return days.map((day, i) => ({ value: i, label: formatWeekday(day) }));
}

function runError(code: string): string {
	return Object.hasOwn(RUN_ERROR_TEXT, code) ? RUN_ERROR_TEXT[code] : code;
}

/**
 * The status sentences: a schedule paused by a restore, a running job, the last success, a newer failure, the last
 * restore test, the next run.
 */
export function statusLines(a: OffsiteAnswer): string[] {
	const out: string[] = [];
	const st = a.status;
	if (st.pausedByRestore === true) out.push(t('admin.offsite.status.pausedByRestore'));
	if (st.running) {
		const key =
			st.running.kind === 'backup' ? 'admin.offsite.status.runningBackup' : 'admin.offsite.status.runningTest';
		out.push(t(key, { time: formatDateTime(st.running.startedAt) }));
	}
	if (st.lastSuccess) {
		out.push(
			t('admin.offsite.status.lastSuccess', {
				time: formatDateTime(st.lastSuccess.finishedAt ?? st.lastSuccess.startedAt),
				size: formatSize(st.lastSuccess.bytes)
			})
		);
	} else {
		out.push(t('admin.offsite.status.never'));
	}
	if (st.lastFailure && (!st.lastSuccess || st.lastFailure.id > st.lastSuccess.id)) {
		out.push(
			t('admin.offsite.status.lastFailure', {
				time: formatDateTime(st.lastFailure.startedAt),
				reason: runError(st.lastFailure.error)
			})
		);
	}
	if (st.lastRestoreTest && st.lastRestoreTest.status !== 'running') {
		out.push(
			st.lastRestoreTest.status === 'ok'
				? t('admin.offsite.status.testOk', { time: formatDateTime(st.lastRestoreTest.startedAt) })
				: t('admin.offsite.status.testFailed', {
						time: formatDateTime(st.lastRestoreTest.startedAt),
						reason: runError(st.lastRestoreTest.error)
					})
		);
	}
	out.push(
		st.nextRunAt
			? t('admin.offsite.status.next', { time: formatDateTime(st.nextRunAt) })
			: t('admin.offsite.status.off')
	);
	return out;
}

/** One line of the run list. */
export function runLine(r: OffsiteRun): string {
	const kind = r.kind === 'backup' ? t('admin.offsite.runs.backup') : t('admin.offsite.runs.test');
	const trigger = r.trigger === 'schedule' ? t('admin.offsite.runs.schedule') : t('admin.offsite.runs.manual');
	const time = formatDateTime(r.startedAt);
	if (r.status === 'running') return t('admin.offsite.runs.running', { time, kind, trigger });
	if (r.status === 'ok') return t('admin.offsite.runs.ok', { time, kind, trigger, size: formatSize(r.bytes) });
	return t('admin.offsite.runs.failed', { time, kind, trigger, reason: runError(r.error) });
}

/** The sentence for an error answer: a field, a missing piece of the setup, else the catalogue text, else fallback. */
export function offsiteError(
	code: string | undefined,
	body: Readonly<Record<string, unknown>> | undefined,
	fallback: string
): string {
	if (code === 'invalid_offsite_setting') {
		const f = body?.field;
		return typeof f === 'string' && Object.hasOwn(FIELD_TEXT, f) ? FIELD_TEXT[f] : fallback;
	}
	if (code === 'offsite_not_ready') {
		const r = body?.reason;
		return typeof r === 'string' && Object.hasOwn(RUN_ERROR_TEXT, r)
			? t('admin.offsite.error.notReady', { reason: RUN_ERROR_TEXT[r] })
			: fallback;
	}
	return code ? apiErrorText(code) : fallback;
}
