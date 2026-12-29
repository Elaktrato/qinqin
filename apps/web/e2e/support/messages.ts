// The interface text a spec looks for, in the language of the project that runs it (playwright.config.ts: the
// chromium project is English; chromium-de/-es/-hr/-ja/-ko/-lt/-ms/-fr/-it/-pt/-ru/-zh run some specs in a translated interface, #144/#145/#146). A spec that
// finds elements by their visible text calls msg(key) instead of writing the English, so it runs in every language.

import { test } from '@playwright/test';
import { readLanguage } from '../../scripts/catalogue.mjs';

const cache = new Map<string, Record<string, string>>();

function catalogue(lang: string): Record<string, string> {
	let c = cache.get(lang);
	if (!c) {
		c = readLanguage(lang);
		cache.set(lang, c);
	}
	return c;
}

/** The interface language of the running project (en for the default project). */
export function interfaceLang(): string {
	const lang = (test.info().project.use.locale ?? 'en').split('-')[0];
	// A zh browser is negotiated to its script's catalogue (chromium-zh is zh-CN: zh-Hans, #146).
	return lang === 'zh' ? 'zh-Hans' : lang;
}

/**
 * The message `key` in the project's language (falling back to English per key, as the app does), with `{name}`
 * arguments filled in. A plural message takes the branch for `args.count` by the language's plural rules.
 */
export function msg(key: string, args: Record<string, string | number> = {}): string {
	const lang = interfaceLang();
	const text = catalogue(lang)[key] ?? catalogue('en')[key];
	if (text === undefined) throw new Error(`no message ${key}`);
	let body = text;
	const plural = /^\{(\w+), plural,(.*)\}$/s.exec(text.trim());
	if (plural) {
		const n = Number(args[plural[1]]);
		const cat = new Intl.PluralRules(lang).select(n);
		const branches = new Map<string, string>();
		for (const m of plural[2].matchAll(/(zero|one|two|few|many|other)\s*\{([^{}]*(?:\{[^{}]*\}[^{}]*)*)\}/g))
			branches.set(m[1], m[2]);
		body = (branches.get(cat) ?? branches.get('other') ?? '').replaceAll(
			'#',
			new Intl.NumberFormat(lang).format(n)
		);
	}
	return body.replace(/\{(\w+)\}/g, (_, name: string) => String(args[name] ?? `{${name}}`));
}

/**
 * A RegExp for the whole message `key` with every argument matching anything, and for a plural every branch with `#`
 * matching a number (for accessible names that hold a count or a word).
 */
export function msgPattern(key: string): RegExp {
	const lang = interfaceLang();
	const text = catalogue(lang)[key] ?? catalogue('en')[key];
	if (text === undefined) throw new Error(`no message ${key}`);
	const escape = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
	const pattern = (s: string) =>
		s
			.split(/(\{\w+\}|#)/)
			.map((p) => (p === '#' ? '[\\d.,\\s]+' : /^\{\w+\}$/.test(p) ? '.*' : escape(p)))
			.join('');
	const plural = /^\{(\w+), plural,(.*)\}$/s.exec(text.trim());
	if (!plural) return new RegExp('^' + pattern(text) + '$');
	const branches = [
		...plural[2].matchAll(/(?:zero|one|two|few|many|other)\s*\{([^{}]*(?:\{[^{}]*\}[^{}]*)*)\}/g)
	].map((m) => pattern(m[1]));
	return new RegExp('^(?:' + branches.join('|') + ')$');
}

/** The study sheet's Start button whatever its count ("Start · 12"), in the project's language (#358). */
export function startButton(): RegExp {
	const prefix = msg('study.start.start', { count: 0 }).replace(/0$/, '');
	return new RegExp(`^${prefix.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}`);
}
