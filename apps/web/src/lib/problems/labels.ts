// The words for a problem report's kind and status (docs/contracts/problem-reports/); an unknown code is its own
// word, so a newer server's value still reads.
import { t, type MessageKey } from '#lib/i18n/index.ts';

const KIND_KEYS: Readonly<Record<string, MessageKey>> = {
	bug: 'problems.kind.bug',
	content: 'problems.kind.content',
	idea: 'problems.kind.idea',
	other: 'problems.kind.other'
};

const STATUS_KEYS: Readonly<Record<string, MessageKey>> = {
	new: 'problems.status.new',
	seen: 'problems.status.seen',
	filed: 'problems.status.filed',
	closed: 'problems.status.closed'
};

// The reporter's own list says received for both new and seen: whether an administrator opened it is theirs.
const OWN_STATUS_KEYS: Readonly<Record<string, MessageKey>> = {
	new: 'problems.mine.received',
	seen: 'problems.mine.received',
	filed: 'problems.mine.filed',
	closed: 'problems.mine.closed'
};

/** kindLabel: the words of a report kind; an unknown kind as it is. */
export function kindLabel(kind: string): string {
	return Object.hasOwn(KIND_KEYS, kind) ? t(KIND_KEYS[kind]) : kind;
}

/** statusLabel: the words of a report status in the inbox; an unknown status as it is. */
export function statusLabel(status: string): string {
	return Object.hasOwn(STATUS_KEYS, status) ? t(STATUS_KEYS[status]) : status;
}

/** ownStatusLabel: the words of a report status as its reporter sees it; an unknown status as it is. */
export function ownStatusLabel(status: string): string {
	return Object.hasOwn(OWN_STATUS_KEYS, status) ? t(OWN_STATUS_KEYS[status]) : status;
}

/** errorLine: a recent error as the inbox lists it, "/grammar/[...rest] TypeError: Cannot read …" (data, not words). */
export function errorLine({ route, name, message: text }: { route: string; name: string; message: string }): string {
	return [route, `${name}:`, text].filter(Boolean).join(' ');
}
