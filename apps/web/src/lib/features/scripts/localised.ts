// Which language the trainer's content text is shown in (#711). The data writes notes, rules and glosses in English
// and, for Cyrillic, German (`{"en": …, "de": …}`). Explanations (letter notes, reading notes, rules) follow the
// interface language, as the course titles do; a word's gloss follows the workspace's meaning language: the gloss
// language of its first dictionary in the person's order, else the interface language. A language the text is not
// written in reads as English.

import type { Localised } from './types';

/** primary: the primary subtag of a language code (`de-AT` → `de`). */
function primary(code: string): string {
	return code.trim().toLowerCase().split(/[-_]/)[0] ?? '';
}

/** pick: the text in `language` when it is written in it, else the English. */
export function pick(text: Localised, language: string): string {
	const lang = primary(language);
	return Object.hasOwn(text, lang) && text[lang] !== '' ? text[lang] : text.en;
}

/** localise reads the data's text: a plain string is English, an object is per language (English required). */
export function localise(raw: unknown, what: string): Localised {
	if (typeof raw === 'string') return { en: raw };
	if (typeof raw === 'object' && raw !== null && typeof (raw as Record<string, unknown>).en === 'string') {
		const out: Record<string, string> = {};
		for (const [k, v] of Object.entries(raw)) if (typeof v === 'string') out[k] = v;
		return out as Localised;
	}
	throw new Error(`script data: no English text for ${what}`);
}

/** A dictionary as the meaning language reads it: the study language it covers and its meaning language. */
export interface MeaningDictionary {
	id: number;
	language: string;
	glossLanguage: string;
}

/**
 * meaningLanguage: the language a word's gloss is shown in for a workspace studying `study`: the gloss language of
 * the first of its dictionaries in `order` (the person's dictionary order), else of its first installed one, else the
 * interface language.
 */
export function meaningLanguage(
	dictionaries: readonly MeaningDictionary[],
	order: readonly number[],
	study: string,
	interfaceLanguage: string
): string {
	const own = dictionaries.filter((d) => primary(d.language) === primary(study));
	const first = order.map((id) => own.find((d) => d.id === id)).find((d) => d !== undefined) ?? own[0];
	return first === undefined ? primary(interfaceLanguage) : primary(first.glossLanguage);
}
