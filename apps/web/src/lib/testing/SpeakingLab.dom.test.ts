import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import SpeakingLab from './SpeakingLab.svelte';
import { fakeMicrophone } from './fakeMicrophone';
import { concat, hz, silence, tone } from './speechSignals';

const RATE = 16000;

describe('the speaking lab (#213, developer page)', () => {
	it('records through the microphone, analyses the take and shows the tone verdicts', async () => {
		const take = concat(
			silence(RATE, 0.1),
			tone({ sampleRate: RATE, seconds: 0.3, f0: (t) => hz(200, 4 - (8 * t) / 0.3) }),
			silence(RATE, 0.1)
		);
		render(SpeakingLab, { microphone: fakeMicrophone({ samples: take, sampleRate: RATE }) });
		await fireEvent.input(screen.getByLabelText('Pinyin'), { target: { value: 'mà' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		await fireEvent.click(await screen.findByRole('button', { name: 'Stop' }));
		expect((await screen.findByTestId('tones')).textContent).toContain('mà: expected 4, heard 4 (falling), right');
		expect(screen.getByRole('img', { name: 'Your pitch line' })).not.toBeNull();
	});

	it('shows a refused microphone as a state', async () => {
		render(SpeakingLab, { microphone: fakeMicrophone({ problem: 'denied' }) });
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		expect(screen.getByTestId('mic-state').textContent).toBe('denied');
	});
});
