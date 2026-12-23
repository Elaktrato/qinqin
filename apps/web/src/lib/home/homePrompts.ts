// When the person last dismissed Home's prompts (owner request 2026-12-08; docs/contracts/settings/home-prompts.json):
// the user-global keyed row `home-prompts` `{version: 1, levelCheck: {<language>: stamp}, milestonesHiddenAt: stamp}`,
// synced like every keyed row. The level-check offer's "Not now" snoozes it for LEVEL_CHECK_SNOOZE_DAYS in every
// workspace of that language; the milestones card's "Hide" keeps Home's card to milestones reached after it, in every
// workspace. A stamp never moves back, so two devices converge. Pure; the I/O is homePromptsStore.ts.

export const HOME_PROMPTS_KEY = 'home-prompts';

/** Ruling (plan 2026-12-08-home-prompt-snooze): a month — no nagging, and enough study since for the check to tell something new. */
export const LEVEL_CHECK_SNOOZE_DAYS = 30;
const DAY_MS = 86_400_000;

export interface HomePrompts {
	/** Workspace language → when "Not now" was chosen (RFC 3339). */
	levelCheck: Record<string, string>;
	/** When "Hide" was chosen on the milestones card, null when never. */
	milestonesHiddenAt: string | null;
}

export interface HomePromptsChange {
	levelCheck?: Record<string, string>;
	milestonesHiddenAt?: string;
}

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function validVersion(value: unknown): value is number {
	return typeof value === 'number' && Number.isInteger(value) && value >= 1;
}

function stampOf(value: unknown): string | null {
	return typeof value === 'string' && value !== '' && !Number.isNaN(Date.parse(value)) ? value : null;
}

function stampsOf(value: unknown): Record<string, string> {
	const out: Record<string, string> = {};
	if (!isRecord(value)) return out;
	for (const [language, stamp] of Object.entries(value)) {
		const read = stampOf(stamp);
		if (language !== '' && read !== null) out[language] = read;
	}
	return out;
}

/** The later of two stamps (either may be null). */
function later(a: string | null, b: string | null): string | null {
	if (a === null) return b;
	if (b === null) return a;
	return Date.parse(b) > Date.parse(a) ? b : a;
}

/** Home prompts never dismissed. */
export function emptyHomePrompts(): HomePrompts {
	return { levelCheck: {}, milestonesHiddenAt: null };
}

/** parseHomePrompts reads a stored row; anything unreadable is no dismissal. A newer version is read leniently. */
export function parseHomePrompts(value: unknown): HomePrompts {
	if (!isRecord(value) || !validVersion(value.version)) return emptyHomePrompts();
	return { levelCheck: stampsOf(value.levelCheck), milestonesHiddenAt: stampOf(value.milestonesHiddenAt) };
}

/** mergeHomePrompts: the later stamp of each member (the row and the device mirror). */
export function mergeHomePrompts(a: HomePrompts, b: HomePrompts): HomePrompts {
	const levelCheck: Record<string, string> = { ...a.levelCheck };
	for (const [language, stamp] of Object.entries(b.levelCheck)) {
		levelCheck[language] = later(levelCheck[language] ?? null, stamp) as string;
	}
	return { levelCheck, milestonesHiddenAt: later(a.milestonesHiddenAt, b.milestonesHiddenAt) };
}

/** withHomePrompts is the row to write: the stored object with the changed stamps (never moved back), other keys and a newer version kept. */
export function withHomePrompts(stored: unknown, change: HomePromptsChange): Record<string, unknown> {
	const base = isRecord(stored) ? stored : {};
	const merged = mergeHomePrompts(parseHomePrompts({ ...base, version: 1 }), {
		levelCheck: stampsOf(change.levelCheck),
		milestonesHiddenAt: stampOf(change.milestonesHiddenAt)
	});
	const out: Record<string, unknown> = { ...base, version: validVersion(base.version) ? base.version : 1 };
	if (Object.keys(merged.levelCheck).length > 0) out.levelCheck = merged.levelCheck;
	else delete out.levelCheck;
	if (merged.milestonesHiddenAt !== null) out.milestonesHiddenAt = merged.milestonesHiddenAt;
	else delete out.milestonesHiddenAt;
	return out;
}

/** isLevelCheckSnoozed: "Not now" was chosen for this language less than LEVEL_CHECK_SNOOZE_DAYS ago (a stamp ahead of the clock counts). */
export function isLevelCheckSnoozed(prompts: HomePrompts, language: string, now: number): boolean {
	const stamp = prompts.levelCheck[language];
	if (stamp === undefined) return false;
	return now - Date.parse(stamp) < LEVEL_CHECK_SNOOZE_DAYS * DAY_MS;
}

/** shownAfterHide: the milestones Home's card may name — reached after the last "Hide" (all of them when never hidden). */
export function shownAfterHide<T extends { at: number }>(reached: readonly T[], prompts: HomePrompts): T[] {
	if (prompts.milestonesHiddenAt === null) return [...reached];
	const hidden = Date.parse(prompts.milestonesHiddenAt);
	return reached.filter((r) => r.at > hidden);
}

/** changeOf: a whole HomePrompts as a change (to write it into a row or the mirror). */
export function changeOf(prompts: HomePrompts): HomePromptsChange {
	return {
		levelCheck: prompts.levelCheck,
		...(prompts.milestonesHiddenAt === null ? {} : { milestonesHiddenAt: prompts.milestonesHiddenAt })
	};
}
