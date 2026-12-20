import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Entry } from '#lib/api/types.ts';
import type { CardAudio } from '#lib/audio/cue.ts';
import type { FlowItem } from '../session/cardFlow';
import type { HintPlan } from '../face/hints';

vi.mock('#lib/components/PlayButton.svelte', () => ({ default: () => ({}) }));

import DictationCard from './DictationCard.svelte';
import CardHarness from '../face/testing/CardHarness.svelte';

function entry(over: Partial<Entry> = {}): Entry {
	return {
		id: 1,
		language: 'zh',
		kind: 'word',
		written: '公式',
		readings: [{ type: 'pinyin', value: 'gōng shì', plain: 'gongshi', ord: 0 }],
		badges: [],
		variants: [],
		sentences: [],
		forms: [],
		senses: [
			{
				dictionaryId: 1,
				dictionaryName: 'CC-CEDICT',
				packId: 'c',
				license: 'x',
				attribution: 'x',
				gloss: 'formula'
			}
		],
		...over
	} as Entry;
}

const item: FlowItem = {
	cardId: 'c-dictation-1',
	kind: 'dictation',
	entryId: 1,
	virtual: false,
	card: {
		id: 'c-dictation-1',
		kind: 'dictation',
		entryId: 1,
		deckIds: ['general'],
		createdAt: '2026-11-30T00:00:00Z'
	}
};
const audio: CardAudio = { clips: [], speakText: '公式', lang: 'zh', deviceVoice: true };
const HINTS: HintPlan = { always: [], onRequest: ['reading'] };
const SETTINGS = { slow: false, freeReplays: 3 };

afterEach(cleanup);

type Instance = { finish(): void; markPlayed(): void; replay(): void };

function setup(over: Record<string, unknown> = {}) {
	const onDone = vi.fn();
	const onPlay = vi.fn();
	const onSkip = vi.fn();
	const props = {
		item,
		entry: entry(),
		revealed: false,
		language: 'zh',
		onDone,
		audio,
		sound: 'voice',
		settings: SETTINGS,
		onPlay,
		onSkip,
		...over
	};
	const view = render(CardHarness, {
		card: DictationCard,
		kindLabel: 'Listen and type',
		cardProps: props,
		hintPlan: HINTS
	});
	const instance = () => (view.component as unknown as { cardInstance(): Instance }).cardInstance();
	return { onDone, onPlay, onSkip, view, props, instance };
}

const field = () => screen.getByRole('textbox', { name: 'Type what you hear' }) as HTMLInputElement;

