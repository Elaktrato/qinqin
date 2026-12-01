// API errors shown by code (issue #73, spec "Server-side text"): the server's `message` is an English sentence
// for developers and logs; the interface shows the catalogue text of the `error` code. Every code of
// docs/contracts/auth/errors.json has a key (apiErrors.test.ts reads the file); a code this version does not know
// (a newer server) shows `apiError.unknown` with the code.
import { t, type MessageKey } from '$lib/i18n';
import { ApiError } from './client';
import { ShownError, UserError } from './userError';

export const API_ERROR_KEYS: Readonly<Record<string, MessageKey>> = {
	bad_request: 'apiError.badRequest',
	unauthorized: 'apiError.unauthorized',
	bad_credentials: 'apiError.badCredentials',
	forbidden: 'apiError.forbidden',
	registration_closed: 'apiError.registrationClosed',
	invite_invalid: 'apiError.inviteInvalid',
	email_required: 'apiError.emailRequired',
	email_disabled: 'apiError.emailDisabled',
	invalid_email: 'apiError.invalidEmail',
	email_taken: 'apiError.emailTaken',
	mail_unavailable: 'apiError.mailUnavailable',
	invalid_language: 'apiError.invalidLanguage',
	invalid_host: 'apiError.invalidHost',
	smtp_host_blocked: 'apiError.smtpHostBlocked',
	invalid_port: 'apiError.invalidPort',
	invalid_tls: 'apiError.invalidTls',
	credentials_need_tls: 'apiError.credentialsNeedTls',
	invalid_public_url: 'apiError.invalidPublicUrl',
	password_reentry_required: 'apiError.passwordReentryRequired',
	recipient_required: 'apiError.recipientRequired',
	secret_unavailable: 'apiError.secretUnavailable',
	smtp_test_failed: 'apiError.smtpTestFailed',
	code_invalid: 'apiError.codeInvalid',
	challenge_expired: 'apiError.challengeExpired',
	nothing_to_verify: 'apiError.nothingToVerify',
	setup_expired: 'apiError.setupExpired',
	not_enabled: 'apiError.notEnabled',
	email_unverified: 'apiError.emailUnverified',
	mfa_required: 'apiError.mfaRequired',
	method_unavailable: 'apiError.methodUnavailable',
	email_login_unavailable: 'apiError.emailLoginUnavailable',
	password_login_required: 'apiError.passwordLoginRequired',
	mail_outage: 'apiError.mailOutage',
	last_admin: 'apiError.lastAdmin',
	self_target: 'apiError.selfTarget',
	invalid_request: 'apiError.invalidRequest',
	token_invalid: 'apiError.tokenInvalid',
	confirm_mismatch: 'apiError.confirmMismatch',
	password_required: 'apiError.passwordRequired',
	invalid_invite: 'apiError.invalidInvite',
	invalid_setting: 'apiError.invalidSetting',
	account_disabled: 'apiError.accountDisabled',
	password_change_required: 'apiError.passwordChangeRequired',
	mfa_enrollment_required: 'apiError.mfaEnrollmentRequired',
	wrong_password: 'apiError.wrongPassword',
	current_password_required: 'apiError.currentPasswordRequired',
	export_running: 'apiError.exportRunning',
	export_no_cards: 'apiError.exportNoCards',
	export_no_anki_cards: 'apiError.exportNoAnkiCards',
	export_too_large: 'apiError.exportTooLarge',
	restore_running: 'apiError.restoreRunning',
	backup_running: 'apiError.backupRunning',
	stage_not_ready: 'apiError.stageNotReady',
	unresolved_entries: 'apiError.unresolvedEntries',
	unsupported_media_type: 'apiError.unsupportedMediaType',
	backup_too_large: 'apiError.backupTooLarge',
	restore_busy: 'apiError.restoreBusy',
	backup_too_many_events: 'apiError.backupTooManyEvents',
	backup_invalid: 'apiError.backupInvalid',
	backup_version_unsupported: 'apiError.backupVersionUnsupported',
	backup_too_large_to_restore: 'apiError.backupTooLargeToRestore',
	insufficient_storage: 'apiError.insufficientStorage',
	not_found: 'apiError.notFound',
	username_taken: 'apiError.usernameTaken',
	too_large: 'apiError.tooLarge',
	weak_password: 'apiError.weakPassword',
	invalid_username: 'apiError.invalidUsername',
	rate_limited: 'apiError.rateLimited',
	push_unavailable: 'apiError.pushUnavailable',
	no_subscription: 'apiError.noSubscription',
	too_many_subscriptions: 'apiError.tooManySubscriptions',
	delivery_failed: 'apiError.deliveryFailed',
	internal: 'apiError.internal',
	busy: 'apiError.busy',
	token_not_allowed: 'apiError.tokenNotAllowed',
	token_read_only: 'apiError.tokenReadOnly',
	token_workspace: 'apiError.tokenWorkspace',
	study_row_unreadable: 'apiError.studyRowUnreadable',
	sync_collection_moved: 'apiError.syncCollectionMoved',
	sync_page_invalid: 'apiError.syncPageInvalid',
	events_page_invalid: 'apiError.eventsPageInvalid',
	sync_cursor_expired: 'apiError.syncCursorExpired',
	package_not_found: 'apiError.packageNotFound',
	package_revision_gone: 'apiError.packageRevisionGone',
	download_busy: 'apiError.downloadBusy',
	token_limit: 'apiError.tokenLimit',
	invalid_token_request: 'apiError.invalidTokenRequest',
	no_key: 'apiError.noKey',
	no_selection: 'apiError.noSelection',
	provider_disabled: 'apiError.providerDisabled',
	invalid_model: 'apiError.invalidModel',
	invalid_key: 'apiError.invalidKey',
	no_access: 'apiError.noAccess',
	no_vision: 'apiError.noVision',
	no_speech: 'apiError.noSpeech',
	unknown_provider: 'apiError.unknownProvider',
	endpoint_blocked: 'apiError.endpointBlocked',
	invalid_endpoint: 'apiError.invalidEndpoint',
	key_rejected: 'apiError.keyRejected',
	key_undecryptable: 'apiError.keyUndecryptable',
	ai_disabled: 'apiError.aiDisabled',
	quota: 'apiError.quota',
	model_unavailable: 'apiError.modelUnavailable',
	refused: 'apiError.refused',
	truncated: 'apiError.truncated',
	bad_reply: 'apiError.badReply',
	in_flight: 'apiError.inFlight',
	too_long: 'apiError.tooLong',
	empty: 'apiError.empty',
	photo_too_large: 'apiError.photoTooLarge',
	unsupported_image: 'apiError.unsupportedImage',
	animated_image: 'apiError.animatedImage',
	image_too_large: 'apiError.imageTooLarge',
	too_many_photos: 'apiError.tooManyPhotos',
	conversation_full: 'apiError.conversationFull',
	conversation_limit: 'apiError.conversationLimit',
	thread_full: 'apiError.threadFull',
	followups_full: 'apiError.followupsFull',
	no_review: 'apiError.noReview',
	review_changed: 'apiError.reviewChanged',
	annotation_not_found: 'apiError.annotationNotFound',
	wrong_language: 'apiError.wrongLanguage',
	examples_full: 'apiError.examplesFull',
	ocr_unavailable: 'apiError.ocrUnavailable',
	ocr_language_missing: 'apiError.ocrLanguageMissing',
	ocr_failed: 'apiError.ocrFailed',
	conflict: 'apiError.conflict',
	method_not_allowed: 'apiError.methodNotAllowed',
	range_not_satisfiable: 'apiError.rangeNotSatisfiable',
	precondition_failed: 'apiError.preconditionFailed',
	not_implemented: 'apiError.notImplemented',
	workspace_not_found: 'apiError.workspaceNotFound',
	workspace_exists: 'apiError.workspaceExists',
	last_workspace: 'apiError.lastWorkspace',
	language_unknown: 'apiError.languageUnknown',
	language_built_in: 'apiError.languageBuiltIn',
	language_in_use: 'apiError.languageInUse',
	pack_invalid: 'apiError.packInvalid',
	pack_type_unsupported: 'apiError.packTypeUnsupported',
	pack_language_required: 'apiError.packLanguageRequired',
	pack_staged: 'apiError.packStaged',
	pack_import_running: 'apiError.packImportRunning',
	import_busy: 'apiError.importBusy',
	import_unsupported: 'apiError.importUnsupported',
	// Your themes (#311).
	theme_invalid: 'apiError.themeInvalid',
	theme_contrast: 'apiError.themeContrast',
	theme_limit: 'apiError.themeLimit',
	import_encoding: 'apiError.importEncoding',
	import_empty: 'apiError.importEmpty',
	url_blocked: 'apiError.urlBlocked',
	fetch_failed: 'apiError.fetchFailed',
	book_exists: 'apiError.bookExists',
	bookmark_limit: 'apiError.bookmarkLimit',
	highlight_limit: 'apiError.highlightLimit',
	highlight_overlap: 'apiError.highlightOverlap',
	epub_unreadable: 'apiError.epubUnreadable',
	language_mismatch: 'apiError.languageMismatch',
	source_unavailable: 'apiError.sourceUnavailable',
	source_language_unavailable: 'apiError.sourceLanguageUnavailable',
	unknown_time_zone: 'apiError.unknownTimeZone',
	too_many_changes: 'apiError.tooManyChanges',
	licence_mismatch: 'apiError.licenceMismatch',
	upload_timeout: 'apiError.uploadTimeout'
};

