import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));

import { primaryActions } from '#lib/ui/testing/primary.ts';
import { readScreenKeyboard } from '#lib/languages/screenKeyboard.ts';
import { scriptPayload } from './events';
import { systemById } from './packs';
import ScriptsPage from './ScriptsPage.svelte';

let ctx: TestContext = testContext();
const workspace = (language: string) => ({ id: 7, language, name: '', settings: {}, updatedAt: '' }) as never;

function open(language: string, events: unknown[] = []) {
	const ws = workspace(language);
	ctx.session.workspaces.set({ list: [ws], current: ws });
	vi.spyOn(ctx.session.events, 'load').mockResolvedValue(events as never);
	const post = vi.spyOn(ctx.session.events, 'post').mockResolvedValue(undefined);
	return post;
}

const known = (item: string) =>
	[0, 1, 2].map((n) => ({
		id: `k${item}${n}`,
		workspaceId: 7,
		device: 'web',
		ts: new Date(Date.UTC(2026, 0, 1 + n * 3)).toISOString(),
		type: 'script',
		payload: scriptPayload('hiragana', item, 'recognise', true)
	}));

beforeEach(() => {
	ctx = testContext();
	try {
		localStorage.clear();
	} catch {
		// No storage in this environment.
	}
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
});

/** The prompt of the current question (waits for the round to be built). */
function shownText(container: HTMLElement): Promise<string> {
	return waitFor(() => {
		const el = container.querySelector('.shown');
		if (el === null) throw new Error('no question yet');
		return el.textContent!;
	});
}

describe('the writing-system trainer page', () => {
	it('shows the kana charts of a Japanese workspace with tabs, practice modes and one primary action', async () => {
		open('ja');
		render(ScriptsPage, { props: { rest: '' }, context: ctx.context });
		expect(await screen.findByRole('link', { name: 'Katakana' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'あ, a, Not studied' })).toBeTruthy();
		expect(screen.getByRole('heading', { name: 'With dakuten' })).toBeTruthy();
		for (const mode of ['Recognise', 'Recall', 'Read', 'Type'])
			expect(screen.getByRole('link', { name: new RegExp(`^${mode}`) })).toBeTruthy();
		expect(primaryActions(document.body)).toHaveLength(1);
	});

	it('marks what the event log says is known', async () => {
		open('ja', known('hiragana:あ'));
		render(ScriptsPage, { props: { rest: '' }, context: ctx.context });
		expect(await screen.findByRole('button', { name: /^あ, a, Young/ })).toBeTruthy();
		expect(screen.getByText('1 of 104 known')).toBeTruthy();
	});

	it('shows the katakana chart by its route', async () => {
		open('ja');
		render(ScriptsPage, { props: { rest: 'katakana' }, context: ctx.context });
		expect(await screen.findByRole('button', { name: 'ア, a, Not studied' })).toBeTruthy();
	});

	it('opens the detail of a cell', async () => {
		open('ru');
		render(ScriptsPage, { props: { rest: '' }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: /^Р, r/ }));
		// The letter opens in a sheet (#360 ScriptsLetter board).
		const sheet = await screen.findByRole('dialog', { name: 'Р' });
		expect(within(sheet).getByText('On the keyboard').closest('.row')?.textContent).toContain('H');
		expect(within(sheet).getByText('Looks like a Latin letter but sounds different.')).toBeTruthy();
	});

	it('Korean shows the Hangul chart and the syllable builder', async () => {
		open('ko');
		render(ScriptsPage, { props: { rest: '' }, context: ctx.context });
		// The syllable builder is its own page (#360 HangulBuild board).
		expect((await screen.findByRole('link', { name: /^Build a syllable/ })).getAttribute('href')).toBe(
			'/scripts/hangul/build'
		);
		expect(screen.queryByRole('link', { name: 'Katakana' })).toBeNull();
	});

	it('builds a Hangul syllable on its own page from grids of jamo', async () => {
		open('ko');
		render(ScriptsPage, { props: { rest: 'hangul/build' }, context: ctx.context });
		expect(await screen.findByRole('heading', { level: 1, name: 'Build a syllable' })).toBeTruthy();
		expect(await screen.findByText('Reads as ga')).toBeTruthy();
		await fireEvent.click(
			within(screen.getByRole('radiogroup', { name: 'First consonant' })).getByRole('radio', { name: 'ㅎ' })
		);
		await fireEvent.click(
			within(screen.getByRole('radiogroup', { name: 'Final consonant' })).getByRole('radio', { name: 'ㄴ' })
		);
		expect(screen.getByText('Reads as han')).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Back' }).getAttribute('href')).toBe('/scripts/hangul');
	});

	it('offers nothing for a language without a writing system', async () => {
		open('es');
		render(ScriptsPage, { props: { rest: '' }, context: ctx.context });
		expect(await screen.findByText('This language has no writing system to practise here.')).toBeTruthy();
	});

	it('asks for a workspace when there is none', () => {
		ctx.session.workspaces.set({ list: [], current: null });
		render(ScriptsPage, { props: { rest: '' }, context: ctx.context });
		expect(screen.getByText('Choose a workspace to practise its writing system.')).toBeTruthy();
	});
});

