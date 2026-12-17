// Types for i18n-review.mjs (which interface strings a person has checked, docs/i18n/<lang>/reviewed.json).
export type ReviewState = 'missing' | 'agent' | 'english-changed' | 'edited' | 'checked';
export interface ReviewEntry {
	en: string;
	text: string;
	by: string;
	on: string;
}
export type ReviewRecord = Record<string, ReviewEntry>;
type Strings = Readonly<Record<string, string>>;
export interface ListRow {
	key: string;
	state: ReviewState;
	en: string;
	text: string;
	note: string;
}

export const REVIEW_DIR: string;
export const MAIL_DIR: string;
export const STATES: readonly ReviewState[];
export function textHash(text: string): string;
export function reviewState(key: string, en: Strings, catalogue: Strings, reviewed: ReviewRecord): ReviewState;
export function recordProblems(reviewed: Readonly<Record<string, unknown>>, en: Strings): string[];
export function summary(en: Strings, catalogue: Strings, reviewed: ReviewRecord): Record<ReviewState, number>;
export function mark(
	reviewed: ReviewRecord,
	keys: readonly string[],
	en: Strings,
	catalogue: Strings,
	by: string,
	on: string
): ReviewRecord;
export function listRows(
	en: Strings,
	catalogue: Strings,
	reviewed: ReviewRecord,
	notes: Strings,
	options: { area?: string; states: readonly ReviewState[] }
): ListRow[];
export function formatCsv(rows: readonly ListRow[]): string;
export function formatText(rows: readonly ListRow[]): string;
export function languages(messagesDir?: string): string[];
export function readStrings(lang: string, messagesDir?: string, mailDir?: string): Record<string, string>;
export function recordPath(lang: string, reviewDir?: string): string;
export function readRecord(lang: string, reviewDir?: string): ReviewRecord;
export function writeRecord(lang: string, record: ReviewRecord, reviewDir?: string): void;
export function run(
	argv: readonly string[],
	options?: { messagesDir?: string; mailDir?: string; reviewDir?: string; today?: string }
): string;
