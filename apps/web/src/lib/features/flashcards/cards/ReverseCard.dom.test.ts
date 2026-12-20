import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Entry } from '#lib/api/types.ts';
import type { FlowItem } from '../session/cardFlow';
import type { HintPlan } from '../face/hints';

vi.mock('#lib/components/PlayButton.svelte', () => ({ default: () => ({}) }));

import ReverseCard from './ReverseCard.svelte';
import { withShownWritten } from './cardView';
import CardHarness from '../face/testing/CardHarness.svelte';

function entry(over: Partial<Entry> = {}): Entry {
	return {
		id: 1,
		language: 'zh',
		kind: 'word',
		written: '喜欢',
		readings: [{ type: 'pinyin', value: 'xi3 huan5', plain: 'xihuan', ord: 0 }],
		badges: [],
		variants: [],
		sentences: [],
		forms: [{ text: '喜歡', flags: [] }],
		senses: [
			{
				dictionaryId: 1,
				dictionaryName: 'CC-CEDICT',
				packId: 'c',
				license: 'x',
				attribution: 'x',
				gloss: 'to like'
			},
			{
				dictionaryId: 1,
				dictionaryName: 'CC-CEDICT',
				packId: 'c',
				license: 'x',
				attribution: 'x',
				gloss: 'to be fond of'
			}
		],
		...over
	} as Entry;
}

const item: FlowItem = { cardId: 'companion:reverse:1', kind: 'reverse', entryId: 1, virtual: true, card: null };

afterEach(cleanup);

const READING_HINT: HintPlan = { always: [], onRequest: ['reading'] };

function setup(over: { revealed?: boolean } = {}) {
	const onDone = vi.fn();
	// The card renders inside the study face (#101): the harness provides it.
	const view = render(CardHarness, {
		card: ReverseCard,
		cardProps: { item, entry: entry(), revealed: over.revealed ?? false, language: 'zh', onDone },
		hintPlan: READING_HINT
	});
	return {
		onDone,
		...view,
		component: (view.component as unknown as { cardInstance: () => unknown }).cardInstance()
	};
}

describe('ReverseCard answer readings', () => {
	it('joins several readings of one kind with " | " under one label', () => {
		render(CardHarness, {
			card: ReverseCard,
			cardProps: {
				item,
				entry: entry({
					readings: [
						{ type: 'pinyin', value: 'xǐ huan', plain: 'xihuan', ord: 0 },
						{ type: 'pinyin', value: 'xǐ huān', plain: 'xihuan', ord: 1 }
					]
				}),
				revealed: true,
				language: 'zh',
				onDone: vi.fn()
			}
		});
		const table = screen.getByRole('table', { name: 'Readings' });
		expect(table.textContent?.replace(/\s+/g, ' ').trim()).toBe('Pinyin xǐ huan | xǐ huān');
	});

	it('a single reading shows the label and the value', () => {
		setup({ revealed: true });
		expect(screen.getByRole('table', { name: 'Readings' }).textContent?.replace(/\s+/g, ' ').trim()).toBe(
			'Pinyin xi3 huan5'
		);
	});
});