describe('a practice round', () => {
	it('records a right answer as a script event, then a wrong one', async () => {
		const post = open('ja');
		const { container } = render(ScriptsPage, {
			props: { rest: 'hiragana/practice/recognise' },
			context: ctx.context
		});
		const shown = () => shownText(container);
		const romanOf = (glyph: string) => systemById('hiragana')!.items.find((i) => i.glyph === glyph)!.roman;

		const first = await shown();
		await fireEvent.click(await screen.findByRole('button', { name: romanOf(first) }));
		expect(await screen.findByText('Correct.')).toBeTruthy();
		expect(post).toHaveBeenCalledTimes(1);
		const sent = post.mock.calls[0][0][0];
		expect(sent).toMatchObject({
			workspaceId: 7,
			type: 'script',
			payload: { system: 'hiragana', item: `hiragana:${first}`, mode: 'recognise', ok: true }
		});

		await fireEvent.click(screen.getByRole('button', { name: 'Next' }));
		const second = await waitFor(() => {
			const s = container.querySelector('.shown')!.textContent!;
			expect(s).not.toBe(first);
			return s;
		});
		const wrong = screen
			.getAllByRole('button')
			.find((b) => b.classList.contains('choice') && b.textContent?.trim() !== romanOf(second))!;
		await fireEvent.click(wrong);
		expect(await screen.findByText(`Not quite. The answer is ${romanOf(second)}.`)).toBeTruthy();
		expect(post.mock.calls[1][0][0]).toMatchObject({ payload: { item: `hiragana:${second}`, ok: false } });
	});

	it('keeps an answer the server did not take, counts it, and sends it on the next visit', async () => {
		const post = open('ja');
		post.mockRejectedValue(new Error('offline'));
		const { container, unmount } = render(ScriptsPage, {
			props: { rest: 'hiragana/practice/recognise' },
			context: ctx.context
		});
		const first = await shownText(container);
		const roman = systemById('hiragana')!.items.find((i) => i.glyph === first)!.roman;
		await fireEvent.click(await screen.findByRole('button', { name: roman }));
		await waitFor(() => expect(post).toHaveBeenCalledTimes(1));
		const waiting = JSON.parse(localStorage.getItem('qinqin.scripts.pending.7') ?? '[]');
		expect(waiting).toHaveLength(1);
		expect(waiting[0]).toMatchObject({ type: 'script', payload: { item: `hiragana:${first}`, ok: true } });
		unmount();

		// Back online: the next visit sends it again with the same id, and the chart already counts it.
		post.mockReset().mockResolvedValue(undefined);
		// The server holds what was sent by the time the page reads the log again.
		vi.mocked(ctx.session.events.load).mockImplementation(async () => post.mock.calls.flat(2) as never);
		render(ScriptsPage, { props: { rest: '' }, context: ctx.context });
		expect(await screen.findByRole('button', { name: new RegExp(`^${first}, ${roman}, Learning`) })).toBeTruthy();
		await waitFor(() => expect(post).toHaveBeenCalledWith([expect.objectContaining({ id: waiting[0].id })]));
		await waitFor(() => expect(localStorage.getItem('qinqin.scripts.pending.7')).toBeNull());
	});

	it('finishes a round with a score and offers another', async () => {
		open('ru');
		const { container } = render(ScriptsPage, {
			props: { rest: 'cyrillic/practice/recall' },
			context: ctx.context
		});
		for (let n = 0; n < 10; n++) {
			const options = await waitFor(() => {
				const list = [...container.querySelectorAll<HTMLButtonElement>('.choice-grid .choice')];
				expect(list.length).toBe(4);
				return list;
			});
			await fireEvent.click(options[0]);
			await fireEvent.click(await screen.findByRole('button', { name: n === 9 ? 'Finish' : 'Next' }));
		}
		expect(await screen.findByText('Round finished')).toBeTruthy();
		expect(screen.getByText(/of 10 right/)).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Another round' })).toBeTruthy();
	});

	it('typing: the letter typed is checked against the chart', async () => {
		const post = open('ru');
		const { container } = render(ScriptsPage, { props: { rest: 'cyrillic/practice/type' }, context: ctx.context });
		const romanShown = await shownText(container);
		const item = systemById('cyrillic')!.items.find((i) => i.roman === romanShown)!;
		const input = await screen.findByLabelText('Your answer');
		await fireEvent.input(input, { target: { value: item.lower } });
		await fireEvent.click(screen.getByRole('button', { name: 'Check' }));
		expect(await screen.findByText('Correct.')).toBeTruthy();
		expect(post.mock.calls[0][0][0]).toMatchObject({ payload: { system: 'cyrillic', mode: 'type', ok: true } });
	});

	it('typing with the on-screen keyboard (#712): its keys type the letter', async () => {
		const post = open('ru');
		const { container } = render(ScriptsPage, { props: { rest: 'cyrillic/practice/type' }, context: ctx.context });
		const romanShown = await shownText(container);
		const item = systemById('cyrillic')!.items.find((i) => i.roman === romanShown)!;
		await fireEvent.click(await screen.findByRole('button', { name: 'On-screen keyboard' }));
		const keys = screen.getByRole('group', { name: 'Russian keyboard' });
		await fireEvent.click(within(keys).getByRole('button', { name: item.lower }));
		expect((screen.getByLabelText('Your answer') as HTMLInputElement).value).toBe(item.lower);
		await fireEvent.click(screen.getByRole('button', { name: 'Check' }));
		expect(await screen.findByText('Correct.')).toBeTruthy();
		expect(post.mock.calls[0][0][0]).toMatchObject({ payload: { system: 'cyrillic', mode: 'type', ok: true } });
		// The answer is in: the keyboard goes until the next letter.
		expect(screen.queryByRole('group', { name: 'Russian keyboard' })).toBeNull();
	});
});

