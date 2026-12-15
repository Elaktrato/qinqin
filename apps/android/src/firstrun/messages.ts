// The first-run screen's words at run time (#405): the messages build-first-run.mjs inlined from the web catalogue
// (generate.ts), in the phone's language when there is a catalogue for it, formatted by the web app's own message
// rules (lib/i18n/message.ts: arguments, plurals). English fills in for a missing message.
import { formatMessage } from '../../../web/src/lib/i18n/message';
import type { FirstRunKey } from '../../../web/src/lib/native/firstRunKeys';

export type Messages = Record<string, Record<string, string>>;
type Args = Readonly<Record<string, string | number>>;

/** chooseLanguage: the first device language (by primary subtag) that has messages, else English. */
export function chooseLanguage(device: readonly string[], available: readonly string[]): string {
	for (const tag of device) {
		const primary = tag.toLowerCase().split(/[-_]/)[0];
		if (available.includes(primary)) return primary;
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
