import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import HearingCheck from './HearingCheck.svelte';
import type { HearingAnswer, HearingCapabilities } from './hearing';

// Was it understood? (#430): the recogniser is named before anything is sent, a press sends the take, and the answer
// shows what was heard, the hints, and that recognition can be wrong.

const caps: HearingCapabilities = {
	available: true,
	reason: '',
	provider: 'openai',
	providerName: 'OpenAI',
	model: 'gpt-transcribe',
	source: 'own'
};

const answer: HearingAnswer = {
	heard: '四',
	understood: 'none',
	byReading: true,
	units: [
		{
			text: '是',
			status: 'different',
			heard: '四',
			hints: [{ kind: 'initial', expected: 'sh', heard: 's', tip: 'retroflex' }]
		}
	],
	provider: 'openai',
	providerName: 'OpenAI',
	model: 'gpt-transcribe',
	source: 'own'
};

const take = { samples: new Float32Array(16000), sampleRate: 16000 };

interface Over {
	capabilities?: () => Promise<HearingCapabilities>;
	check?: ReturnType<typeof vi.fn>;
	disabled?: boolean;
	language?: string;
}

function props(over: Over, check: ReturnType<typeof vi.fn>, theTake = take) {
	return {
		workspaceId: 7,
		language: over.language ?? 'zh',
		take: theTake,
		target: { text: '是', reading: 'shì' },
		disabled: over.disabled ?? false,
		capabilities: over.capabilities ?? (async () => caps),
		check: check as never
	};
}

function setup(over: Over = {}) {
	const check = over.check ?? vi.fn(async () => answer);
	// `target` is also a render option: the props go under `props`.
	const view = render(HearingCheck, { props: props(over, check) });
	return Object.assign(check, { view, over });
}

describe('HearingCheck', () => {
	it('names the recogniser, sends nothing before the press, then shows the answer', async () => {
		const check = setup();
		const button = await screen.findByRole('button', { name: 'Check if it was understood' });
		expect(screen.getByText(/Sends this recording to OpenAI \(gpt-transcribe\)/)).not.toBeNull();
		expect(check).not.toHaveBeenCalled();
		await fireEvent.click(button);
		expect(check).toHaveBeenCalledWith(7, take, { text: '是', reading: 'shì' });
		expect((await screen.findByTestId('speak-hearing-summary')).textContent).toContain(
			'Not understood as you meant it.'
		);
		const issues = screen.getByTestId('speak-hearing-issues').textContent ?? '';
		expect(issues).toContain('是: heard as 四.');
		expect(issues).toContain('The start sounded like s instead of sh.');
		expect(screen.getByText(/tip of the tongue curled back/)).not.toBeNull();
		expect(screen.getByTestId('speak-hearing-caveat').textContent).toContain('Speech recognition can be wrong');
	});

	it('says how to get it when no provider can hear, and nothing for other reasons', async () => {
		setup({ capabilities: async () => ({ ...caps, available: false, reason: 'no_hearing' }) });
		expect((await screen.findByTestId('speak-hearing-none')).textContent).toContain('Settings → AI');
	});

	it('names the neutral tone instead of numbering it', async () => {
		const neutral: HearingAnswer = {
			...answer,
			units: [
				{
					text: '子',
					status: 'tone',
					heard: '紫',
					hints: [{ kind: 'tone', expected: '5', heard: '3', tip: 'tone' }]
				}
			]
		};
		setup({ check: vi.fn(async () => neutral) });
		await fireEvent.click(await screen.findByRole('button', { name: 'Check if it was understood' }));
		expect((await screen.findByTestId('speak-hearing-issues')).textContent).toContain(
			'Tone 3 instead of the neutral tone.'
		);
	});

	it('says a comparison was as written only where sounds can be compared', async () => {
		const written: HearingAnswer = { ...answer, understood: 'partly', byReading: false };
		for (const [language, shown] of [
			['zh-TW', true],
			['en', false]
		] as const) {
			const check = setup({ language, check: vi.fn(async () => written) });
			await fireEvent.click(await screen.findByRole('button', { name: 'Check if it was understood' }));
			const caveat = (await screen.findByTestId('speak-hearing-caveat')).textContent ?? '';
			expect(caveat.includes('Compared as written')).toBe(shown);
			check.view.unmount();
		}
	});

	it('points to the administrator when the person may not add a key', async () => {
		setup({ capabilities: async () => ({ ...caps, available: false, reason: 'no_hearing_server' }) });
		const note = (await screen.findByTestId('speak-hearing-none')).textContent ?? '';
		expect(note).toContain('administrator');
		expect(note).not.toContain('Settings');
	});

	it('waits while a take is recorded, and a new take clears the answer', async () => {
		const capabilities = vi.fn(async () => caps);
		const check = setup({ capabilities, disabled: true });
		const button = await screen.findByRole('button', { name: 'Check if it was understood' });
		expect((button as HTMLButtonElement).disabled).toBe(true);
		await check.view.rerender(props({ capabilities }, check));
		await fireEvent.click(button);
		await screen.findByTestId('speak-hearing-summary');
		await check.view.rerender(
			props({ capabilities }, check, { samples: new Float32Array(16000), sampleRate: 16000 })
		);
		await screen.findByRole('button', { name: 'Check if it was understood' });
		expect(screen.queryByTestId('speak-hearing-summary')).toBeNull();
	});

	it('shows nothing when the AI is not set up on the server', async () => {
		const got = vi.fn(async () => ({ ...caps, available: false, reason: 'ai_disabled' }));
		setup({ capabilities: got });
		await vi.waitFor(() => expect(got).toHaveBeenCalled());
		expect(screen.queryByTestId('speak-hearing')).toBeNull();
		expect(screen.queryByTestId('speak-hearing-none')).toBeNull();
	});

	it('says when a take is too short to send', async () => {
		setup({ check: vi.fn(async () => null) });
		await fireEvent.click(await screen.findByRole('button', { name: 'Check if it was understood' }));
		expect((await screen.findByTestId('speak-hearing-failure')).textContent).toContain('too short');
	});
});