describe('the kana trainer with romaji hidden (#284)', () => {
	function openHidden() {
		const ws = {
			id: 7,
			language: 'ja',
			name: '',
			settings: { romanisation: { romaji: 'never' } },
			updatedAt: ''
		} as never;
		ctx.session.workspaces.set({ list: [ws], current: ws });
		vi.spyOn(ctx.session.events, 'load').mockResolvedValue([] as never);
		vi.spyOn(ctx.session.events, 'post').mockResolvedValue(undefined);
	}

	it('the chart has no romaji labels, a tap shows the romaji, and the romaji-answer modes are gone', async () => {
		openHidden();
		const { container } = render(ScriptsPage, { props: { rest: '' }, context: ctx.context });
		const cell = await screen.findByRole('button', { name: 'あ, Not studied' });
		expect(container.querySelector('.cell .roman')).toBeNull();
		expect(screen.queryByRole('link', { name: /^Recognise/ })).toBeNull();
		expect(screen.queryByRole('link', { name: /^Read/ })).toBeNull();
		expect(screen.getByRole('link', { name: /^Recall/ })).toBeTruthy();
		expect(screen.getByTestId('romaji-hidden')).toBeTruthy();
		await fireEvent.click(cell);
		expect((await screen.findByRole('dialog')).querySelector('.sound')?.textContent).toBe('a');
	});

	it('a Recall prompt is the sound, with the romaji behind a hint', async () => {
		openHidden();
		const { container } = render(ScriptsPage, {
			props: { rest: 'hiragana/practice/recall' },
			context: ctx.context
		});
		const show = await screen.findByTestId('show-romaji');
		expect(container.querySelector('.shown')).toBeNull();
		await fireEvent.click(show);
		expect((await shownText(container)).length).toBeGreaterThan(0);
	});

	it('a Recognise round is not run', async () => {
		openHidden();
		const { container } = render(ScriptsPage, {
			props: { rest: 'hiragana/practice/recognise' },
			context: ctx.context
		});
		expect(await screen.findByTestId('romaji-hidden')).toBeTruthy();
		expect(container.querySelector('.run')).not.toBeNull();
		expect(container.querySelector('.choice-grid')).toBeNull();
	});
});

