// Labels of the class assignments (#187).
import type { AssignmentKind } from '#lib/api/classes.ts';
import { t } from '#lib/i18n/index.ts';

/** The label of an assignment kind. */
export function kindLabel(kind: AssignmentKind): string {
	switch (kind) {
		case 'deck':
			return t('groups.class.kind.deck');
		case 'text':
			return t('groups.class.kind.text');
		case 'grammarLesson':
			return t('groups.class.kind.grammarLesson');
		case 'courseUnit':
			return t('groups.class.kind.courseUnit');
	}
}

/** noTargets: why the picker of a kind is empty, and what to do. */
export function noTargets(kind: AssignmentKind): string {
	switch (kind) {
		case 'deck':
			return t('groups.class.assign.none.deck');
		case 'text':
			return t('groups.class.assign.none.text');
		case 'grammarLesson':
			return t('groups.class.assign.none.grammarLesson');
		case 'courseUnit':
			return t('groups.class.assign.none.courseUnit');
	}
}
