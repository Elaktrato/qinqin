// The maintenance panel's pure rules (#340): the form's expected end in the
// device's own time (an <input type="datetime-local"> value) to and from the
// server's RFC 3339, the limits, and the status line.
import { t } from '#lib/i18n/index.ts';
import { formatDateTime } from '#lib/i18n/format.ts';
import type { AdminMaintenance, MaintenanceChange } from '#lib/api/adminMaintenance.ts';

export const MAX_MESSAGE = 500;

function pad(n: number): string {
	return String(n).padStart(2, '0');
}

/** localInputValue: an RFC 3339 time as a datetime-local value in the device's zone; '' for none. */
export function localInputValue(iso: string | null): string {
	if (iso === null) return '';
	const d = new Date(iso);
	if (Number.isNaN(d.getTime())) return '';
	return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/** fromLocalInput: a datetime-local value (device zone) as RFC 3339 UTC; null for empty or invalid. */
export function fromLocalInput(value: string): string | null {
	if (value.trim() === '') return null;
	const d = new Date(value);
	return Number.isNaN(d.getTime()) ? null : d.toISOString().replace(/\.\d{3}Z$/, 'Z');
}

/** messageLength counts characters as the server does (code points). */
export function messageLength(message: string): number {
	return [...message.trim()].length;
}

export interface MaintenanceForm {
	message: string;
	/** A datetime-local value, '' for none. */
	until: string;
}

/** formError: what keeps the form from being sent, or ''. */
export function formError(form: MaintenanceForm, nowMs: number): string {
	if (messageLength(form.message) > MAX_MESSAGE) return t('admin.maintenance.tooLong', { max: MAX_MESSAGE });
	if (form.until.trim() !== '') {
		const at = fromLocalInput(form.until);
		if (at === null || Date.parse(at) <= nowMs) return t('admin.maintenance.untilPast');
	}
	return '';
}

/** startChange: the PUT body that starts maintenance (or changes its message and end). */
export function startChange(form: MaintenanceForm): MaintenanceChange {
	return { active: true, message: form.message.trim(), until: fromLocalInput(form.until) };
}

/** statusLine: one sentence about the state. */
export function statusLine(m: AdminMaintenance): string {
	if (!m.active) return t('admin.maintenance.statusOff');
	return m.since === null
		? t('admin.maintenance.statusOn')
		: t('admin.maintenance.statusOnSince', { time: formatDateTime(m.since) });
}
