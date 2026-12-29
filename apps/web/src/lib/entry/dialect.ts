// The dialect of a dictionary meaning (#1041): JMdict tags a sense of a regional variety of Japanese with a <dial>
// entity, which the import keeps as the sense tag `dial:<code>` (docs/contracts/senses, "Dialect tags"). The word page
// and the lookup popup show it as a label in the interface language ("Kansai dialect") instead of the raw tag.

import { t } from '#lib/i18n/index.ts';
import type { MessageKey } from '#lib/i18n/index.ts';

/** The sense tag prefix naming the dialect a sense belongs to ("dial:ksb"). */
export const TAG_DIALECT = 'dial:';

/** The label key of each JMdict dialect code (JMdict's <dial> entities). */
const DIALECTS: Readonly<Record<string, MessageKey>> = {
	bra: 'entry.senses.dialect.bra',
	hob: 'entry.senses.dialect.hob',
	ksb: 'entry.senses.dialect.ksb',
	ktb: 'entry.senses.dialect.ktb',
	kyb: 'entry.senses.dialect.kyb',
	kyu: 'entry.senses.dialect.kyu',
	nab: 'entry.senses.dialect.nab',
	osb: 'entry.senses.dialect.osb',
	rkb: 'entry.senses.dialect.rkb',
	thb: 'entry.senses.dialect.thb',
	tsb: 'entry.senses.dialect.tsb',
	tsug: 'entry.senses.dialect.tsug'
};

/** dialectLabel: the label of one dialect tag ("dial:ksb" → "Kansai dialect"), the bare code for an unknown dialect, null for any other tag. */
export function dialectLabel(tag: string): string | null {
	if (!tag.startsWith(TAG_DIALECT)) return null;
	const code = tag.slice(TAG_DIALECT.length).trim();
	if (code === '') return null;
	const key = DIALECTS[code];
	return key === undefined ? code : t(key);
}

/** dialectLabels: the labels of a sense's dialect tags, in tag order, each once. */
export function dialectLabels(tags: readonly string[] | undefined): string[] {
	const out: string[] = [];
	for (const tag of tags ?? []) {
		const label = dialectLabel(tag);
		if (label !== null && !out.includes(label)) out.push(label);
	}
	return out;
}