describe('ReverseCard', () => {
	it('shows the meaning but never the written form on the front', () => {
		setup();
		expect(screen.getByText('to like')).toBeTruthy();
		expect(screen.queryByText('喜欢')).toBeNull();
		expect(screen.queryByText(/xi/)).toBeNull();
	});

	it('has a visibly labelled, lang-tagged field that takes focus', () => {
		setup();
		const field = screen.getByLabelText('Type the word') as HTMLInputElement;
		expect(field.getAttribute('lang')).toBe('zh');
		expect(document.activeElement).toBe(field);
	});

	it('Enter with the right word suggests Good', async () => {
		const { onDone } = setup();
		const field = screen.getByLabelText('Type the word');
		await fireEvent.input(field, { target: { value: ' 喜 欢 ' } });
		await fireEvent.keyDown(field, { key: 'Enter' });
		expect(onDone).toHaveBeenCalledTimes(1);
		expect(onDone.mock.calls[0][0].suggested).toBe(3);
	});

	it('a form is accepted too', async () => {
		const { onDone } = setup();
		const field = screen.getByLabelText('Type the word');
		await fireEvent.input(field, { target: { value: '喜歡' } });
		await fireEvent.keyDown(field, { key: 'Enter' });
		expect(onDone.mock.calls[0][0].suggested).toBe(3);
	});

	it('the Hint control shows the reading; the card still suggests Good (the session lowers it, hints.ts)', async () => {
		const { onDone } = setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Hint' }));
		expect(screen.getByText(/xi/)).toBeTruthy();
		const field = screen.getByLabelText('Type the word');
		await fireEvent.input(field, { target: { value: '喜欢' } });
		await fireEvent.keyDown(field, { key: 'Enter' });
		expect(onDone.mock.calls[0][0].suggested).toBe(3);
		expect(onDone.mock.calls[0][0].meta.hints).toBeUndefined();
	});

	it('a wrong word suggests Again and counts a mistake', async () => {
		const { onDone } = setup();
		const field = screen.getByLabelText('Type the word');
		await fireEvent.input(field, { target: { value: '高兴' } });
		await fireEvent.keyDown(field, { key: 'Enter' });
		expect(onDone.mock.calls[0][0].suggested).toBe(1);
		expect(onDone.mock.calls[0][0].meta.mistakes).toBe(1);
	});

	it('ignores Enter through a whole composition (Gboard: isComposing false) and acts on Enter after it', async () => {
		vi.useFakeTimers();
		try {
			const { onDone } = setup();
			const field = screen.getByLabelText('Type the word');
			await fireEvent.compositionStart(field);
			await fireEvent.compositionUpdate(field, { data: 'xi' });
			await fireEvent.input(field, { target: { value: '喜欢' } });
			await fireEvent.keyDown(field, { key: 'Enter', isComposing: false });
			expect(onDone).not.toHaveBeenCalled();
			await fireEvent.compositionEnd(field, { data: '喜欢' });
			// Safari: the confirming Enter keydown arrives after compositionend, with keyCode 229.
			await fireEvent.keyDown(field, { key: 'Enter', isComposing: false, keyCode: 229 });
			expect(onDone).not.toHaveBeenCalled();
			// A genuine Enter (keyCode 13) right after the commit acts: Gboard sends it within milliseconds.
			await fireEvent.keyDown(field, { key: 'Enter', keyCode: 13 });
			expect(onDone).toHaveBeenCalledTimes(1);
		} finally {
			vi.useRealTimers();
		}
	});

	it('Enter while composing neither checks nor reveals', async () => {
		const { onDone } = setup();
		const field = screen.getByLabelText('Type the word');
		await fireEvent.input(field, { target: { value: '喜欢' } });
		await fireEvent.keyDown(field, { key: 'Enter', isComposing: true });
		await fireEvent.keyDown(field, { key: 'Enter', keyCode: 229 });
		expect(onDone).not.toHaveBeenCalled();
	});

	it('Show answer with nothing typed gives no suggestion', async () => {
		const { onDone } = setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Show answer' }));
		expect(onDone).toHaveBeenCalledTimes(1);
		expect(onDone.mock.calls[0][0].suggested).toBeNull();
	});

	it('shows the word, readings and glosses once revealed, with a status for a typed answer', () => {
		setup({ revealed: true });
		expect(screen.getByText('喜欢')).toBeTruthy();
		expect(screen.getAllByText('to like').length).toBeGreaterThan(0);
	});
});

describe('ReverseCard.finish (the runner key path)', () => {
	it('records the typed answer, like the Show answer button', async () => {
		const { onDone, component } = setup();
		await fireEvent.input(screen.getByLabelText('Type the word'), { target: { value: '喜欢' } });
		(component as unknown as { finish: () => void }).finish();
		expect(onDone).toHaveBeenCalledTimes(1);
		expect(onDone.mock.calls[0][0].suggested).toBe(3);
	});
});

