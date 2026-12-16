import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Entry } from '#lib/api/types.ts';
import type { Homophone } from '#lib/api/homophones.ts';
import type { CardAudio } from '#lib/audio/cue.ts';
import type { FlowItem } from '../session/cardFlow';
import type { HintPlan } from '../face/hints';

vi.mock('#lib/components/PlayButton.svelte', () => ({ default: () => ({}) }));

import ListeningCard from './ListeningCard.svelte';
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

const card: FlowItem = {
	cardId: 'c-listening-1',
	kind: 'listening',
	entryId: 1,
	virtual: false,
	card: {
		id: 'c-listening-1',
		kind: 'listening',
		entryId: 1,
		deckIds: ['general'],
		createdAt: '2026-11-30T00:00:00Z'
	}
};
const audio: CardAudio = { clips: [], speakText: '公式', lang: 'zh', deviceVoice: true };
const HINTS: HintPlan = { always: [], onRequest: ['reading', 'written'] };

afterEach(cleanup);

function setup(over: Record<string, unknown> = {}, hintPlan: HintPlan = HINTS) {
	const onDone = vi.fn();
	const onPlay = vi.fn();
	const onSkip = vi.fn();
	render(CardHarness, {
		card: ListeningCard,
		kindLabel: 'Listen',
		cardProps: {
			item: card,
			entry: entry(),
			revealed: false,
			onDone,
			audio,
			sound: 'voice',
			onPlay,
			onSkip,
			...over
		},
		hintPlan
	});
	return { onDone, onPlay, onSkip };
}

describe('ListeningCard front', () => {
	it('plays the sound and never shows or names the word before the answer', async () => {
		const { onPlay } = setup();
		expect(screen.queryByText('公式')).toBeNull();
		expect(screen.queryByText('formula')).toBeNull();
		expect(screen.queryByText(/gōng/)).toBeNull();
		const play = screen.getByRole('button', { name: 'Play the word' });
		expect(play.getAttribute('aria-label')).toBeNull();
		await fireEvent.click(play);
		expect(onPlay).toHaveBeenCalledTimes(1);
		// After a play the same button offers to play again.
		expect(screen.getByRole('button', { name: 'Play again' })).toBeTruthy();
		// The device voice is named, so the learner knows it is not a recording.
		expect(screen.getByText('Device voice')).toBeTruthy();
	});

	it('the front is a labelled region a screen reader can find', () => {
		setup();
		expect(screen.getByRole('region', { name: 'The word to listen to' })).toBeTruthy();
	});

	it('hints reveal the reading, then the written form', async () => {
		setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Hint' }));
		expect(screen.getByText('gōng shì')).toBeTruthy();
		expect(screen.queryByText('公式')).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Hint' }));
		const written = document.querySelector('[data-hint="written"]');
		expect(written?.textContent).toBe('Written form: 公式');
		// Only the word is in the study language: the label is read in the interface's voice.
		expect(written?.getAttribute('lang')).toBeNull();
		const word = written?.querySelector('[lang]');
		expect(word?.textContent).toBe('公式');
		expect(word?.getAttribute('lang')).toMatch(/^zh/);
		// The announcement names the written form, not the picture.
		expect(screen.getByTestId('hint-note').textContent).toBe('Hint shown: the written form.');
	});

	it('Show answer finishes the card self-graded (no suggestion)', async () => {
		const { onDone } = setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Show answer' }));
		expect(onDone).toHaveBeenCalledWith({ suggested: null, meta: {} });
	});
});

