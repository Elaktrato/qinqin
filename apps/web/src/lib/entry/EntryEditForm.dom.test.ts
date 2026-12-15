import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi, beforeEach } from 'vitest';
import type { EntryDetail } from '#lib/api/types.ts';

vi.mock('#lib/api/entries.ts', () => ({ getSharedEntry: vi.fn() }));
vi.mock('#lib/api/edit.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/edit.ts')>()),
	updateEntry: vi.fn()
}));

import { updateEntry } from '#lib/api/edit.ts';
import { getSharedEntry } from '#lib/api/entries.ts';
import EntryEditForm from './EntryEditForm.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

function entry(over: Partial<EntryDetail> = {}): EntryDetail {
	return {
		id: 7,
		language: 'zh',
		kind: 'character',
		written: '发',
		readings: [{ type: 'pinyin', value: 'fā', plain: 'fa', ord: 0 }],
		badges: [],
		variants: [],
		sentences: [],
		senses: [],
		...over
	} as EntryDetail;
}

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('EntryEditForm baseline and overlay', () => {
	it('keeps Save disabled until the shared baseline has loaded', async () => {
		let release!: (e: EntryDetail) => void;
		vi.mocked(getSharedEntry).mockReturnValue(new Promise((res) => (release = res)));
		render(EntryEditForm, { props: { entry: entry(), onSaved: vi.fn(), onCancel: vi.fn() }, context: ctx.context });
		expect(screen.getByText('Preparing editor…')).toBeTruthy();
		const save = screen.getByRole('button', { name: 'Save' }) as HTMLButtonElement;
		expect(save.disabled).toBe(true);
		release(entry());
		await waitFor(() => expect(screen.queryByText('Preparing editor…')).toBeNull());
	});

	it('sends an untouched overlay field again when another field is edited', async () => {
		// The caller's overlay changed the written form; the shared one is 發.
		vi.mocked(getSharedEntry).mockResolvedValue(entry({ written: '發' }));
		vi.mocked(updateEntry).mockResolvedValue(
			entry({ written: '发', readings: [{ type: 'pinyin', value: 'fa1', plain: 'fa', ord: 0 }] })
		);
		const onSaved = vi.fn();
		render(EntryEditForm, { props: { entry: entry(), onSaved, onCancel: vi.fn() }, context: ctx.context });
		const reading = screen.getByLabelText('Reading 1 value');
		await fireEvent.input(reading, { target: { value: 'fa1' } });
		await waitFor(() =>
			expect((screen.getByRole('button', { name: 'Save' }) as HTMLButtonElement).disabled).toBe(false)
		);
		await fireEvent.submit(screen.getByRole('form', { name: 'Edit entry' }));
		await waitFor(() => expect(updateEntry).toHaveBeenCalled());
		const [, id, patch] = vi.mocked(updateEntry).mock.calls[0];
		expect(id).toBe(7);
		expect(patch.written).toBe('发');
		expect(patch.readings).toEqual([{ type: 'pinyin', value: 'fa1' }]);
		expect(onSaved).toHaveBeenCalled();
	});

	async function ready(shared: EntryDetail, mine: EntryDetail) {
		vi.mocked(getSharedEntry).mockResolvedValue(shared);
		const onSaved = vi.fn();
		render(EntryEditForm, { props: { entry: mine, onSaved, onCancel: vi.fn() }, context: ctx.context });
		await waitFor(() => expect(screen.queryByText('Preparing editor…')).toBeNull());
		return onSaved;
	}
	const saveButton = () => screen.getByRole('button', { name: 'Save' }) as HTMLButtonElement;

	it('offers Try again when the baseline cannot be fetched, and recovers', async () => {
		vi.mocked(getSharedEntry).mockRejectedValueOnce(new Error('boom'));
		vi.mocked(getSharedEntry).mockResolvedValueOnce(entry());
		render(EntryEditForm, { props: { entry: entry(), onSaved: vi.fn(), onCancel: vi.fn() }, context: ctx.context });
		await screen.findByText('Could not prepare the editor.');
		await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
		await waitFor(() => expect(screen.queryByText('Could not prepare the editor.')).toBeNull());
		expect(getSharedEntry).toHaveBeenCalledTimes(2);
	});

	it('is clean again after a successful save', async () => {
		await ready(entry({ written: '發' }), entry());
		vi.mocked(updateEntry).mockResolvedValue(entry());
		await fireEvent.input(screen.getByLabelText('Reading 1 value'), { target: { value: 'fa1' } });
		await waitFor(() => expect(saveButton().disabled).toBe(false));
		vi.mocked(updateEntry).mockResolvedValue(
			entry({ readings: [{ type: 'pinyin', value: 'fa1', plain: 'fa', ord: 0 }] })
		);
		ctx.session.caches.courses.glosses.set(3, {
			stamp: '[]',
			byEntry: new Map([
				[7, 'to send out'],
				[8, 'other']
			])
		});
		await fireEvent.submit(screen.getByRole('form', { name: 'Edit entry' }));
		await screen.findByText('Saved.');
		expect(saveButton().disabled).toBe(true);
		// Course lessons read the edited entry again (CourseCache.glosses), the others stay.
		expect([...ctx.session.caches.courses.glosses.get(3)!.byEntry.keys()]).toEqual([8]);
	});

	it('lets the user revert an overlay field to the shared value', async () => {
		// My overlay changed the written form 發 -> 发; the shared entry has 發.
		await ready(entry({ written: '發' }), entry());
		await fireEvent.input(screen.getByLabelText('Written form'), { target: { value: '發' } });
		await waitFor(() => expect(saveButton().disabled).toBe(false));
		vi.mocked(updateEntry).mockResolvedValue(entry({ written: '發' }));
		await fireEvent.submit(screen.getByRole('form', { name: 'Edit entry' }));
		await waitFor(() => expect(updateEntry).toHaveBeenCalled());
		// No field differs from shared: the patch is empty, which removes the overlay.
		expect(vi.mocked(updateEntry).mock.calls[0][2]).toEqual({});
	});

	it('has a Revert to shared button that restores every field', async () => {
		await ready(entry({ written: '發' }), entry());
		await fireEvent.click(screen.getByRole('button', { name: 'Revert to shared' }));
		expect((screen.getByLabelText('Written form') as HTMLInputElement).value).toBe('發');
		await waitFor(() => expect(saveButton().disabled).toBe(false));
	});

	it('hides Revert to shared when nothing differs from the shared entry', async () => {
		await ready(entry(), entry());
		expect(screen.queryByRole('button', { name: 'Revert to shared' })).toBeNull();
	});

	it('blocks saving a blank reading row and says why', async () => {
		await ready(entry(), entry());
		await fireEvent.click(screen.getByRole('button', { name: 'Add reading' }));
		await fireEvent.input(screen.getByLabelText('Reading 1 value'), { target: { value: 'fa1' } });
		expect(screen.getByText('Every reading needs a type and a value.')).toBeTruthy();
		expect(saveButton().disabled).toBe(true);
	});

	it('blocks a whitespace-only written form instead of silently deleting the overlay', async () => {
		await ready(entry({ written: '發' }), entry());
		await fireEvent.input(screen.getByLabelText('Written form'), { target: { value: '   ' } });
		expect(screen.getByText('The written form must not be empty.')).toBeTruthy();
		expect(saveButton().disabled).toBe(true);
		await fireEvent.submit(screen.getByRole('form', { name: 'Edit entry' }));
		expect(updateEntry).not.toHaveBeenCalled();
	});

	it('blocks a blank written form when only readings are overlaid', async () => {
		await ready(entry(), entry({ readings: [{ type: 'pinyin', value: 'fa1', plain: 'fa', ord: 0 }] }));
		await fireEvent.input(screen.getByLabelText('Written form'), { target: { value: ' ' } });
		expect(saveButton().disabled).toBe(true);
	});

	it('saves the trimmed written form', async () => {
		await ready(entry({ written: '發' }), entry({ written: '發' }));
		vi.mocked(updateEntry).mockResolvedValue(entry());
		await fireEvent.input(screen.getByLabelText('Written form'), { target: { value: ' 发 ' } });
		await fireEvent.submit(screen.getByRole('form', { name: 'Edit entry' }));
		await waitFor(() => expect(updateEntry).toHaveBeenCalled());
		expect(vi.mocked(updateEntry).mock.calls[0][2].written).toBe('发');
	});

	it('Revert to shared restores the readings too', async () => {
		await ready(
			entry({ readings: [{ type: 'pinyin', value: 'fā', plain: 'fa', ord: 0 }] }),
			entry({ readings: [{ type: 'pinyin', value: 'fa1', plain: 'fa', ord: 0 }] })
		);
		expect((screen.getByLabelText('Reading 1 value') as HTMLInputElement).value).toBe('fa1');
		await fireEvent.click(screen.getByRole('button', { name: 'Revert to shared' }));
		expect((screen.getByLabelText('Reading 1 value') as HTMLInputElement).value).toBe('fā');
	});
});
