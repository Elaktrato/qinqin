// The activity log's view (#367; AdminAudit board): the server's audit events (GET /api/admin/audit, newest first)
// grouped by the viewer's day, under underline filters. The log holds no addresses, tokens or IPs (the server's
// audit vocabulary, server/internal/auth/audit.go, refuses them), and nobody can edit or delete an entry.
import type { AuditEvent } from '#lib/api/adminSettings.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';
import { formatDate, formatTime } from '#lib/i18n/format.ts';
import { auditLine } from './securityView';

export const AUDIT_FILTERS = ['all', 'admin', 'signins', 'reports'] as const;
export type AuditFilter = (typeof AUDIT_FILTERS)[number];
export type AuditKind = Exclude<AuditFilter, 'all'>;

export const AUDIT_FILTER_KEYS: Readonly<Record<AuditFilter, MessageKey>> = {
	all: 'admin.audit.filter.all',
	admin: 'admin.audit.filter.admin',
	signins: 'admin.audit.filter.signins',
	reports: 'admin.audit.filter.reports'
};

// A person's own sign-in and security events; everything else an administrator or the server did.
const SIGNINS =
	/^(oidc_|password_(changed|reset|expired)$|mfa_(enabled|disabled)$|passkey_|recovery_code|token_|email_change|email_changed$|email_verified$|invite_used$)/;
// Reports and moderation: reports, their actions, shared-deck takedowns and approvals, correction decisions.
const REPORTS = /^(report_|shared_deck_(removed|approved|approval_changed)$|approve$|reject$|revert$)/;

/** The activity log filter an audit action belongs to: sign-ins, reports, or admin. */
export function auditKind(action: string): AuditKind {
	if (SIGNINS.test(action)) return 'signins';
	if (REPORTS.test(action)) return 'reports';
	return 'admin';
}

export interface AuditItem {
	id: number;
	/** The actor's name, or "System" for the server's own jobs. */
	who: string;
	/** The whole sentence ("alice disabled the account (bobby)"). */
	text: string;
	time: string;
	at: string;
}

export interface AuditDay {
	key: string;
	label: string;
	items: AuditItem[];
}

const dayKey = (d: Date) => `${d.getFullYear()}-${d.getMonth() + 1}-${d.getDate()}`;

/** The events of `filter`, grouped by the viewer's local day (Today, Yesterday, then the date). */
export function auditDays(events: readonly AuditEvent[], filter: AuditFilter, now: Date): AuditDay[] {
	const today = dayKey(now);
	const yesterday = dayKey(new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1));
	const days: AuditDay[] = [];
	for (const e of events) {
		if (filter !== 'all' && auditKind(e.action) !== filter) continue;
		const at = new Date(e.at);
		const key = dayKey(at);
		let day = days.at(-1);
		if (!day || day.key !== key) {
			const label =
				key === today
					? t('admin.audit.today')
					: key === yesterday
						? t('admin.audit.yesterday')
						: formatDate(at);
			day = { key, label, items: [] };
			days.push(day);
		}
		day.items.push({
			id: e.id,
			who: e.actor?.name || t('admin.audit.system'),
			text: auditLine(e),
			time: formatTime(at),
			at: e.at
		});
	}
	return days;
}