describe('DictationCard front', () => {
	it('plays the word, shows the meaning, never the word, and focuses the field', async () => {
		const { onPlay } = setup();
		expect(screen.getByRole('region', { name: 'The word to write down' })).toBeTruthy();
		expect(screen.queryByText('公式')).toBeNull();
		expect(screen.getByText('formula')).toBeTruthy();
		expect(document.activeElement).toBe(field());
		expect(field().getAttribute('lang')).toBe('zh-Hans');
		await fireEvent.click(screen.getByRole('button', { name: 'Play the word' }));
		expect(onPlay).toHaveBeenCalledWith(1);
		await fireEvent.click(screen.getByRole('button', { name: 'Slower' }));
		expect(onPlay).toHaveBeenLastCalledWith(0.75);
	});

	it('with slow playback on, the main button is slow and the other one is normal speed', async () => {
		const { onPlay } = setup({ settings: { slow: true, freeReplays: 3 } });
		await fireEvent.click(screen.getByTestId('dictation-play'));
		expect(onPlay).toHaveBeenLastCalledWith(0.75);
		await fireEvent.click(screen.getByRole('button', { name: 'Normal speed' }));
		expect(onPlay).toHaveBeenLastCalledWith(1);
	});

	it('counts the free replays down, then says each replay is a hint (the first play is free)', async () => {
		const { instance } = setup();
		instance().markPlayed();
		await Promise.resolve();
		expect(screen.getByTestId('dictation-replays').textContent).toContain('3 free replays left');
		for (let i = 0; i < 3; i++) await fireEvent.click(screen.getByTestId('dictation-play'));
		expect(screen.getByTestId('dictation-replays').textContent).toContain('Each further replay counts as a hint.');
	});

	it('with no free replay left (0 free, even before the first play) it never says "0 left", only that a replay is a hint', async () => {
		setup({ settings: { slow: false, freeReplays: 0 } });
		const status = screen.getByTestId('dictation-replays');
		expect(status.textContent).toContain('Each further replay counts as a hint.');
		expect(status.textContent).not.toMatch(/\b0\b/);
	});

	it('Enter checks a typed answer: right is Good', async () => {
		const { onDone } = setup();
		await fireEvent.input(field(), { target: { value: '公式' } });
		await fireEvent.keyDown(field(), { key: 'Enter' });
		expect(onDone).toHaveBeenCalledWith({ suggested: 3, meta: {} });
	});

	it('an Enter that ends an IME composition never checks', async () => {
		const { onDone } = setup();
		await fireEvent.input(field(), { target: { value: 'gong' } });
		await fireEvent.keyDown(field(), { key: 'Enter', isComposing: true });
		await fireEvent.keyDown(field(), { key: 'Enter', keyCode: 229 });
		expect(onDone).not.toHaveBeenCalled();
	});

	it('replays beyond the free ones lower the suggestion and count as hints', async () => {
		const { onDone, instance } = setup({ settings: { slow: false, freeReplays: 1 } });
		instance().markPlayed();
		instance().replay();
		instance().replay();
		await fireEvent.input(field(), { target: { value: '公式' } });
		await fireEvent.keyDown(field(), { key: 'Enter' });
		expect(onDone).toHaveBeenCalledWith({ suggested: 2, meta: { hints: 1 } });
	});

	it('pinyin with tones is heard right: Hard', async () => {
		const { onDone } = setup();
		await fireEvent.input(field(), { target: { value: 'gong1shi4' } });
		await fireEvent.keyDown(field(), { key: 'Enter' });
		expect(onDone).toHaveBeenCalledWith({ suggested: 2, meta: {} });
	});

	it('without a sound: no field, the reason and Skip', async () => {
		const { onSkip } = setup({ sound: 'none', noSound: { offline: true, voiceOff: false } });
		expect(screen.queryByRole('textbox')).toBeNull();
		expect(screen.getByTestId('dictation-no-sound').textContent).toContain('offline');
		await fireEvent.click(screen.getByRole('button', { name: 'Skip for now' }));
		expect(onSkip).toHaveBeenCalled();
	});
});

describe('DictationCard answer', () => {
	it('marks the wrong and the missing characters, with a text summary', async () => {
		const { onDone, view, props } = setup();
		await fireEvent.input(field(), { target: { value: '公事' } });
		await fireEvent.keyDown(field(), { key: 'Enter' });
		expect(onDone).toHaveBeenCalledWith({ suggested: 1, meta: { mistakes: 1 } });
		await view.rerender({
			card: DictationCard,
			kindLabel: 'Listen and type',
			cardProps: { ...props, revealed: true },
			hintPlan: HINTS
		});
		expect(screen.getByTestId('dictation-verdict').textContent).toContain('Not quite.');
		const marks = screen.getByTestId('dictation-marks');
		expect(marks.querySelector('.ch.extra')?.textContent).toBe('事');
		expect(marks.querySelector('.ch.missing')?.textContent).toBe('式');
		expect(screen.getByText('1 of 2 characters right')).toBeTruthy();
		expect(field().disabled).toBe(true);
	});

	it('the reading says it was heard right', async () => {
		const { view, props } = setup({
			entry: entry({
				language: 'ja',
				written: '食べる',
				readings: [{ type: 'kana', value: 'たべる', plain: 'たべる', ord: 0 }]
			}),
			language: 'ja'
		});
		await fireEvent.input(field(), { target: { value: 'たべる' } });
		await fireEvent.keyDown(field(), { key: 'Enter' });
		await view.rerender({
			card: DictationCard,
			kindLabel: 'Listen and type',
			cardProps: { ...props, revealed: true },
			hintPlan: HINTS
		});
		expect(screen.getByTestId('dictation-verdict').textContent).toContain(
			'You heard it right, but the word is written differently.'
		);
	});

	it('a right answer shows no marks', async () => {
		const { view, props } = setup();
		await fireEvent.input(field(), { target: { value: '公式' } });
		await fireEvent.keyDown(field(), { key: 'Enter' });
		await view.rerender({
			card: DictationCard,
			kindLabel: 'Listen and type',
			cardProps: { ...props, revealed: true },
			hintPlan: HINTS
		});
		expect(screen.getByTestId('dictation-verdict').textContent).toContain('Correct!');
		expect(screen.queryByTestId('dictation-marks')).toBeNull();
	});
});

