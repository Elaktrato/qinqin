// The browser add-on's own update (#754): the rules behind "Version X is available" in a Chromium browser, where an
// unpacked add-on cannot update itself. Pure; updateCheck.ts sends the one request, the background (apps/extension)
// paints the badge, and the toolbar panel and the options page show the notice. Firefox updates a signed add-on itself
// from the release's update manifest, so a build whose manifest names an `update_url` never checks.
// Plan: docs/superpowers/plans/2026-12-20-754-addon-updates.md (rulings 8-11). The Android app's twin is #731.

/** GitHub's newest release: no drafts, no pre-releases. */
export const RELEASES_LATEST = 'https://api.github.com/repos/Elaktrato/qinqin/releases/latest';
/** The release page of a tag (`v<version>` is appended); never taken from GitHub's answer. */
export const RELEASE_PAGE = 'https://github.com/Elaktrato/qinqin/releases/tag/';
/** At most one request a day, answered or not. */
export const CHECK_EVERY_MS = 24 * 60 * 60 * 1000;
/** The most of GitHub's answer that is read (the server's release check reads the same). */
export const MAX_ANSWER_BYTES = 1 << 20;
const MAX_TAG = 40;

interface Semver {
	core: [bigint, bigint, bigint];
	pre: string[];
}

const NUMBER = /^(0|[1-9]\d*)$/;
const IDENT = /^[0-9A-Za-z-]+$/;

/** parseVersion reads "1.2.3", "v1.2.3", "1.2.3-rc.1" or "1.2.3+build" as server/internal/update/semver.go does. */
function parseVersion(text: string): Semver | null {
	let s = text.startsWith('v') ? text.slice(1) : text;
	const plus = s.indexOf('+');
	if (plus >= 0) {
		const build = s.slice(plus + 1);
		if (build === '' || !build.split('.').every((id) => IDENT.test(id))) return null;
		s = s.slice(0, plus);
	}
	const dash = s.indexOf('-');
	const core = dash >= 0 ? s.slice(0, dash) : s;
	const parts = core.split('.');
	if (parts.length !== 3 || !parts.every((p) => NUMBER.test(p))) return null;
	let pre: string[] = [];
	if (dash >= 0) {
		pre = s.slice(dash + 1).split('.');
		if (!pre.every((id) => IDENT.test(id) && !(/^\d+$/.test(id) && !NUMBER.test(id)))) return null;
	}
	return { core: [BigInt(parts[0]), BigInt(parts[1]), BigInt(parts[2])], pre };
}

function comparePre(a: string, b: string): number {
	const an = NUMBER.test(a);
	const bn = NUMBER.test(b);
	if (an && bn) return BigInt(a) < BigInt(b) ? -1 : BigInt(a) > BigInt(b) ? 1 : 0;
	if (an) return -1;
	if (bn) return 1;
	return a < b ? -1 : a > b ? 1 : 0;
}

/** compareVersions: -1, 0 or 1 by semantic version precedence; null when either is not a semantic version. */
export function compareVersions(a: string, b: string): -1 | 0 | 1 | null {
	const x = parseVersion(a);
	const y = parseVersion(b);
	if (x === null || y === null) return null;
	for (let i = 0; i < 3; i++) if (x.core[i] !== y.core[i]) return x.core[i] < y.core[i] ? -1 : 1;
	if (x.pre.length === 0 || y.pre.length === 0) {
		// A release is above its pre-releases.
		return x.pre.length === y.pre.length ? 0 : x.pre.length === 0 ? 1 : -1;
	}
	for (let i = 0; i < x.pre.length && i < y.pre.length; i++) {
		const c = comparePre(x.pre[i], y.pre[i]);
		if (c !== 0) return c < 0 ? -1 : 1;
	}
	return x.pre.length === y.pre.length ? 0 : x.pre.length < y.pre.length ? -1 : 1;
}

/** How the installed version stands against the newest release (docs/contracts/version/update-check.json). */
export type ReleaseRelation = 'available' | 'current' | 'ahead' | 'unknown';

/** releaseRelation: whether `latest` is newer than, the same as or older than `installed`; unknown when either is no version. */
export function releaseRelation(installed: string, latest: string): ReleaseRelation {
	const c = compareVersions(installed, latest);
	if (c === null) return 'unknown';
	return c < 0 ? 'available' : c === 0 ? 'current' : 'ahead';
}

