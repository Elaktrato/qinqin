// What the Access tokens section of Settings → Account shows, derived from
// GET /api/account/tokens (docs/contracts/auth/tokens.json). Pure: the clock
// is passed in. The token itself never passes through here except into the
// example command of the one-time view.
import { t } from '../i18n';
import { relativeTime } from './sessionsView';
import { TOKEN_PREFIX } from './tokensFormat';

export interface TokenDto {
	id: number;
	name: string;
	hint: string;
	scope: 'read' | 'write';
	workspaceId: number | null;
	createdAt: string;
	expiresAt: string;
	lastUsedAt: string | null;
	expired: boolean;
}

export const EXPIRY_CHOICES = [7, 30, 90, 365] as const;
export const DEFAULT_EXPIRY = 90;
export const MAX_EXPIRY = 365;
export const MAX_TOKEN_NAME = 64;
/** A live token that expires within this many days is flagged (#328). */
export const EXPIRY_WARNING_DAYS = 7;

/** The server's token lifetime, from the list answer (defaultDays, maxDays). */
export interface TokenLifetime {
	defaultDays: number;
	maxDays: number;
}

export const DEFAULT_LIFETIME: TokenLifetime = { defaultDays: DEFAULT_EXPIRY, maxDays: MAX_EXPIRY };

/** A lifetime from an answer, the built-in one when it is missing or wrong. */
export function lifetimeOf(body: { defaultDays?: unknown; maxDays?: unknown } | null | undefined): TokenLifetime {
	const def = body?.defaultDays;
	const max = body?.maxDays;
	if (!Number.isInteger(def) || !Number.isInteger(max)) return DEFAULT_LIFETIME;
	const d = def as number;
	const m = max as number;
	if (m < 1 || m > MAX_EXPIRY || d < 1 || d > m) return DEFAULT_LIFETIME;
	return { defaultDays: d, maxDays: m };
}

/** The form's choices: the usual ones up to the longest, plus the default and the longest. */
export function expiryChoices(life: TokenLifetime): number[] {
	const { defaultDays, maxDays } = lifetimeOf(life);
	const set = new Set<number>([...EXPIRY_CHOICES.filter((d) => d <= maxDays), defaultDays, maxDays]);
	return [...set].sort((a, b) => a - b);
}

export interface TokenRow {
	id: number;
	name: string;
	/** "qq_pat_3f9a1c…": the stored hint, never the token. */
	masked: string;
	scopeLabel: string;
	workspaceLabel: string;
	expiryText: string;
	lastUsedText: string;
	expired: boolean;
	/** Live and expiring within EXPIRY_WARNING_DAYS. */
	expiresSoon: boolean;
}

const HOUR = 3600 * 1000;
const DAY = 24 * HOUR;

/** "Expires in 12 days", "Expires in 3 hours", "Expired" ('' for a bad date). */
export function expiryText(iso: string, expired: boolean, now: Date): string {
	const at = new Date(iso);
	if (Number.isNaN(at.getTime())) return '';
	const left = at.getTime() - now.getTime();
	if (expired || left <= 0) return t('settings.tokens.expired');
	// Rounded: a token made for 7 days reads "7 days" a few minutes later.
	if (left >= DAY) return t('settings.tokens.expiresInDays', { count: Math.round(left / DAY) });
	if (left >= HOUR) return t('settings.tokens.expiresInHours', { count: Math.floor(left / HOUR) });
	return t('settings.tokens.expiresSoon');
}

function workspaceLabel(id: number | null, workspaces: { id: number; name: string }[]): string {
	if (id === null) return t('settings.tokens.allWorkspaces');
	const ws = workspaces.find((w) => w.id === id);
	if (!ws) return t('settings.tokens.deletedWorkspace');
	return ws.name.trim() || t('settings.tokens.workspaceN', { id });
}

function lastUsed(iso: string, now: Date, tz?: string): string {
	return t('settings.tokens.lastUsed', { when: relativeTime(iso, now, tz) });
}

/** The access a scope gives, as the list and the form's radio labels say it. */
export function scopeText(scope: 'read' | 'write'): string {
	return scope === 'write' ? t('settings.tokens.readWrite') : t('settings.tokens.readOnly');
}

/** The Access tokens table's rows, with workspace names. */
export function tokenRows(
	list: TokenDto[],
	workspaces: { id: number; name: string }[],
	now: Date,
	tz?: string
): TokenRow[] {
	return list.map((tok) => ({
		id: tok.id,
		name: tok.name,
		masked: `${TOKEN_PREFIX}${tok.hint}…`,
		scopeLabel: scopeText(tok.scope),
		workspaceLabel: workspaceLabel(tok.workspaceId, workspaces),
		expiryText: expiryText(tok.expiresAt, tok.expired, now),
		lastUsedText: tok.lastUsedAt ? lastUsed(tok.lastUsedAt, now, tz) : t('settings.tokens.neverUsed'),
		expired: tok.expired,
		expiresSoon: expiresSoon(tok, now)
	}));
}

function expiresSoon(tok: TokenDto, now: Date): boolean {
	const left = new Date(tok.expiresAt).getTime() - now.getTime();
	return !tok.expired && left > 0 && left <= EXPIRY_WARNING_DAYS * DAY;
}

/** How many rows carry the expiry warning. */
export function soonCount(rows: TokenRow[]): number {
	return rows.filter((r) => r.expiresSoon).length;
}

export interface TokenForm {
	name: string;
	scope: string;
	days: number;
	password: string;
}

export type FormCheck = { ok: true } | { ok: false; field: string; message: string };

/** The server's own checks (422 invalid_token_request), run before sending; maxDays is the server's longest lifetime. */
export function validateTokenForm(f: TokenForm, maxDays: number = MAX_EXPIRY): FormCheck {
	const name = f.name.trim();
	const runes = [...name].length;
	if (runes < 1 || runes > MAX_TOKEN_NAME)
		return { ok: false, field: 'name', message: t('settings.tokens.form.nameLength') };
	if (f.scope !== 'read' && f.scope !== 'write')
		return { ok: false, field: 'scope', message: t('settings.tokens.form.chooseScope') };
	if (!Number.isInteger(f.days) || f.days < 1 || f.days > maxDays)
		return { ok: false, field: 'days', message: t('settings.tokens.form.expiryRange', { max: maxDays }) };
	if (f.password === '') return { ok: false, field: 'password', message: t('settings.tokens.form.passwordMissing') };
	return { ok: true };
}

/** A first command to try the token with: list the workspaces. */
export function exampleCommand(origin: string, token: string): string {
	return `curl -sS -H "Authorization: Bearer ${token}" ${origin.replace(/\/+$/, '')}/api/workspaces`;
}

/** The line a sign-out or password-change confirmation adds when tokens exist. */
export function containmentNote(tokenCount: number): string | null {
	return tokenCount > 0 ? t('settings.tokens.revokedToo') : null;
}
