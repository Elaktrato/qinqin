import { describe, expect, it, vi, type Mock } from 'vitest';
import { manualTimers, type ManualTimers } from '#lib/testing/context.ts';
import { AUTOSAVE_MS } from './entryDraft';
import { EntryDraft, type EntryDraftDeps } from './entryDraftState.svelte';
import type { JournalEntry } from './types';

function entry(over: Partial<JournalEntry> = {}): JournalEntry {
	return {
		id: 'e1',
		date: '2026-11-16',
		title: '周末',
		text: '我昨天去学校。',
		source: 'typed',
		createdAt: '2026-11-16T10:00:00Z',
		updatedAt: '2026-11-16T10:00:00Z',
		...over
	};
}

type SaveFn = EntryDraftDeps['save'];

function setup(over: { save?: Mock<SaveFn> } = {}) {
	const timers: ManualTimers = manualTimers();
	const save: Mock<SaveFn> = over.save ?? vi.fn<SaveFn>(async (e) => ({ ...e, updatedAt: 'later' }));
	const saved: Mock<EntryDraftDeps['saved']> = vi.fn<EntryDraftDeps['saved']>();
	const errorText: Mock<EntryDraftDeps['errorText']> = vi.fn<EntryDraftDeps['errorText']>(() => 'Not saved.');
	const deps = { timers, save, saved, errorText };
	return { draft: new EntryDraft(deps), deps, timers };
}

describe('EntryDraft', () => {
	it('autosaves a pause after typing, once', async () => {
		const { draft, deps, timers } = setup();
		draft.startLoaded(entry());
		draft.text = '我今天去学校。';
		draft.touch();
		draft.touch();
		expect(draft.saveState).toBe('dirty');
		timers.advance(AUTOSAVE_MS - 1);
		expect(deps.save).not.toHaveBeenCalled();
		timers.advance(1);
		await vi.waitFor(() => expect(draft.saveState).toBe('saved'));
		expect(deps.save).toHaveBeenCalledTimes(1);
		expect(timers.pending()).toBe(0);
	});

	it('a flush saves now and cancels the pending autosave', async () => {
		const { draft, deps, timers } = setup();
		draft.startLoaded(entry());
		draft.touch();
		expect(await draft.flush()).toBe(true);
		expect(timers.pending()).toBe(0);
		expect(deps.save).toHaveBeenCalledTimes(1);
		expect(await draft.flush()).toBe(true);
		expect(deps.save).toHaveBeenCalledTimes(1);
	});

	it('never creates an untouched new entry', async () => {
		const { draft, deps } = setup();
		draft.startNew(entry({ id: 'new1', title: '', text: '' }), '');
		draft.touch();
		expect(await draft.flush()).toBe(true);
		expect(deps.save).not.toHaveBeenCalled();
		expect(draft.saveState).toBe('idle');
	});

	it('sends plain text and a trimmed title, and reports the first save and a changed text', async () => {
		const { draft, deps } = setup();
		draft.startNew(entry({ id: 'new1', title: '', text: '' }), '');
		draft.text = 'a\u000bb';
		draft.touch();
		await draft.flush();
		expect(deps.save.mock.calls[0][0].text).toBe('ab');
		expect(deps.saved).toHaveBeenCalledWith(expect.objectContaining({ id: 'new1' }), {
			firstSave: true,
			textChanged: true
		});
		expect(draft.persisted).toBe(true);
		draft.title = 'x';
		draft.touch();
		await draft.flush();
		expect(deps.saved).toHaveBeenLastCalledWith(expect.anything(), { firstSave: false, textChanged: false });
	});

	it('a failed save keeps the change, says why and resolves false', async () => {
		const { draft, deps } = setup({ save: vi.fn<SaveFn>(async () => Promise.reject(new Error('down'))) });
		draft.startLoaded(entry());
		draft.touch();
		expect(await draft.flush()).toBe(false);
		expect(draft.saveState).toBe('error');
		expect(draft.saveError).toBe('Not saved.');
		expect(deps.errorText).toHaveBeenCalled();
		expect(await draft.flush()).toBe(false);
	});

	it('a gone entry is not saved any more', async () => {
		const { draft, deps, timers } = setup();
		draft.startLoaded(entry());
		draft.touch();
		draft.markGone();
		expect(timers.pending()).toBe(0);
		draft.touch();
		expect(await draft.flush()).toBe(true);
		expect(deps.save).not.toHaveBeenCalled();
	});

	it('a delete waits for the save on its way and stops later saves; a failed delete saves again', async () => {
		let release: (e: JournalEntry) => void = () => {};
		const save = vi.fn<SaveFn>((e) => new Promise<JournalEntry>((r) => (release = () => r(e))));
		const { draft } = setup({ save });
		draft.startLoaded(entry());
		draft.touch();
		void draft.flush();
		await vi.waitFor(() => expect(save).toHaveBeenCalledTimes(1));
		let stopped = false;
		const stopping = draft.stopForDelete().then(() => (stopped = true));
		await Promise.resolve();
		expect(stopped).toBe(false);
		release(entry());
		await stopping;
		draft.touch();
		await draft.flush();
		expect(save).toHaveBeenCalledTimes(1);
		draft.deleteFailed();
		draft.touch();
		const saving = draft.flush();
		await vi.waitFor(() => expect(save).toHaveBeenCalledTimes(2));
		release(entry());
		expect(await saving).toBe(true);
	});

	it('typing while a save is in flight leaves the draft dirty and saves again', async () => {
		let release: () => void = () => {};
		const save = vi.fn<SaveFn>((e) => new Promise<JournalEntry>((r) => (release = () => r(e))));
		const { draft, timers } = setup({ save });
		draft.startLoaded(entry());
		draft.text = '我今天去学校。';
		draft.touch();
		const first = draft.flush();
		await vi.waitFor(() => expect(save).toHaveBeenCalledTimes(1));
		expect(draft.saveState).toBe('saving');
		draft.text = '我今天去学校了。';
		draft.touch();
		release();
		expect(await first).toBe(true);
		expect(draft.saveState).toBe('dirty');
		expect(timers.pending()).toBe(1);
		timers.advance(AUTOSAVE_MS);
		await vi.waitFor(() => expect(save).toHaveBeenCalledTimes(2));
		expect(save.mock.calls[1][0].text).toBe('我今天去学校了。');
		release();
		await vi.waitFor(() => expect(draft.saveState).toBe('saved'));
	});

	it('reset forgets the unsaved state', async () => {
		const { draft, deps, timers } = setup();
		draft.startLoaded(entry());
		draft.touch();
		draft.reset();
		expect(timers.pending()).toBe(0);
		expect(draft.saveState).toBe('idle');
		expect(await draft.flush()).toBe(true);
		expect(deps.save).not.toHaveBeenCalled();
	});
});
