// The dialogs of the card browser's bulk bar (#305): which one is open, what its fields hold, and what its confirm
// does. `dialogAction` is the confirm's rule (pure); BulkDialogState holds the fields the dialog binds.
import { t } from '#lib/i18n/index.ts';
import { normalizeTag } from '#lib/studycore/tags.ts';
import type { BulkChange } from '../commands/bulk';
import type { DialogKind } from './browseView';

/** What confirming a dialog does: run a bulk change, save the filter, wait (nothing chosen), or refuse the tag. */
export type DialogAction = { run: BulkChange } | 'save' | 'wait' | 'bad-tag';

/** dialogAction: the confirm of dialog `kind` with these field values. */
export function dialogAction(kind: DialogKind, fields: { moveTarget: string; tagInput: string }): DialogAction {
	switch (kind) {
		case 'move':
			return fields.moveTarget === '' ? 'wait' : { run: { type: 'move', deckId: fields.moveTarget } };
		case 'tag':
		case 'untag':
			if (normalizeTag(fields.tagInput) === null) return 'bad-tag';
			return {
				run: kind === 'tag' ? { type: 'tag', tag: fields.tagInput } : { type: 'untag', tag: fields.tagInput }
			};
		case 'reset':
			return { run: { type: 'reset' } };
		case 'delete':
			return { run: { type: 'delete' } };
		case 'save':
			return 'save';
	}
}

/** The fields of the card browser's bulk dialogs and which one is open (#305). */
export class BulkDialogState {
	kind = $state<DialogKind | null>(null);
	open = $state(false);
	moveTarget = $state('');
	tagInput = $state('');
	tagError = $state('');
	saveName = $state('');
	saveError = $state('');

	/** Opens dialog `kind` with fresh fields; the save dialog starts from the current saved filter's name. */
	show(kind: DialogKind, savedName: string | null): void {
		this.kind = kind;
		this.tagError = '';
		this.saveError = '';
		if (kind === 'tag' || kind === 'untag') this.tagInput = '';
		if (kind === 'move') this.moveTarget = '';
		if (kind === 'save') this.saveName = savedName ?? '';
		this.open = true;
	}

	close(): void {
		this.open = false;
		this.kind = null;
	}

	/**
	 * The confirm: a bulk change to run (the dialog closes), 'save' (it stays open until the filter is stored), or
	 * null (nothing to do; a bad tag shows its error).
	 */
	confirm(): BulkChange | 'save' | null {
		if (this.kind === null) return null;
		const action = dialogAction(this.kind, this);
		if (action === 'bad-tag') {
			this.tagError = t('flashcards.browse.tag.invalid');
			return null;
		}
		if (action === 'wait') return null;
		if (action === 'save') return 'save';
		this.close();
		return action.run;
	}
}