describe('ListeningCard play controls (#134, CardListening)', () => {
	it('Slower plays the word at 0.75 and only before the answer', async () => {
		const { onPlay } = setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Slower' }));
		expect(onPlay).toHaveBeenCalledWith(0.75);
		cleanup();
		setup({ revealed: true });
		expect(screen.queryByRole('button', { name: 'Slower' })).toBeNull();
	});

	it('the answer offers Say it, which opens the recorder without asking for the microphone', async () => {
		setup({ revealed: true });
		const say = screen.getByRole('button', { name: 'Say it' });
		expect(say.getAttribute('aria-expanded')).toBe('false');
		expect(screen.queryByRole('group', { name: 'Say it and compare' })).toBeNull();
		await fireEvent.click(say);
		expect(say.getAttribute('aria-expanded')).toBe('true');
		expect(screen.getByRole('group', { name: 'Say it and compare' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Record' })).toBeTruthy();
		// Shadowing keeps nothing.
		expect(
			screen.getByText(
				'Your recording stays on this device unless you check whether it was understood, and is gone when you leave the card.'
			)
		).toBeTruthy();
	});

	it('no Say it before the answer', () => {
		setup();
		expect(screen.queryByRole('button', { name: 'Say it' })).toBeNull();
	});
});

describe('ListeningCard without a sound', () => {
	it('says why, offers Skip and no play button', async () => {
		const { onSkip } = setup({ sound: 'none', noSound: { offline: false, voiceOff: true } });
		expect(screen.queryByRole('button', { name: 'Play the word' })).toBeNull();
		const status = screen.getByRole('status');
		expect(status.textContent).toContain('No sound for this word on this device');
		expect(status.textContent).toContain('No installed audio pack has a recording of this word');
		expect(status.textContent).toContain('device voice is switched off');
		await fireEvent.click(screen.getByRole('button', { name: 'Skip for now' }));
		expect(onSkip).toHaveBeenCalledTimes(1);
		// The answer stays reachable: the learner may still grade.
		expect(screen.getByRole('button', { name: 'Show answer' })).toBeTruthy();
	});

	it('offline with no voice names both reasons', () => {
		setup({ sound: 'none', noSound: { offline: true, voiceOff: false } });
		const status = screen.getByRole('status');
		expect(status.textContent).toContain('offline');
		expect(status.textContent).toContain('no voice for this language');
	});
});

describe('ListeningCard answer', () => {
	const homophones: Homophone[] = [
		{
			id: 2,
			language: 'zh',
			kind: 'word',
			written: '攻势',
			readings: [{ type: 'pinyin', value: 'gōng shì', plain: 'gongshi', ord: 0 }],
			attrs: {},
			radicalId: null,
			glosses: [{ dictionaryId: 1, gloss: 'offensive' }]
		},
		{ id: 1, language: 'zh', kind: 'word', written: '公式', readings: [], attrs: {}, radicalId: null, glosses: [] }
	];

	it('shows the written form, the reading, the meaning and the words that sound the same', () => {
		setup({ revealed: true, homophones });
		expect(screen.getByText('公式')).toBeTruthy();
		expect(screen.getByText('formula')).toBeTruthy();
		expect(screen.getByRole('table', { name: 'Readings' }).textContent).toContain('gōng shì');
		const list = screen.getByRole('region', { name: 'Sounds the same' });
		expect(list.textContent).toContain('攻势');
		expect(list.textContent).toContain('offensive');
		// The entry itself is never its own homophone.
		expect(list.querySelectorAll('li')).toHaveLength(1);
		expect(screen.queryByRole('button', { name: 'Skip for now' })).toBeNull();
	});

	it('no homophone list when none are known', () => {
		setup({ revealed: true, homophones: [] });
		expect(screen.queryByRole('region', { name: 'Sounds the same' })).toBeNull();
	});
});

describe('ListeningCard: hidden romanisation (#284, #359)', () => {
	it('the answer shows no pinyin while pinyin is hidden, and shows it by default', async () => {
		const { testContext, updateWorkspaces } = await import('#lib/testing/context.ts');
		const ctx = testContext();
		const ws = { id: 4, language: 'zh', name: '', settings: { romanisation: { pinyin: 'never' } }, updatedAt: 't' };
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
		const props = {
			item: card,
			entry: entry(),
			revealed: true,
			onDone: vi.fn(),
			audio,
			sound: 'voice',
			onPlay: vi.fn(),
			onSkip: vi.fn()
		};
		const hidden = render(CardHarness, {
			props: { card: ListeningCard, kindLabel: 'Card', cardProps: props, done: true },
			context: ctx.context
		});
		expect(hidden.container.textContent).not.toContain('gōng shì');
		cleanup();
		const shown = render(CardHarness, { card: ListeningCard, kindLabel: 'Card', cardProps: props, done: true });
		expect(shown.container.textContent).toContain('gōng shì');
	});
});
