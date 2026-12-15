import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync } from 'svelte';
import type { SpeakEnd, VoiceCheck, VoiceSource } from '#lib/audio/voice.ts';
import ReadAloudBar from './ReadAloudBar.svelte';
import { planRange } from './readAloud';
import { ReadAloudPlayer } from './readAloudPlayer.svelte';
import { liveText } from './readAloudText';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});
afterEach(cleanup);

function voice(check: VoiceCheck, canOpenSettings = false): VoiceSource & { ends: ((e: SpeakEnd) => void)[] } {
	const ends: ((e: SpeakEnd) => void)[] = [];
	return {
		id: 'fake',
		ends,
		canOpenSettings,
		openSettings: vi.fn(async () => undefined),
		check: async () => check,
		speak: () => new Promise<SpeakEnd>((r) => ends.push(r)),
		stop: () => undefined
	};
}

const plan = planRange(['一。二。'], { p: 0, offset: 0 }, null);

async function mount(check: VoiceCheck = 'ok', canOpenSettings = false) {
	const v = voice(check, canOpenSettings);
	const player = new ReadAloudPlayer({ voice: () => v });
	const onrate = vi.fn();
	const onshadowing = vi.fn();
	render(ReadAloudBar, {
		props: { player, language: 'Japanese', onrate, onshadowing } as never,
		context: ctx.context
	});
	await player.start(plan, { lang: 'ja', openEnded: true });
	flushSync();
	return { v, player, onrate, onshadowing };
}

describe('ReadAloudBar', () => {
	it('is a labelled region with named controls; pause and resume swap the button', async () => {
		const { player } = await mount();
		const bar = screen.getByRole('region', { name: 'Read aloud' });
		expect(bar).toBeTruthy();
		for (const name of ['Previous sentence', 'Pause', 'Next sentence', 'Stop reading aloud']) {
			expect(screen.getByRole('button', { name })).toBeTruthy();
		}
		await fireEvent.click(screen.getByRole('button', { name: 'Pause' }));
		expect(player.state).toBe('paused');
		expect(screen.getByRole('button', { name: 'Resume' })).toBeTruthy();
		expect(screen.getByText('Paused')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Next sentence' }));
		expect(player.current?.text).toBe('二。');
	});

	it('says which sentence is read, as words and a line; Pause is the filled control (#362 part 2)', async () => {
		const { player } = await mount();
		const line = screen.getByRole('progressbar', { name: 'Read aloud' });
		expect(line.getAttribute('aria-valuetext')).toBe('Sentence 1 of 2');
		expect(screen.getByRole('button', { name: 'Pause' }).className).toContain('filled');
		await fireEvent.click(screen.getByRole('button', { name: 'Next sentence' }));
		expect(player.index).toBe(1);
		expect(screen.getByRole('progressbar', { name: 'Read aloud' }).getAttribute('aria-valuetext')).toBe(
			'Sentence 2 of 2'
		);
	});

	it('offers the speed steps and the shadowing switch with its explanation', async () => {
		const { onrate, onshadowing } = await mount();
		const speed = screen.getByRole('combobox', { name: 'Speed' }) as HTMLSelectElement;
		expect(Array.from(speed.options).map((o) => o.textContent)).toEqual(['0.6×', '0.75×', '0.9×', '1×', '1.25×']);
		expect(speed.value).toBe('0.9');
		await fireEvent.change(speed, { target: { value: '1.25' } });
		expect(onrate).toHaveBeenCalledWith(1.25);
		const shadowing = screen.getByRole('checkbox', { name: 'Shadowing' });
		expect(shadowing.getAttribute('aria-describedby')).toBe('aloud-shadowing-hint');
		const hint = document.getElementById('aloud-shadowing-hint')!;
		expect(hint.textContent).toBe('Pauses after each sentence so you can repeat it.');
		// Seen on a phone too: visible text, not a tooltip or hidden description.
		expect(hint.classList.contains('visually-hidden')).toBe(false);
		expect(hint.closest('[title]')).toBeNull();
		expect(screen.getByText('Pauses after each sentence so you can repeat it.')).toBe(hint);
		await fireEvent.click(shadowing);
		expect(onshadowing).toHaveBeenCalledWith(true);
	});

	it('shows the learner’s turn without a live region', async () => {
		const { v, player } = await mount();
		player.setShadowing(true);
		v.ends[0]('ended');
		await new Promise((r) => setTimeout(r, 0));
		flushSync();
		expect(player.state).toBe('turn');
		const turn = screen.getByText('Your turn: say the sentence.');
		expect(turn.closest('[aria-live], [role="status"]')).toBeNull();
		expect(liveText(player, 'Japanese')).toBe('Reading aloud');
		player.stop();
	});

	it('no voice: says so, offers the voice settings where they exist, Try again and Close', async () => {
		const { v, player } = await mount('missing', true);
		expect(screen.getByText(/There’s no Japanese voice on this device/)).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Open voice settings' }));
		expect(v.openSettings).toHaveBeenCalled();
		expect(screen.getByRole('button', { name: 'Try again' })).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Close' }));
		expect(player.state).toBe('idle');
	});

	it('a browser without speech: no settings button and no Try again', async () => {
		await mount('unsupported');
		expect(screen.getByText('This browser can’t read text aloud.')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Open voice settings' })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Try again' })).toBeNull();
	});
});

describe('liveText', () => {
	it('announces state changes only', () => {
		const base = { problem: null, ended: null } as const;
		expect(liveText({ ...base, state: 'idle' }, 'Japanese')).toBe('');
		expect(liveText({ ...base, state: 'idle', ended: 'stopped' }, 'Japanese')).toBe('Stopped reading aloud');
		expect(liveText({ ...base, state: 'idle', ended: 'book' }, 'Japanese')).toBe('End of the book');
		expect(liveText({ ...base, state: 'idle', ended: 'selection' }, 'Japanese')).toBe(
			'Finished reading the selection'
		);
		expect(liveText({ ...base, state: 'speaking' }, 'Japanese')).toBe(
			liveText({ ...base, state: 'turn' }, 'Japanese')
		);
		expect(liveText({ ...base, state: 'turning' }, 'Japanese')).toBe('On to the next chapter…');
		expect(liveText({ ...base, state: 'problem', problem: 'nothing' }, 'Japanese')).toBe(
			'There’s nothing to read aloud here.'
		);
	});
});
