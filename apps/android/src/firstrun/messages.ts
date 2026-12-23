// The first-run screen's words at run time (#405): the messages build-first-run.mjs inlined from the web catalogue
// (generate.ts), in the phone's language when there is a catalogue for it, formatted by the web app's own message
// rules (lib/i18n/message.ts: arguments, plurals). English fills in for a missing message.
import { formatMessage } from '../../../web/src/lib/i18n/message';
import type { FirstRunKey } from '../../../web/src/lib/native/firstRunKeys';

export type Messages = Record<string, Record<string, string>>;
type Args = Readonly<Record<string, string | number>>;

/**
 * zhScript: the catalogue tag of a Chinese device language, as the web's negotiation reads it
 * (docs/contracts/i18n/README.md): an explicit script wins, else TW, HK and MO are `zh-Hant`, every other `zh-Hans`.
 */
function zhScript(parts: readonly string[]): string {
	if (parts.includes('hant')) return 'zh-Hant';
	if (parts.includes('hans')) return 'zh-Hans';
	return parts.some((p) => p === 'tw' || p === 'hk' || p === 'mo') ? 'zh-Hant' : 'zh-Hans';
}

/** chooseLanguage: the first device language (by primary subtag; Chinese by script) that has messages, else English. */
export function chooseLanguage(device: readonly string[], available: readonly string[]): string {
	for (const tag of device) {
		const parts = tag.toLowerCase().split(/[-_]/);
		const candidate = parts[0] === 'zh' ? zhScript(parts) : parts[0];
		if (available.includes(candidate)) return candidate;
	}
	return 'en';
}

export function translator(
	messages: Messages,
	device: readonly string[]
): { lang: string; t: (key: FirstRunKey, args?: Args) => string } {
	const lang = chooseLanguage(device, Object.keys(messages));
	return {
		lang,
		t(key, args = {}) {
			const message = messages[lang]?.[key] ?? messages.en?.[key];
			if (message === undefined) return key;
			try {
				return formatMessage(message, lang, args, { missing: 'keep' });
			} catch {
				return message;
			}
		}
	};
}

/** readMessages: the page's inlined `#messages` JSON (empty when the page was not built). */
export function readMessages(doc: Document): Messages {
	try {
		return JSON.parse(doc.getElementById('messages')?.textContent || '{}') as Messages;
	} catch {
		return {};
	}
}
