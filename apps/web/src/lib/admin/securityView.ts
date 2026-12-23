import type { AuditEvent, AuthSettings, EmailPolicy, Registration } from '#lib/api/adminSettings.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';

type Choice<V> = { value: V; readonly label: string; readonly hint: string };

function choice<V>(value: V, label: MessageKey, hint: MessageKey): Choice<V> {
	return {
		value,
		get label() {
			return t(label);
		},
		get hint() {
			return t(hint);
		}
	};
}

export const REGISTRATION_CHOICES: ReadonlyArray<Choice<Registration>> = [
	choice('closed', 'admin.security.registration.closed', 'admin.security.registration.closedHint'),
	choice('invite', 'admin.security.registration.invite', 'admin.security.registration.inviteHint'),
	choice('approval', 'admin.security.registration.approval', 'admin.security.registration.approvalHint'),
	choice('open', 'admin.security.registration.open', 'admin.security.registration.openHint')
];

export const EMAIL_CHOICES: ReadonlyArray<Choice<EmailPolicy>> = [
	choice('off', 'admin.security.email.off', 'admin.security.email.offHint'),
	choice('optional', 'admin.security.email.optional', 'admin.security.email.optionalHint'),
	choice('required', 'admin.security.email.required', 'admin.security.email.requiredHint')
];

export interface SwitchState {
	available: boolean;
	/** The sentence shown instead of the switch while it is unavailable. */
	reason: string;
}

/** The note that a setting needs a mail server first. */
export function needsEmail(): string {
	return t('admin.security.needsEmail');
}

/** The two mail-dependent switches: hidden behind a sentence while mail is not configured. */
export function switchStates(s: Pick<AuthSettings, 'mail'>): { mfa: SwitchState; emailCode: SwitchState } {
	const ok = s.mail.configured;
	return {
		mfa: { available: ok, reason: ok ? '' : needsEmail() },
		emailCode: { available: ok, reason: ok ? '' : needsEmail() }
	};
}

