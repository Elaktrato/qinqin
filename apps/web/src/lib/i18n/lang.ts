// `lang` attributes of study text (issue #73, spec "lang and dir attributes"). Interface text never carries a `lang`
// of its own (it inherits `<html lang>`); study text always carries the study language through these helpers, so a
// screen reader reads it in the right voice and fonts pick the right glyph forms (zh-Hans/zh-Hant/ja).

import { primaryLanguage } from '#lib/languages/primary.ts';
import { isBracketReading, profileOf } from '#lib/languages/profiles.ts';

export type ScriptVariant = 'original' | 'simplified' | 'traditional';

/**
 * The `lang` of study text in `language` (the workspace's, a book's or a pack's): a bare `zh` reads as simplified
 * (`zh-Hans`); a converted variant names its script; a bare `pt` is European Portuguese (`pt-PT`, #735: the variety
 * taught, so screen readers, hyphenation and voices pick it), a bare `es` the Spanish of Spain (`es-ES`, #207), a bare `en`
 * British English (`en-GB`, English plan), a bare `fr` the French of France (`fr-FR`);
 * `undefined` (no attribute) for an unknown language.
 */
export function studyLang(language: string | undefined, opts: { variant?: ScriptVariant } = {}): string | undefined {
	const tag = (language ?? '').trim();
	if (tag === '') return undefined;
	if (tag.toLowerCase() === 'zh') {
		if (opts.variant === 'original') return tag;
		return opts.variant === 'traditional' ? 'zh-Hant' : 'zh-Hans';
	}
	if (tag.toLowerCase() === 'pt') return 'pt-PT';
	if (tag.toLowerCase() === 'es') return 'es-ES';
	if (tag.toLowerCase() === 'en') return 'en-GB';
	if (tag.toLowerCase() === 'fr') return 'fr-FR';
	return tag;
}

/**
 * The `lang` of a reading: pinyin and bopomofo name their script, romaji is Latin Japanese, kana is Japanese; IPA is the
 * language with the BCP 47 variant `fonipa` (`pt-PT-fonipa`, `de-fonipa`; `und-fonipa` without one), which hanzi.css
 * sets in the IPA face (#739).
 */
export function readingLang(type: string, language: string): string | undefined {
	switch (type.trim().toLowerCase()) {
		case 'ipa':
			return `${studyLang(language) ?? 'und'}-fonipa`;
		case 'pinyin':
			return 'zh-Latn-pinyin';
		case 'bopomofo':
			return 'zh-Bopo';
		case 'romaji':
			return 'ja-Latn';
		case 'kana':
		case 'on':
		case 'kun':
			return 'ja';
		default:
			return studyLang(language);
	}
}

// A whole transcription between slashes (phonemic) or square brackets (phonetic), as a grammar example's reading writes
// IPA (Portuguese plan P14.1).
const TRANSCRIPTION = /^(\/[^/]+\/|\[[^\]]+\])$/;

/**
 * The `lang` of a grammar example's reading line, which has no type: an IPA transcription (between slashes or brackets)
 * is IPA in the language (#739); in a language whose reading is a pronunciation in its own script (Korean `pron`,
 * #209) it is that reading's `lang`; any other reading (pinyin, stressed Russian) carries no `lang` of its own.
 */
export function exampleReadingLang(reading: string, language: string): string | undefined {
	if (TRANSCRIPTION.test(reading.trim())) return readingLang('ipa', language);
	const bracket = profileOf(language).readings.find(isBracketReading);
	return bracket ? readingLang(bracket, language) : undefined;
}

/**
 * A grammar example's reading line as shown: in a language whose reading is a pronunciation in its own script (Korean
 * `pron`, #209) it stands in brackets, as everywhere else (plan ruling 8.4: 머거요 → [머거요]); otherwise as written.
 */
export function exampleReadingText(reading: string, language: string): string {
	const text = reading.trim();
	if (text === '' || TRANSCRIPTION.test(text) || !profileOf(language).readings.some(isBracketReading)) return reading;
	return `[${text}]`;
}

/** The `lang` of dictionary glosses: the pack's gloss language, English by default. */
export function glossLang(language: string | undefined): string {
	return language && language.trim() ? language : 'en';
}

/** The `lang` of a word's main reading shown beside it (pinyin for Chinese, kana for Japanese). */
export function wordReadingLang(language: string | undefined): string | undefined {
	const primary = primaryLanguage(language ?? '');
	if (primary === 'zh') return readingLang('pinyin', language ?? '');
	if (primary === 'ja') return readingLang('kana', language ?? '');
	return studyLang(language);
}
