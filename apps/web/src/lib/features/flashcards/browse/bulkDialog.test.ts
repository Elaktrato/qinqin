import { describe, expect, it } from 'vitest';
import { t } from '#lib/i18n/index.ts';
import { BulkDialogState, dialogAction } from './bulkDialog.svelte';

const fields = (over: Partial<{ moveTarget: string; tagInput: string }> = {}) => ({
	moveTarget: '',
	tagInput: '',
	...over
});

describe('dialogAction', () => {
	it('waits for a deck before a move', () => {
		expect(dialogAction('move', fields())).toBe('wait');
		expect(dialogAction('move', fields({ moveTarget: 'd1' }))).toEqual({ run: { type: 'move', deckId: 'd1' } });
	});

	it('refuses a tag that is not one word', () => {
		expect(dialogAction('tag', fields({ tagInput: 'two words' }))).toBe('bad-tag');
		expect(dialogAction('untag', fields({ tagInput: '' }))).toBe('bad-tag');
	});

	it('adds or removes the tag as typed', () => {
		expect(dialogAction('tag', fields({ tagInput: 'verbs' }))).toEqual({ run: { type: 'tag', tag: 'verbs' } });
		expect(dialogAction('untag', fields({ tagInput: 'verbs' }))).toEqual({ run: { type: 'untag', tag: 'verbs' } });
	});

	it('resets, deletes and saves without fields', () => {
		expect(dialogAction('reset', fields())).toEqual({ run: { type: 'reset' } });
		expect(dialogAction('delete', fields())).toEqual({ run: { type: 'delete' } });
		expect(dialogAction('save', fields())).toBe('save');
	});
});

describe('BulkDialogState', () => {
	it('opens with fresh fields', () => {
		const d = new BulkDialogState();
		d.tagInput = 'old';
		d.moveTarget = 'old';
		d.tagError = 'old';
		d.saveError = 'old';
		d.show('tag', null);
		expect([d.kind, d.open, d.tagInput, d.tagError, d.saveError]).toEqual(['tag', true, '', '', '']);
		expect(d.moveTarget).toBe('old');
		d.show('move', null);
		expect(d.moveTarget).toBe('');
	});

	it('starts the save dialog from the current saved filter name', () => {
		const d = new BulkDialogState();
		d.show('save', 'Verbs');
		expect(d.saveName).toBe('Verbs');
		d.show('save', null);
		expect(d.saveName).toBe('');
	});

	it('confirm closes the dialog and gives the change', () => {
		const d = new BulkDialogState();
		d.show('reset', null);
		expect(d.confirm()).toEqual({ type: 'reset' });
		expect([d.kind, d.open]).toEqual([null, false]);
	});

	it('confirm of a bad tag shows the error and stays open', () => {
		const d = new BulkDialogState();
		d.show('tag', null);
		d.tagInput = 'a b';
		expect(d.confirm()).toBeNull();
		expect(d.tagError).toBe(t('flashcards.browse.tag.invalid'));
		expect(d.open).toBe(true);
	});

	it('confirm of a move without a deck stays open', () => {
		const d = new BulkDialogState();
		d.show('move', null);
		expect(d.confirm()).toBeNull();
		expect(d.open).toBe(true);
	});

	it('confirm of save stays open (the store closes it)', () => {
		const d = new BulkDialogState();
		d.show('save', null);
		expect(d.confirm()).toBe('save');
		expect(d.open).toBe(true);
	});

	it('confirm with no dialog does nothing', () => {
		expect(new BulkDialogState().confirm()).toBeNull();
	});
});
