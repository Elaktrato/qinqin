// Types for android-bundle.mjs (the web app built into the Android app, #456).
export function inlineScriptHashes(html: string): string[];
export const ANNOUNCER_STYLE_HASH: string;
export function bundledPolicy(scriptHashes: readonly string[]): string;
export function bundledIndexHtml(html: string): string;
export function contractVersion(versionGo: string): number;
export function skipInBundle(path: string): boolean;