const ACTION_TEXT: Record<string, MessageKey> = {
	user_created: 'admin.audit.action.userCreated',
	user_deleted: 'admin.audit.action.userDeleted',
	account_deleted: 'admin.audit.action.accountDeleted',
	user_disabled: 'admin.audit.action.userDisabled',
	user_enabled: 'admin.audit.action.userEnabled',
	admin_granted: 'admin.audit.action.adminGranted',
	admin_revoked: 'admin.audit.action.adminRevoked',
	password_changed: 'admin.audit.action.passwordChanged',
	password_change_forced: 'admin.audit.action.passwordChangeForced',
	reset_link_issued: 'admin.audit.action.resetLinkIssued',
	password_reset: 'admin.audit.action.passwordReset',
	invite_created: 'admin.audit.action.inviteCreated',
	invite_revoked: 'admin.audit.action.inviteRevoked',
	invite_used: 'admin.audit.action.inviteUsed',
	registration_approved: 'admin.audit.action.registrationApproved',
	correction_approved: 'admin.audit.action.correctionApproved',
	correction_rejected: 'admin.audit.action.correctionRejected',
	correction_reverted: 'admin.audit.action.correctionReverted',
	registration_denied: 'admin.audit.action.registrationDenied',
	registration_expired: 'admin.audit.action.registrationExpired',
	settings_changed: 'admin.audit.action.settingsChanged',
	sessions_revoked: 'admin.audit.action.sessionsRevoked',
	mfa_reset: 'admin.audit.action.mfaReset',
	avatar_removed: 'admin.audit.action.avatarRemoved',
	data_exported: 'admin.audit.action.dataExported',
	data_restored: 'admin.audit.action.dataRestored',
	server_backup_created: 'admin.audit.action.serverBackupCreated',
	ai_audio_cleared: 'admin.audit.action.aiAudioCleared',
	safety_exports_pruned: 'admin.audit.action.safetyExportsPruned',
	storage_quota_changed: 'admin.audit.action.storageQuotaChanged',
	storage_orphans_removed: 'admin.audit.action.storageOrphansRemoved',
	health_repair: 'admin.audit.action.healthRepair',
	health_orphans_removed: 'admin.audit.action.healthOrphansRemoved',
	offsite_backup_configured: 'admin.audit.action.offsiteBackupConfigured',
	offsite_backup_key_created: 'admin.audit.action.offsiteBackupKeyCreated',
	offsite_backup_started: 'admin.audit.action.offsiteBackupStarted',
	offsite_backup_restore_tested: 'admin.audit.action.offsiteBackupRestoreTested',
	update_requested: 'admin.audit.action.updateRequested',
	update_failed: 'admin.audit.action.updateFailed',
	update_completed: 'admin.audit.action.updateCompleted',
	packs_reseeded: 'admin.audit.action.packsReseeded',
	packs_seeded: 'admin.audit.action.packsSeeded',
	bulk_password_change_forced: 'admin.audit.action.bulkPasswordChangeForced',
	bulk_signed_out: 'admin.audit.action.bulkSignedOut',
	password_expired: 'admin.audit.action.passwordExpired',
	inactive_warned: 'admin.audit.action.inactiveWarned',
	inactive_notified: 'admin.audit.action.inactiveNotified',
	inactive_cleared: 'admin.audit.action.inactiveCleared',
	inactive_disabled: 'admin.audit.action.inactiveDisabled',
	inactive_deleted: 'admin.audit.action.inactiveDeleted',
	inactivity_policy_changed: 'admin.audit.action.inactivityPolicyChanged',
	inactivity_exempt_set: 'admin.audit.action.inactivityExemptSet',
	maintenance_started: 'admin.audit.action.maintenanceStarted',
	maintenance_updated: 'admin.audit.action.maintenanceUpdated',
	maintenance_ended: 'admin.audit.action.maintenanceEnded',
	branding_changed: 'admin.audit.action.brandingChanged',
	legal_page_changed: 'admin.audit.action.legalPageChanged',
	pack_installed: 'admin.audit.action.packInstalled',
	pack_uninstalled: 'admin.audit.action.packUninstalled',
	language_added: 'admin.audit.action.languageAdded',
	language_removed: 'admin.audit.action.languageRemoved',
	ai_endpoint_created: 'admin.audit.action.aiEndpointCreated',
	ai_endpoint_changed: 'admin.audit.action.aiEndpointChanged',
	ai_endpoint_removed: 'admin.audit.action.aiEndpointRemoved',
	ai_budget_changed: 'admin.audit.action.aiBudgetChanged',
	group_book_removed: 'admin.audit.action.groupBookRemoved',
	group_dictionary_added: 'admin.audit.action.groupDictionaryAdded',
	group_dictionary_removed: 'admin.audit.action.groupDictionaryRemoved',
	shared_deck_removed: 'admin.audit.action.sharedDeckRemoved',
	report_action: 'admin.audit.action.reportAction',
	problem_report_updated: 'admin.audit.action.problemReportUpdated',
	problem_report_deleted: 'admin.audit.action.problemReportDeleted',
	problem_report_key_created: 'admin.audit.action.problemReportKeyCreated',
	problem_report_key_revoked: 'admin.audit.action.problemReportKeyRevoked'
};

/** The minimum lengths offered (12 to 128, #316), with the stored one even when it is not a usual step. */
export function minLengthChoices(current: number): number[] {
	return [...new Set([12, 14, 16, 20, 24, 32, current])].filter((n) => n >= 12 && n <= 128).sort((a, b) => a - b);
}

/** The maximum ages offered in days (0: none), with the stored one. */
export function maxAgeChoices(current: number): number[] {
	return [...new Set([0, 30, 90, 180, 365, current])].filter((d) => d >= 0 && d <= 3650).sort((a, b) => a - b);
}

/** The words for an audit action ("created the account"); an unknown action is its own word. */
export function auditActionText(action: string): string {
	return Object.hasOwn(ACTION_TEXT, action) ? t(ACTION_TEXT[action]) : action.replaceAll('_', ' ');
}

/** One sentence per audit event: "alice: created the account bobby". */
export function auditLine(e: AuditEvent): string {
	const who = e.actor?.name || t('admin.audit.system');
	const what = auditActionText(e.action);
	let line = t('admin.audit.line', { who, what });
	if (e.target && e.target.id !== e.actor?.id) line = t('admin.audit.withTarget', { line, target: e.target.name });
	if (typeof e.detail?.field === 'string') line = t('admin.audit.withField', { line, field: e.detail.field });
	return line;
}
