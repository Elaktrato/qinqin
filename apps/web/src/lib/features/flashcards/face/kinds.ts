// The session's names of the card kinds (#101, design §9): the exercise
// the learner is doing. Settings, decks and the XP breakdown keep the card
// type names (study.cardType.*).
import { t } from '#lib/i18n/index.ts';
import type { StudyCardKind } from '#lib/studycore/types.ts';

export const KIND_TASK_LABELS: Readonly<Record<StudyCardKind, string>> = {
	get vocab() {
		return t('study.session.kind.vocab');
	},
	get reverse() {
		return t('study.session.kind.reverse');
	},
	get cloze() {
		return t('study.session.kind.cloze');
	},
	get sentence() {
		return t('study.session.kind.sentence');
	},
	get writing() {
		return t('study.session.kind.writing');
	},
	get tone() {
		return t('study.session.kind.tone');
	},
	get read() {
		return t('study.session.kind.read');
	},
	get listening() {
		return t('study.session.kind.listening');
	},
	get dictation() {
		return t('study.session.kind.dictation');
	},
	get speaking() {
		return t('study.session.kind.speaking');
	}
};
