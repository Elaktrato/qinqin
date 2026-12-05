import type { DeletionPreview } from '#lib/api/adminUsers.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';

const LINES: [keyof DeletionPreview, MessageKey][] = [
	['workspaces', 'admin.delete.preview.workspaces'],
	['studyEvents', 'admin.delete.preview.studyEvents'],
	['cards', 'admin.delete.preview.cards'],
	['keyedRows', 'admin.delete.preview.keyedRows'],
	['books', 'admin.delete.preview.books'],
	['overlays', 'admin.delete.preview.overlays'],
	['sentences', 'admin.delete.preview.sentences'],
	['exampleReports', 'admin.delete.preview.exampleReports'],
	['pictureReports', 'admin.delete.preview.pictureReports'],
	['journalEntries', 'admin.delete.preview.journalEntries'],
	['journalConversations', 'admin.delete.preview.journalConversations'],
	['journalPhotos', 'admin.delete.preview.journalPhotos'],
	['translationExercises', 'admin.delete.preview.translationExercises'],
	['aiKeys', 'admin.delete.preview.aiKeys'],
	['sessions', 'admin.delete.preview.sessions'],
	['accessTokens', 'admin.delete.preview.accessTokens'],
	['passkeys', 'admin.delete.preview.passkeys'],
	['linkedAccounts', 'admin.delete.preview.linkedAccounts'],
	['avatar', 'admin.delete.preview.avatar'],
	['aiAudio', 'admin.delete.preview.aiAudio'],
	['searchIndex', 'admin.delete.preview.searchIndex'],
	['ownThemes', 'admin.delete.preview.ownThemes'],
	['groups', 'admin.delete.preview.groups'],
	['blocks', 'admin.delete.preview.blocks'],
	['warnings', 'admin.delete.preview.warnings'],
	['dictionaries', 'admin.delete.preview.dictionaries'],
	['friends', 'admin.delete.preview.friends'],
	['journalShares', 'admin.delete.preview.journalShares'],
	['libraryShares', 'admin.delete.preview.libraryShares'],
	['sharedNotes', 'admin.delete.preview.sharedNotes'],
	['corrections', 'admin.delete.preview.corrections'],
	['sharedDecks', 'admin.delete.preview.sharedDecks'],
	['assignmentMarks', 'admin.delete.preview.assignmentMarks'],
	['deckComments', 'admin.delete.preview.deckComments'],
	['challenges', 'admin.delete.preview.challenges']
];

/**
 * previewLines words the deletion preview as the list the dialog shows
 * (admin deletion and self-deletion): only the kinds that exist, so nothing
 * is promised that is not there.
 */
export function previewLines(p: DeletionPreview): string[] {
	const lines: string[] = [];
	for (const [field, key] of LINES) {
		const count = p[field];
		if (count) lines.push(t(key, { count }));
	}
	if (lines.length === 0) lines.push(t('admin.delete.preview.nothing'));
	return lines;
}
