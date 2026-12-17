// Types for i18n-weblate.mjs (translator notes and approvals between the repository and Weblate).
type Strings = Readonly<Record<string, string>>;
export interface WeblateUnit {
	url: string;
	context?: string;
	source?: string[];
	target?: string[] | string;
	explanation?: string;
}
export interface WeblateTranslation {
	component: string;
	lang: string;
	isSource: boolean;
	units: string;
}
export interface WeblateApi {
	translations(): Promise<WeblateTranslation[]>;
	units(unitsUrl: string, query?: string): AsyncIterable<WeblateUnit>;
	setExplanation(unitUrl: string, explanation: string): Promise<unknown>;
}
type FetchFn = (url: string, init?: RequestInit) => Promise<Response>;

export const WEBLATE_REVIEWER: string;
export function languageOf(filemask: string, filename: string): string | null;
export function client(options: { url: string; project: string; token?: string; fetchFn?: FetchFn }): WeblateApi;
export function syncNotes(api: WeblateApi, notes: Strings, options?: { dryRun?: boolean }): Promise<string[]>;
export function approvedKeys(
	api: WeblateApi,
	translations: readonly WeblateTranslation[],
	lang: string,
	en: Strings,
	current: Strings
): Promise<string[]>;
export function run(
	argv: readonly string[],
	options?: {
		env?: Record<string, string | undefined>;
		fetchFn?: FetchFn;
		messagesDir?: string;
		mailDir?: string;
		reviewDir?: string;
		today?: string;
	}
): Promise<string>;
