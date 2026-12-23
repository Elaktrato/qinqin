// The labels of dictionary corrections (#333): a kind, where a correction applies and a suggestion's status.
import type { CorrectionKind, CorrectionStatus } from '#lib/api/corrections.ts';
import { t } from '#lib/i18n/index.ts';

/** The label of a correction kind. */
export function kindLabel(kind: CorrectionKind): string {
	switch (kind) {
		case 'reading':
			return t('entry.corrections.kind.reading');
		case 'meaning':
			return t('entry.corrections.kind.meaning');
		case 'partOfSpeech':
			return t('entry.corrections.kind.partOfSpeech');
		case 'measureWord':
			return t('entry.corrections.kind.measureWord');
		default:
			return t('entry.corrections.kind.example');
	}
}

/** "Corrected on this server" or "Corrected in <group>". */
export function scopeLabel(group: { name: string } | null | undefined): string {
	return group ? t('entry.corrections.group', { group: group.name }) : t('entry.corrections.server');
}

/** The label of a correction's status. */
export function statusLabel(status: CorrectionStatus): string {
	switch (status) {
		case 'approved':
			return t('entry.corrections.status.approved');
		case 'rejected':
			return t('entry.corrections.status.rejected');
		case 'reverted':
			return t('entry.corrections.status.reverted');
		default:
			return t('entry.corrections.status.pending');
	}
}