describe('DictationCard: hidden romanisation (#284, #359)', () => {
	it('the answer shows no pinyin while pinyin is hidden, and shows it by default', async () => {
		const { testContext, updateWorkspaces } = await import('#lib/testing/context.ts');
		const ctx = testContext();
		const ws = { id: 4, language: 'zh', name: '', settings: { romanisation: { pinyin: 'never' } }, updatedAt: 't' };
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
		const props = {
			item,
			entry: entry(),
			revealed: true,
			language: 'zh',
			onDone: vi.fn(),
			audio,
			sound: 'voice',
			settings: SETTINGS,
			onPlay: vi.fn(),
			onSkip: vi.fn()
		};
		const hidden = render(CardHarness, {
			props: { card: DictationCard, kindLabel: 'Card', cardProps: props, done: true },
			context: ctx.context
		});
		expect(hidden.container.textContent).not.toContain('gōng shì');
		cleanup();
		const shown = render(CardHarness, { card: DictationCard, kindLabel: 'Card', cardProps: props, done: true });
		expect(shown.container.textContent).toContain('gōng shì');
	});
});

describe('DictationCard: the field is centred only while it has focus', () => {
	let scrollIntoView: ReturnType<typeof vi.fn>;
	beforeEach(() => {
		vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
		scrollIntoView = vi.fn();
		HTMLElement.prototype.scrollIntoView = scrollIntoView as unknown as HTMLElement['scrollIntoView'];
	});
	afterEach(() => {
		vi.useRealTimers();
		delete (HTMLElement.prototype as Partial<HTMLElement>).scrollIntoView;
	});

	it('the field focused on mount and kept for 300 ms is scrolled to the centre', () => {
		setup();
		expect(document.activeElement).toBe(field());
		vi.advanceTimersByTime(299);
		expect(scrollIntoView).not.toHaveBeenCalled();
		vi.advanceTimersByTime(1);
		expect(scrollIntoView).toHaveBeenCalledTimes(1);
		expect(scrollIntoView.mock.contexts[0]).toBe(field());
		expect(scrollIntoView).toHaveBeenCalledWith(expect.objectContaining({ block: 'center' }));
	});

	it('focus that leaves before 300 ms (Write by hand) scrolls nothing', () => {
		setup();
		expect(document.activeElement).toBe(field());
		vi.advanceTimersByTime(100);
		field().blur();
		vi.advanceTimersByTime(1000);
		expect(scrollIntoView).not.toHaveBeenCalled();
	});

	it('a card that leaves while its field has focus scrolls nothing afterwards', () => {
		const { view } = setup();
		expect(document.activeElement).toBe(field());
		view.unmount();
		vi.advanceTimersByTime(1000);
		expect(scrollIntoView).not.toHaveBeenCalled();
	});
});

describe('DictationCard: the on-screen keyboard (#712)', () => {
	it('a Russian dictation types what it hears with the keys', async () => {
		const { testContext, updateWorkspaces } = await import('#lib/testing/context.ts');
		const ctx = testContext();
		const ws = { id: 6, language: 'ru', name: '', settings: {}, updatedAt: 't' };
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
		render(CardHarness, {
			props: {
				card: DictationCard,
				kindLabel: 'Listen and type',
				cardProps: {
					item,
					entry: entry({ language: 'ru', written: 'дом', readings: [], forms: [] } as Partial<Entry>),
					revealed: false,
					language: 'ru',
					onDone: vi.fn(),
					audio,
					sound: 'voice',
					settings: SETTINGS,
					onPlay: vi.fn(),
					onSkip: vi.fn()
				},
				hintPlan: HINTS
			},
			context: ctx.context
		});
		await fireEvent.click(screen.getByRole('button', { name: 'On-screen keyboard' }));
		const keys = screen.getByRole('group', { name: 'Russian keyboard' });
		for (const letter of 'дом') await fireEvent.click(within(keys).getByRole('button', { name: letter }));
		expect(field().value).toBe('дом');
		localStorage.clear();
	});
});
