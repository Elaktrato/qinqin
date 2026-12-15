// The status note after a suspend (#302): it names the learner's key for going back (`study.back`, #306),
// or leaves the key part out when Back has no key.

import { t } from '#lib/i18n/index.ts';
import { keyLabel } from '#lib/shortcuts/labels.ts';

/** suspendedNote: the note for the learner's Back keys (written form; may be empty). */
export function suspendedNote(backKeys: readonly string[]): string {
	const key = backKeys[0];
	return key === undefined
		? t('study.session.suspendedNoteNoKey')
		: t('study.session.suspendedNote', { key: keyLabel(key).text });
}