/** A release that counts: its version and its page. */
export interface LatestRelease {
	version: string;
	page: string;
}

/**
 * parseLatestRelease reads GitHub's answer for the newest release, as untrusted input: at most MAX_ANSWER_BYTES, one
 * JSON object, no draft, no pre-release, a tag `v` and a semantic version without a pre-release part or build. The
 * page is built from the tag; nothing else of the answer is used.
 */
export function parseLatestRelease(text: string): LatestRelease | null {
	if (text.length > MAX_ANSWER_BYTES) return null;
	let body: unknown;
	try {
		body = JSON.parse(text);
	} catch {
		return null;
	}
	if (typeof body !== 'object' || body === null || Array.isArray(body)) return null;
	const r = body as Record<string, unknown>;
	if (r.draft !== false || r.prerelease !== false) return null;
	const tag = r.tag_name;
	if (typeof tag !== 'string' || tag.length > MAX_TAG) return null;
	const m = /^v((0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*))$/.exec(tag);
	if (!m) return null;
	return { version: m[1], page: `${RELEASE_PAGE}v${m[1]}` };
}

/** What the background keeps of its last request (`updateStatus` in storage.local, written by it only). */
export interface UpdateStatus {
	/** When the last request was sent (ms since the epoch); null before the first. */
	checkedAt: number | null;
	/** The newest release version it knows; null before an answer. */
	latest: string | null;
}

const isRelease = (v: unknown): v is string =>
	typeof v === 'string' && v.length <= MAX_TAG && /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/.test(v);

/** readUpdateStatus: the stored status, each member checked; anything unusable is null. */
export function readUpdateStatus(raw: unknown): UpdateStatus {
	const r = typeof raw === 'object' && raw !== null ? (raw as Record<string, unknown>) : {};
	const at = r.checkedAt;
	return {
		checkedAt: typeof at === 'number' && Number.isSafeInteger(at) && at >= 0 ? at : null,
		latest: isRelease(r.latest) ? r.latest : null
	};
}

/** readUpdateCheck: the switch "Check for add-on updates" (`updateCheck`). Only a stored false is off. */
export function readUpdateCheck(raw: unknown): boolean {
	return raw !== false;
}

/** checkDue: whether a request may be sent now. A last request "in the future" (a clock set back) makes it due. */
export function checkDue(status: UpdateStatus, now: number): boolean {
	if (status.checkedAt === null || status.checkedAt > now) return true;
	return now - status.checkedAt >= CHECK_EVERY_MS;
}

/** What decides the notice: the add-on's version and the three stored keys, as stored. */
export interface NoticeInput {
	installed: string;
	status: unknown;
	dismissed: unknown;
	check: unknown;
}

/**
 * updateNotice: "Version X is available" with its page, or null: the switch is off, no newer release is known, or
 * Later was pressed for this version (or a newer one).
 */
export function updateNotice(input: NoticeInput): LatestRelease | null {
	if (!readUpdateCheck(input.check)) return null;
	const latest = readUpdateStatus(input.status).latest;
	if (latest === null || releaseRelation(input.installed, latest) !== 'available') return null;
	if (typeof input.dismissed === 'string' && (compareVersions(input.dismissed, latest) ?? -1) >= 0) return null;
	return { version: latest, page: `${RELEASE_PAGE}v${latest}` };
}

function member(o: unknown, key: string): unknown {
	return typeof o === 'object' && o !== null ? (o as Record<string, unknown>)[key] : undefined;
}

/** updatesItself: the manifest names a Firefox `update_url`, so Firefox updates the add-on (no notice, no check). */
export function updatesItself(manifest: unknown): boolean {
	const url = member(member(member(manifest, 'browser_specific_settings'), 'gecko'), 'update_url');
	return typeof url === 'string' && url !== '';
}

/** addonVersion: the add-on's own version, a pre-release's whole name (`version_name`) when it has one. */
export function addonVersion(manifest: unknown): string {
	const name = member(manifest, 'version_name');
	if (typeof name === 'string' && name !== '') return name;
	const version = member(manifest, 'version');
	return typeof version === 'string' ? version : '';
}
