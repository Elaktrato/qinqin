import { testContext, updateWorkspaces, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte';
import { tick } from 'svelte';
import { afterEach, describe, expect, it, vi, beforeEach } from 'vitest';
import type { Entry } from '#lib/api/types.ts';
import type { FlowItem } from '../session/cardFlow';

vi.mock('#lib/components/PlayButton.svelte', () => ({ default: () => ({}) }));

import ToneCard from './ToneCard.svelte';
import CardHarness from '../face/testing/CardHarness.svelte';
import source from './ToneCard.svelte?raw';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const entry = {
	id: 1,
	language: 'zh',
	kind: 'word',
	written: '你好',
	readings: [{ type: 'pinyin', value: 'nǐ hǎo', plain: 'ni3hao3', ord: 0 }],
	senses: [],
	variants: [],
	sentences: [],
	badges: []
} as unknown as Entry;
const item: FlowItem = { cardId: 't1', kind: 'tone', entryId: 1, virtual: false, card: null };

afterEach(cleanup);

function setup(over: Record<string, unknown> = {}) {
	const onDone = vi.fn();
	const view = render(CardHarness, {
		props: { card: ToneCard, cardProps: { item, entry, done: false, onDone, ...over }, kindLabel: 'Tones' },
		context: ctx.context
	});
	return { onDone, ...view };
}

function pads(): HTMLElement[] {
	return screen.getAllByRole('img').filter((el) => el.classList.contains('pad'));
}

async function key(k: string): Promise<KeyboardEvent> {
	const event = new KeyboardEvent('keydown', { key: k, cancelable: true, bubbles: true });
	window.dispatchEvent(event);
	await Promise.resolve();
	return event;
}

describe('ToneCard answer readings', () => {
	const several = {
		...entry,
		written: '行',
		readings: [
			{ type: 'pinyin', value: 'xíng', plain: 'xing2', ord: 0 },
			{ type: 'pinyin', value: 'háng', plain: 'hang2', ord: 1 }
		]
	} as unknown as Entry;

	it('names Pinyin once and joins the readings with " | ", each in <strong>', () => {
		setup({ entry: several, done: true });
		const table = screen.getByRole('table', { name: 'Readings' });
		expect(table.textContent?.replace(/\s+/g, ' ').trim()).toBe('Pinyin xíng | háng');
		expect([...table.querySelectorAll('strong')].map((el) => el.textContent)).toEqual(['xíng', 'háng']);
	});

	it('one reading: a single value', () => {
		setup({ done: true });
		expect(screen.getByRole('table', { name: 'Readings' }).textContent?.replace(/\s+/g, ' ').trim()).toBe(
			'Pinyin nǐ hǎo'
		);
	});

	it('shows no table before the answer', () => {
		setup();
		expect(screen.queryByRole('table')).toBeNull();
	});
});

describe('ToneCard on the open page (#101)', () => {
	it('one pad per syllable with role img and its tone in the name', () => {
		setup();
		expect(pads().map((p) => p.getAttribute('aria-label'))).toEqual([
			'Syllable 1, 你: no tone yet',
			'Syllable 2, 好: no tone yet'
		]);
	});

	it('1–5 sets the highlighted syllable, ←/→ move, Backspace clears, Enter checks (keys unchanged)', async () => {
		const { onDone } = setup();
		expect((await key('3')).defaultPrevented).toBe(true);
		expect(pads()[0].getAttribute('aria-label')).toBe('Syllable 1, 你: third tone, dipping');
		await key('ArrowLeft');
		await key('Backspace');
		expect(pads()[0].getAttribute('aria-label')).toBe('Syllable 1, 你: no tone yet');
		await key('3');
		await key('ArrowRight');
		await key('3');
		expect(pads()[1].getAttribute('aria-label')).toBe('Syllable 2, 好: third tone, dipping');
		await key('Enter');
		expect(onDone).toHaveBeenCalledTimes(1);
		expect(onDone.mock.calls[0][0].suggested).toBe(3);
	});

	it('primary Check is disabled until every syllable has a tone', async () => {
		const { onDone } = setup();
		const check = screen.getByRole('button', { name: 'Check' }) as HTMLButtonElement;
		expect(check.closest('.dock')).not.toBeNull();
		expect(check.disabled).toBe(true);
		await key('3');
		expect(check.disabled).toBe(true);
		await key('4');
		expect(check.disabled).toBe(false);
		await fireEvent.click(check);
		expect(onDone).toHaveBeenCalledTimes(1);
		expect(onDone.mock.calls[0][0].meta.mistakes).toBe(1);
	});

	it('the selected tone number is pressed (aria-pressed) and underlined, not filled', async () => {
		setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Tone for syllable 1' }));
		await fireEvent.click(screen.getByRole('button', { name: '2: second tone, rising' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Tone for syllable 1' }));
		const pressed = document.querySelectorAll('.tone-buttons button[aria-pressed="true"]');
		expect(pressed).toHaveLength(1);
		const style = source.slice(source.indexOf('<style'));
		const selected = style.match(/\.tone-buttons button\.selected\s*\{([^}]*)\}/)?.[1] ?? '';
		expect(selected).toMatch(/color:\s*var\(--reading-accent\)/);
		expect(selected).not.toMatch(/background(-color)?:\s*(?!transparent)/);
		expect(style).not.toMatch(/#[0-9a-fA-F]{3,8}\b|\brgba?\(|opacity/);
	});

	it('the pads are in the work area; the word is the prompt', () => {
		setup();
		expect(document.querySelector('.face-prompt .fp-word')?.textContent).toBe('你好');
		expect(pads()[0].closest('.face-work')).not.toBeNull();
	});
});

describe('ToneCard with pinyin hidden (#284, owner decision)', () => {
	function hidePinyin() {
		const ws = { id: 4, language: 'zh', name: '', settings: { romanisation: { pinyin: 'never' } }, updatedAt: 't' };
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	}

	it('asks for the tones of the characters and answers with tone numbers and contours, never pinyin', async () => {
		hidePinyin();
		const { container } = setup();
		expect(pads().map((p) => p.getAttribute('aria-label'))).toEqual([
			'Syllable 1, 你: no tone yet',
			'Syllable 2, 好: no tone yet'
		]);
		await key('3');
		await key('2');
		await key('Enter');
		const answers = [...container.querySelectorAll<HTMLElement>('.answer')];
		expect(answers.map((a) => a.dataset.answerTone)).toEqual(['3', '3']);
		expect(answers[0].querySelector('svg.tone-contour')).not.toBeNull();
		expect(answers[0].textContent).toContain('third tone, dipping');
		expect(container.textContent).not.toMatch(/nǐ|hǎo|ni|hao/);
	});

	it('the answer has no pinyin table', () => {
		hidePinyin();
		const { container } = setup({ done: true });
		expect(screen.queryByRole('table', { name: 'Readings' })).toBeNull();
		expect(container.textContent).not.toContain('nǐ hǎo');
	});

	it('names syllables by number, not pinyin, when the characters do not line up', () => {
		hidePinyin();
		const erhua = {
			...entry,
			written: '一点儿',
			readings: [{ type: 'pinyin', value: 'yì diǎnr', plain: 'yi4dianr3', ord: 0 }]
		} as unknown as Entry;
		const { container } = setup({ entry: erhua });
		expect(pads().map((p) => p.getAttribute('aria-label'))).toEqual([
			'Syllable 1: no tone yet',
			'Syllable 2: no tone yet'
		]);
		expect(container.textContent).not.toMatch(/yi|dian/);
	});
});

describe('ToneCard and tone sandhi (#300)', () => {
	const buKeQi = {
		...entry,
		written: '不客气',
		readings: [{ type: 'pinyin', value: 'bù kè qi', plain: 'bu4ke4qi5', ord: 0 }]
	} as unknown as Entry;

	function workspace(settings: Record<string, unknown>) {
		const ws = { id: 4, language: 'zh', name: '', settings, updatedAt: 't' };
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	}

	async function answer(...tones: string[]): Promise<void> {
		for (const t of tones) await key(t);
		await key('Enter');
	}

	const rows = (container: HTMLElement) => [...container.querySelectorAll<HTMLElement>('.answer')];
	/** Each answer row as "citation" or "citation → spoken" (the arrow is decoration, the spoken part has a name). */
	const shown = (container: HTMLElement) =>
		rows(container).map((row) => {
			const citation = row.querySelector('.citation')?.textContent?.trim() ?? '';
			const spoken = row.querySelector('.spoken .shown')?.textContent?.trim();
			return spoken === undefined ? citation : `${citation} → ${spoken}`;
		});

	it('by default 2-4-5 (spoken) is right, and the answer shows bù → bú', async () => {
		const { onDone, container } = setup({ entry: buKeQi });
		await answer('2', '4', '5');
		expect(onDone.mock.calls[0][0]).toMatchObject({ suggested: 3, meta: { mistakes: 0 } });
		expect(shown(container)).toEqual(['bù → bú', 'kè', 'qi']);
		expect(rows(container)[0].dataset.spokenTone).toBe('2');
		expect(rows(container)[0].querySelector('.spoken .sr-only')?.textContent).toBe('spoken as bú');
	});

	it('by default 4-4-5 (citation) is right too', async () => {
		const { onDone } = setup({ entry: buKeQi });
		await answer('4', '4', '5');
		expect(onDone.mock.calls[0][0]).toMatchObject({ suggested: 3, meta: { mistakes: 0 } });
	});

	it('with "Grade spoken tones" only 2-4-5 is right, and the card says so', async () => {
		workspace({ tones: { gradeSpoken: true } });
		const { onDone, container } = setup({ entry: buKeQi });
		expect(container.querySelector('.face-prompt')?.textContent).toContain(
			'Mark the tones as spoken (tone sandhi).'
		);
		await answer('4', '4', '5');
		expect(onDone.mock.calls[0][0]).toMatchObject({ suggested: 2, meta: { mistakes: 1 } });
		expect(rows(container)[0].classList.contains('wrong')).toBe(true);
		cleanup();
		const again = setup({ entry: buKeQi });
		await answer('2', '4', '5');
		expect(again.onDone.mock.calls[0][0]).toMatchObject({ suggested: 3, meta: { mistakes: 0 } });
	});

	it('says nothing about spoken tones by default', () => {
		const { container } = setup({ entry: buKeQi });
		expect(container.querySelector('.face-prompt')?.textContent).not.toContain('spoken');
	});

	it('with "Show tone sandhi" off the answer shows citation tones only', async () => {
		workspace({ tones: { showSandhi: false } });
		const { onDone, container } = setup({ entry: buKeQi });
		await answer('2', '4', '5');
		expect(onDone.mock.calls[0][0]).toMatchObject({ meta: { mistakes: 0 } });
		expect(shown(container)).toEqual(['bù', 'kè', 'qi']);
		expect(container.querySelector('.spoken')).toBeNull();
	});

	it('with pinyin hidden the spoken tone is a tone number and contour too, never pinyin', async () => {
		workspace({ romanisation: { pinyin: 'never' } });
		const { container } = setup({ entry: buKeQi });
		await answer('2', '4', '5');
		const first = rows(container)[0];
		expect(first.querySelectorAll('svg.tone-contour')).toHaveLength(2);
		expect(first.textContent?.replace(/\s+/g, ' ')).toContain('4ˋ');
		expect(first.textContent?.replace(/\s+/g, ' ')).toContain('2ˊ');
		expect(first.querySelector('.spoken .sr-only')?.textContent).toBe('spoken as second tone, rising');
		expect(container.textContent).not.toMatch(/bù|bú|kè/);
	});

	it('the "1-1-5" report: the answer shows the dictionary tones, never the marked ones', async () => {
		const { onDone, container } = setup({ entry: buKeQi });
		await answer('1', '1', '5');
		expect(onDone.mock.calls[0][0]).toMatchObject({ suggested: 1, meta: { mistakes: 2 } });
		expect(shown(container)).toEqual(['bù → bú', 'kè', 'qi']);
		expect(rows(container).map((row) => row.dataset.answerTone)).toEqual(['4', '4', '5']);
		expect(rows(container).map((row) => row.classList.contains('wrong'))).toEqual([true, true, false]);
	});

	it('你好: 3-3 and 2-3 are both right; the answer shows nǐ → ní', async () => {
		const { onDone, container } = setup();
		await answer('2', '3');
		expect(onDone.mock.calls[0][0]).toMatchObject({ meta: { mistakes: 0 } });
		expect(shown(container)).toEqual(['nǐ → ní', 'hǎo']);
	});
});

describe('ToneCard on a phone (#486)', () => {
	const buKeQi = {
		...entry,
		written: '不客气',
		readings: [{ type: 'pinyin', value: 'bù kè qi', plain: 'bu4ke4qi5', ord: 0 }]
	} as unknown as Entry;
	const style = source.slice(source.indexOf('<style'));
	const rule = (selector: string) =>
		style.match(new RegExp(`\\n\\t${selector.replace(/\./g, '\\.')}\\s*\\{([^}]*)\\}`))?.[1] ?? '';

	it('three pads fit in one row: each syllable takes at most a third of the row, the pad stays square', () => {
		expect(rule('.syllables')).toMatch(/width:\s*100%/);
		expect(rule('.syllable')).toMatch(/max-width:\s*calc\(\(100% - 2 \* var\(--space-3\)\) \/ 3\)/);
		expect(rule('.syllable')).toMatch(/min-width:\s*0/);
		expect(rule('.pad')).toMatch(/width:\s*100%/);
		expect(rule('.pad')).toMatch(/aspect-ratio:\s*1/);
		expect(rule('.pad')).not.toMatch(/\bheight:\s*\d/);
	});

	it('no row of 1–5 under the pads: the tone buttons are not there until asked for', () => {
		const { container } = setup({ entry: buKeQi });
		expect(pads()).toHaveLength(3);
		expect(container.querySelector('.tone-buttons')).toBeNull();
		expect(screen.queryByRole('button', { name: /^[1-5]: / })).toBeNull();
		expect(container.querySelectorAll('.syllable')).toHaveLength(3);
		for (const syllable of container.querySelectorAll('.syllable'))
			expect(syllable.textContent).not.toMatch(/[1-5][ˉˊˇˋ·]/);
	});

	it('a button per pad chooses its tone without a gesture (WCAG 2.5.1): five tones, the choice, focus back', async () => {
		setup({ entry: buKeQi });
		const open = screen.getByRole('button', { name: 'Tone for syllable 2' });
		expect(open.getAttribute('type')).toBe('button');
		expect(open.getAttribute('aria-expanded')).toBe('false');
		await fireEvent.click(open);
		await tick();
		expect(open.getAttribute('aria-expanded')).toBe('true');
		const group = screen.getByRole('group', { name: 'Tone for syllable 2' });
		expect(open.getAttribute('aria-controls')).toBe(group.id);
		const tones = within(group).getAllByRole('button');
		expect(tones.map((b) => b.getAttribute('aria-label'))).toEqual([
			'1: first tone, high level',
			'2: second tone, rising',
			'3: third tone, dipping',
			'4: fourth tone, falling',
			'5: neutral tone'
		]);
		expect(document.activeElement).toBe(tones[0]);
		await fireEvent.click(tones[3]);
		await tick();
		expect(pads()[1].getAttribute('aria-label')).toBe('Syllable 2, 客: fourth tone, falling');
		expect(screen.queryByRole('group', { name: 'Tone for syllable 2' })).toBeNull();
		expect(open.getAttribute('aria-expanded')).toBe('false');
		expect(document.activeElement).toBe(open);
	});

	it('opened again, the chosen tone is pressed and has focus; Escape closes and returns focus', async () => {
		setup({ entry: buKeQi });
		await key('4');
		const open = screen.getByRole('button', { name: 'Tone for syllable 1' });
		await fireEvent.click(open);
		await tick();
		const pressed = screen.getByRole('button', { name: '4: fourth tone, falling' });
		expect(pressed.getAttribute('aria-pressed')).toBe('true');
		expect(document.activeElement).toBe(pressed);
		await fireEvent.keyDown(pressed, { key: 'Escape' });
		await tick();
		expect(screen.queryByRole('group', { name: 'Tone for syllable 1' })).toBeNull();
		expect(document.activeElement).toBe(open);
		expect(pads()[0].getAttribute('aria-label')).toBe('Syllable 1, 不: fourth tone, falling');
	});

	it('swipe and tap stay: a tap on a pad is the neutral tone; the 1–5 keys still set the highlighted pad', async () => {
		setup({ entry: buKeQi });
		const pad = pads()[2];
		pad.setPointerCapture = () => {};
		await fireEvent.pointerDown(pad, {
			isPrimary: true,
			pointerType: 'touch',
			clientX: 10,
			clientY: 10,
			pointerId: 1
		});
		await fireEvent.pointerUp(pad, {
			isPrimary: true,
			pointerType: 'touch',
			clientX: 10,
			clientY: 10,
			pointerId: 1
		});
		expect(pad.getAttribute('aria-label')).toBe('Syllable 3, 气: neutral tone');
	});

	it('no tone buttons once the answer is checked', async () => {
		setup({ entry: buKeQi, done: true });
		expect(screen.queryByRole('button', { name: /^Tone for/ })).toBeNull();
	});
});