/** The interface text of an API error code; an unknown code gives "Something went wrong (<code>)." */
export function apiErrorText(code: string): string {
	return Object.hasOwn(API_ERROR_KEYS, code) ? t(API_ERROR_KEYS[code]) : t('apiError.unknown', { code });
}

/**
 * What a screen shows for a failed operation: the catalogue text of a known API error code, the translated text of
 * a UserError, otherwise the screen's own `fallback` ("Could not save the email address.") — never the server's
 * English `message` and never an `Error`'s developer text (#168; the i18n lint's `errmsg` rule).
 */
export function errorText(err: unknown, fallback: string): string {
	if (err instanceof UserError) return t(err.key, err.args);
	if (err instanceof ShownError) return err.text;
	const code = err instanceof ApiError ? err.code : undefined;
	return code !== undefined && Object.hasOwn(API_ERROR_KEYS, code) ? t(API_ERROR_KEYS[code]) : fallback;
}

/**
 * The one place a server sentence reaches the interface (spec Ruling, #168): the English reason of a 400
 * `pack_invalid` (the pack validator names the rule a pack breaks, never a server path), shown to the administrator
 * under the translated text, marked as English detail. '' for anything else.
 */
export function packErrorDetail(err: unknown): string {
	if (!(err instanceof ApiError) || err.code !== 'pack_invalid') return '';
	const detail = err.body?.message;
	return typeof detail === 'string' ? detail.trim() : '';
}
