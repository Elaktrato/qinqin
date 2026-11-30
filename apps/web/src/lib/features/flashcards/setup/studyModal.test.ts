import { describe, expect, it } from 'vitest';
import { StudyModalState } from './studyModal.svelte';

describe('StudyModalState', () => {
	it('opens and closes', () => {
		const modal = new StudyModalState();
		expect(modal.open).toBe(false);
		modal.show();
		expect(modal.open).toBe(true);
		modal.hide();
		expect(modal.open).toBe(false);
	});

	it('opens on the focus view when asked, and on the main view on every plain show (#76)', () => {
		const modal = new StudyModalState();
		expect(modal.view).toEqual({ kind: 'main' });
		modal.show({ focus: 'weak' });
		expect(modal.open).toBe(true);
		expect(modal.view).toEqual({ kind: 'focus', source: 'weak' });
		modal.hide();
		modal.show();
		expect(modal.view).toEqual({ kind: 'main' });
		modal.show({ focus: 'leeches' });
		expect(modal.view).toEqual({ kind: 'focus', source: 'leeches' });
	});
});