describe('the Cyrillic trainer (#711)', () => {
	it('opens a reading rule in a sheet with its examples, and a letter with its italic form and phonetic key', async () => {
		open('ru');
		render(ScriptsPage, { props: { rest: '' }, context: ctx.context });
		expect(await screen.findByRole('heading', { name: 'Reading rules' })).toBeTruthy();
		expect(screen.getByRole('link', { name: /^Italic/ }).getAttribute('href')).toBe(
			'/scripts/cyrillic/practice/forms'
		);
		await fireEvent.click(screen.getByRole('button', { name: /^Unstressed о and а/ }));
		const sheet = await screen.findByRole('dialog', { name: 'Unstressed о and а' });
		expect(within(sheet).getByText('вода\u0301')).toBeTruthy();
		cleanup();

		open('ru');
		render(ScriptsPage, { props: { rest: '' }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: /^Т, t/ }));
		const letter = await screen.findByRole('dialog', { name: 'Т' });
		expect(within(letter).getByText('In italics and handwriting')).toBeTruthy();
		// The italic form in the Cyrillic serif italic, the handwritten one in the handwriting face (#713).
		const italic = letter.querySelector<HTMLElement>('.italic')!;
		expect(italic.textContent?.trim()).toBe('Т т');
		expect(italic.style.fontFamily).toContain('PT Serif');
		const hand = letter.querySelector<HTMLElement>('.hand')!;
		expect(hand.textContent?.trim()).toBe('Т т');
		expect(hand.style.fontFamily).toContain('Marck Script');
		expect(within(letter).getByText('On a phonetic keyboard').closest('.row')?.textContent).toContain('T');
	});

	it('asks for the Cyrillic serif and handwriting faces while a Cyrillic system is shown', async () => {
		open('ru');
		const need = vi.spyOn(ctx.app.fonts, 'need');
		const { unmount } = render(ScriptsPage, { props: { rest: '' }, context: ctx.context });
		await screen.findByRole('heading', { name: 'Reading rules' });
		expect(need).toHaveBeenCalledWith('scripts', ['serif-Cyrl', 'hand-Cyrl']);
		unmount();
		expect(need).toHaveBeenLastCalledWith('scripts', []);
	});

	it('an Italic round shows the letter in italics and offers upright letters', async () => {
		const post = open('ru');
		const { container } = render(ScriptsPage, { props: { rest: 'cyrillic/practice/forms' }, context: ctx.context });
		const shown = await shownText(container);
		const shownEl = container.querySelector<HTMLElement>('.shown')!;
		// Half the rounds draw the letter in the handwriting face (formQuestion): the prompt names the face shown.
		const hand = shownEl.classList.contains('hand');
		expect(hand || shownEl.classList.contains('italic')).toBe(true);
		expect(shownEl.style.fontFamily).toMatch(hand ? /Marck Script/ : /PT Serif/);
		expect(
			screen.getByText(hand ? 'Which letter is this, handwritten?' : 'Which letter is this in italics?')
		).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: shown.trim() }));
		expect(await screen.findByText('Correct.')).toBeTruthy();
		expect(post.mock.calls[0][0][0]).toMatchObject({
			payload: { system: 'cyrillic', item: `cyrillic:italic:${shown.trim()}`, mode: 'forms', ok: true }
		});
	});

	it('a Read round shows the word stressed and its gloss in the meaning language of the workspace', async () => {
		open('ru');
		ctx.session.dictionaries.set([{ id: 4, language: 'ru', glossLanguage: 'de' }]);
		const { container } = render(ScriptsPage, { props: { rest: 'cyrillic/practice/read' }, context: ctx.context });
		const c = systemById('cyrillic')!;
		// Answer until a word comes up (a round mixes words and hard/soft syllables).
		for (let n = 0; n < 10; n++) {
			const prompt = (await shownText(container)).trim();
			const word = c.words.find((w) => w.shown === prompt);
			const syllable = c.syllables.find((y) => y.text === prompt);
			await fireEvent.click(screen.getByRole('button', { name: (word ?? syllable)!.roman }));
			if (word !== undefined) {
				expect(await screen.findByText(`Meaning: ${word.gloss.de}`)).toBeTruthy();
				return;
			}
			await fireEvent.click(await screen.findByRole('button', { name: 'Next' }));
		}
		throw new Error('no word in the round');
	});

	it('typing: the phonetic layout is a choice, remembered, and its key is the hint', async () => {
		open('ru');
		const { container } = render(ScriptsPage, { props: { rest: 'cyrillic/practice/type' }, context: ctx.context });
		const romanShown = (await shownText(container)).trim();
		const item = systemById('cyrillic')!.items.find((i) => i.roman === romanShown)!;
		await fireEvent.click(await screen.findByRole('radio', { name: 'Phonetic (ЯВЕРТЫ)' }));
		// The choice is the on-screen keyboard's key order (#712), kept for the workspace on this device.
		expect(readScreenKeyboard(localStorage, 7).order).toBe('phonetic');
		expect(screen.getByText(/Russian – Phonetic/)).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Show the key' }));
		expect(
			screen.getByText(
				item.phonetic === undefined
					? 'Phonetic layouts put this letter on different keys; check yours.'
					: `Key: ${item.phonetic}`
			)
		).toBeTruthy();
	});
});