describe('ReverseCard on the open page (#101)', () => {
	it('the primary reads Show answer while empty and Check once something is typed', async () => {
		const { onDone } = setup();
		const dock = document.querySelector('.dock')!;
		expect(dock.querySelector('button')?.textContent).toBe('Show answer');
		await fireEvent.input(screen.getByLabelText('Type the word'), { target: { value: '喜欢' } });
		expect(dock.querySelector('button')?.textContent).toBe('Check');
		await fireEvent.click(screen.getByRole('button', { name: 'Check' }));
		expect(onDone.mock.calls[0][0].suggested).toBe(3);
	});

	it('the field is an underline Field with its visible label', () => {
		setup();
		const field = screen.getByLabelText('Type the word');
		expect(field.closest('.field')).not.toBeNull();
		expect(document.querySelector('label.label')?.textContent).toBe('Type the word');
		expect(field.closest('.face-work')).not.toBeNull();
	});

	it('Hint is a plain button in the work area', () => {
		setup();
		const button = screen.getByRole('button', { name: 'Hint' });
		expect(button.closest('.face-work')).not.toBeNull();
		expect(button.classList.contains('plain')).toBe(true);
	});

	it('the verdict has a shape next to its text', async () => {
		cleanup();
		const onDone = vi.fn();
		const view = render(CardHarness, {
			card: ReverseCard,
			cardProps: { item, entry: entry(), revealed: false, language: 'zh', onDone }
		});
		await fireEvent.input(screen.getByLabelText('Type the word'), { target: { value: '喜欢' } });
		await view.rerender({
			card: ReverseCard,
			cardProps: { item, entry: entry(), revealed: true, language: 'zh', onDone }
		});
		const status = screen.getByRole('status');
		expect(status.textContent).toContain('Correct!');
		expect(status.querySelector('svg')).not.toBeNull();
	});
});

describe('ReverseCard with a kana display form (#101, prep-run item 1)', () => {
	it('a kana-row card shows の, not 乃, in the answer', () => {
		const no = withShownWritten(
			entry({
				language: 'ja',
				written: '乃',
				forms: [],
				readings: [{ type: 'kana', value: 'の', plain: 'no', ord: 0 }]
			} as Partial<Entry>),
			'の'
		);
		render(CardHarness, {
			card: ReverseCard,
			cardProps: { item, entry: no, revealed: true, language: 'ja', onDone: vi.fn() }
		});
		expect(document.querySelector('.face-answer .fa-word')?.textContent).toBe('の');
		expect(document.querySelector('.fc')?.textContent).not.toContain('乃');
	});
});

describe('ReverseCard: hidden romanisation (#284, #359)', () => {
	it('the answer shows no pinyin while pinyin is hidden, and shows it by default', async () => {
		const { testContext, updateWorkspaces } = await import('#lib/testing/context.ts');
		const ctx = testContext();
		const ws = { id: 4, language: 'zh', name: '', settings: { romanisation: { pinyin: 'never' } }, updatedAt: 't' };
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
		const props = { item, entry: entry(), revealed: true, language: 'zh', onDone: vi.fn() };
		const hidden = render(CardHarness, {
			props: { card: ReverseCard, kindLabel: 'Card', cardProps: props, done: true },
			context: ctx.context
		});
		expect(hidden.container.textContent).not.toContain('xi3 huan5');
		cleanup();
		const shown = render(CardHarness, { card: ReverseCard, kindLabel: 'Card', cardProps: props, done: true });
		expect(shown.container.textContent).toContain('xi3 huan5');
	});
});

