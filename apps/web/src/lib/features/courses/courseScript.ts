// The script the course shows its Chinese in (the workspace's `script` setting, lib/languages/hanScript.ts): the
// course's content is written in simplified characters and converted for a learner who chose traditional, with the
// Reader's converter (opencc-js, loaded on first use). If the converter cannot load (offline before it was ever
// fetched), the course shows simplified rather than nothing.

import { convertText, prepareVariant } from '#lib/features/reader/variants.ts';
import { hasHanScript, type HanScript } from '#lib/languages/hanScript.ts';

export type Convert = (text: string) => string;

const same: Convert = (text) => text;

/** scriptConverter: the conversion of the course's Chinese for the learner's script (identity for simplified). */
export async function scriptConverter(language: string, script: HanScript): Promise<Convert> {
	if (!hasHanScript(language) || script === 'simplified') return same;
	try {
		await prepareVariant('traditional');
		return (text) => convertText(text, 'traditional');
	} catch {
		return same;
	}
}

/** convertInfo: a word map with each form shown in the script; the keys (the words' ids) stay as they are. */
export function convertInfo<T extends { form: string }>(
	info: ReadonlyMap<string, T>,
	convert: Convert
): Map<string, T> {
	if (convert === same) return new Map(info);
	return new Map([...info].map(([k, w]) => [k, { ...w, form: convert(w.form) }]));
}