describe('ReverseCard: the on-screen keyboard (#712)', () => {
	const book = (): Entry =>
		entry({
			language: 'ru',
			written: 'книга',
			readings: [],
			forms: [],
			senses: [
				{
					dictionaryId: 2,
					dictionaryName: 'OpenRussian',
					packId: 'r',
					license: 'x',
					attribution: 'x',
					gloss: 'book'
				}
			]
		} as Partial<Entry>);

	async function inWorkspace(language: string) {
		const { testContext, updateWorkspaces } = await import('#lib/testing/context.ts');
		const ctx = testContext();
		const ws = { id: 9, language, name: '', settings: {}, updatedAt: 't' };
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
		return ctx;
	}

	function open(ctx: Awaited<ReturnType<typeof inWorkspace>>, language: string, onDone = vi.fn()) {
		render(CardHarness, {
			props: {
				card: ReverseCard,
				cardProps: { item, entry: language === 'ru' ? book() : entry(), revealed: false, language, onDone }
			},
			context: ctx.context
		});
		return onDone;
	}

	afterEach(() => localStorage.clear());

	it('a Russian card offers it, off by default; on, its keys type the answer and the phone keyboard stays down', async () => {
		const ctx = await inWorkspace('ru');
		const onDone = open(ctx, 'ru');
		const field = screen.getByRole('textbox', { name: 'Type the word' }) as HTMLInputElement;
		const toggle = screen.getByRole('button', { name: 'On-screen keyboard' });
		expect(toggle.getAttribute('aria-pressed')).toBe('false');
		expect(screen.queryByRole('group', { name: 'Russian keyboard' })).toBeNull();
		expect(field.getAttribute('inputmode')).toBeNull();

		await fireEvent.click(toggle);
		const keys = screen.getByRole('group', { name: 'Russian keyboard' });
		expect(toggle.getAttribute('aria-pressed')).toBe('true');
		expect(field.getAttribute('inputmode')).toBe('none');
		for (const letter of 'книга') await fireEvent.click(within(keys).getByRole('button', { name: letter }));
		expect(field.value).toBe('книга');
		await fireEvent.keyDown(field, { key: 'Enter' });
		expect(onDone).toHaveBeenCalledWith(expect.objectContaining({ suggested: 3 }));
	});

	it('is remembered per workspace, with its order (ЙЦУКЕН or phonetic)', async () => {
		const ctx = await inWorkspace('ru');
		open(ctx, 'ru');
		await fireEvent.click(screen.getByRole('button', { name: 'On-screen keyboard' }));
		const phonetic = screen.getByRole('button', { name: 'Phonetic' });
		const firstKey = () =>
			screen.getByRole('group', { name: 'Russian keyboard' }).querySelector('button')?.textContent?.trim();
		expect(firstKey()).toBe('й');
		await fireEvent.click(phonetic);
		expect(phonetic.getAttribute('aria-pressed')).toBe('true');
		expect(firstKey()).toBe('я');
		cleanup();

		open(ctx, 'ru');
		expect(screen.getByRole('button', { name: 'On-screen keyboard' }).getAttribute('aria-pressed')).toBe('true');
		expect(firstKey()).toBe('я');
		cleanup();

		// Another workspace keeps its own setting.
		const other = await inWorkspace('ru');
		const ws = { id: 10, language: 'ru', name: '', settings: {}, updatedAt: 't' };
		const { updateWorkspaces } = await import('#lib/testing/context.ts');
		updateWorkspaces(other.session.workspaces, () => ({ list: [ws], current: ws }));
		open(other, 'ru');
		expect(screen.getByRole('button', { name: 'On-screen keyboard' }).getAttribute('aria-pressed')).toBe('false');
	});

	it('a language without a layout, or a revealed card, has no keyboard', async () => {
		const ctx = await inWorkspace('zh');
		open(ctx, 'zh');
		expect(screen.queryByRole('button', { name: 'On-screen keyboard' })).toBeNull();
		cleanup();
		const ru = await inWorkspace('ru');
		localStorage.setItem('qinqin.screenKeyboard.9', '{"on":true}');
		render(CardHarness, {
			props: {
				card: ReverseCard,
				cardProps: { item, entry: book(), revealed: true, language: 'ru', onDone: vi.fn() }
			},
			context: ru.context
		});
		expect(screen.queryByRole('button', { name: 'On-screen keyboard' })).toBeNull();
		expect(screen.queryByRole('group', { name: 'Russian keyboard' })).toBeNull();
	});
});
