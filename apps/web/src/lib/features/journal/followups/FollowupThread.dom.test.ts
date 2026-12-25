import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import { textHash } from '../textHash';
import { setAi, testContext } from '#lib/testing/context.ts';
import FollowupThread from './FollowupThread.svelte';
import source from './FollowupThread.svelte?raw';
import { FollowupsState, type FollowupsIo } from './followupsState.svelte';
import type { Followups } from './types';

const TEXT = '我是很好。';

function answeredDoc(
	annotationId: string,
	turnId: string,
	text = TEXT,
	originalOk = true,
	marks: string[] = []
): Followups {
	return {
		source: 'entry',
		sourceId: 'e1',
		reviewAt: 'r',
		threads: [
			{
				annotationId,
				messages: [
					{
						seq: 1,
						role: 'learner',
						text: 'Is mine fine?',
						textHash: textHash(text),
						turnId,
						createdAt: 'a'
					},
					{
						seq: 2,
						role: 'tutor',
						text: 'Yes, <b>both</b> work.',
						textHash: textHash(text),
						originalOk,
						model: 'm-1',
						provider: 'anthropic',
						turnId,
						createdAt: 'a'
					}
				]
			}
		],
		notMistakes: marks,
		updatedAt: 'u'
	};
}

function state(over: Partial<FollowupsIo> = {}): FollowupsState {
	let marks: string[] = [];
	let doc: Followups | null = null;
	return new FollowupsState(
		{
			load: async () => doc,
			ask: async (body) => (doc = answeredDoc(body.annotationId, body.turnId, TEXT, true, marks)),
			mark: async (id, on) => {
				marks = on ? [id] : [];
				return answeredDoc(id, 't1', TEXT, true, marks);
			},
			newTurnId: () => 't1',
			hideRomanisation: () => false,
			...over
		},
		'entry',
		'e1'
	);
}

const props = {
	annotationId: 'a1',
	kind: 'mistake' as const,
	currentText: TEXT,
	available: true,
	studyLang: 'zh-Hans',
	explanationLang: 'en'
};

afterEach(cleanup);

describe("FollowupThread with the learner's AI switch off", () => {
	function aiOff() {
		const ctx = testContext();
		ctx.session.features.set({ list: [{ id: 'ai', enabled: false }], status: 'ready' });
		return ctx.context;
	}

	it('keeps the answers already given readable, with no Ask', async () => {
		const fu = state({ load: async () => answeredDoc('a1', 't0') });
		await fu.load();
		render(FollowupThread, { props: { ...props, state: fu }, context: aiOff() });
		expect(screen.getByText('Yes, <b>both</b> work.')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Ask' })).toBeNull();
		expect(screen.queryByRole('button', { name: /^Ask/ })).toBeNull();
	});

	it('shows nothing for a thread with nothing in it', () => {
		render(FollowupThread, { props: { ...props, state: state() }, context: aiOff() });
		expect(screen.queryByTestId('followups-a1')).toBeNull();
	});
});

/** A signed-in context whose person has an AI key (aiReady). */
function withAi(available = true): Map<unknown, unknown> {
	const ctx = testContext();
	setAi(ctx.session, available);
	return ctx.context;
}

describe('FollowupThread (#298)', () => {
	it('asks, shows the answer as text marked as AI, keeps focus in the field and offers Not a mistake', async () => {
		const fu = state();
		render(FollowupThread, {
			props: { ...props, state: fu, providerNames: new Map([['anthropic', 'Anthropic']]) },
			context: withAi()
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Ask' }));
		const field = screen.getByRole('textbox', { name: 'Your question' });
		await waitFor(() => expect(document.activeElement).toBe(field));
		await fireEvent.input(field, { target: { value: 'Is mine fine?' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Ask' }));
		await screen.findByText('Yes, <b>both</b> work.');
		// The model's text is text, never markup.
		expect(document.querySelector('b')).toBeNull();
		expect(screen.getByText(/Answered by m-1 on Anthropic|Answered by .*m-1/)).toBeTruthy();
		// The field is still there, empty, and still focused (a phone keyboard stays up).
		expect(document.activeElement).toBe(field);
		expect((field as HTMLTextAreaElement).value).toBe('');
		expect(screen.getByText('The AI thinks what you wrote was fine.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Not a mistake' }));
		await screen.findByText(/You marked this as not a mistake/);
		await fireEvent.click(screen.getByRole('button', { name: 'Count it as a mistake again' }));
		await screen.findByRole('button', { name: 'Not a mistake' });
	});

	it('the field is read-only, never disabled, while the answer is on its way', async () => {
		let finish: (d: Followups) => void = () => {};
		const fu = state({
			ask: (body) =>
				new Promise<Followups>(
					(resolve) => (finish = () => resolve(answeredDoc(body.annotationId, body.turnId)))
				)
		});
		render(FollowupThread, { props: { ...props, state: fu }, context: withAi() });
		await fireEvent.click(screen.getByRole('button', { name: 'Ask' }));
		const field = screen.getByRole('textbox', { name: 'Your question' }) as HTMLTextAreaElement;
		await fireEvent.input(field, { target: { value: 'Why?' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Ask' }));
		await waitFor(() => expect(field.readOnly).toBe(true));
		expect(field.disabled).toBe(false);
		finish(answeredDoc('a1', 't1'));
		await waitFor(() => expect(field.readOnly).toBe(false));
	});

	it('marks an answer about an older version of the text; a suggestion has no Not a mistake', async () => {
		const fu = state();
		fu.set(answeredDoc('a1', 't1', 'an older text'));
		render(FollowupThread, { props: { ...props, kind: 'suggestion', state: fu }, context: withAi() });
		expect(screen.getByText(/About an earlier version of the entry/)).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Not a mistake' })).toBeNull();
		expect(screen.getByRole('button', { name: /Ask \(1 question\)/ })).toBeTruthy();
	});

	it('without a key keeps the answers readable, with no Ask, hint or settings link', async () => {
		const fu = state();
		fu.set(answeredDoc('a1', 't1'));
		render(FollowupThread, { props: { ...props, state: fu }, context: withAi(false) });
		expect(screen.getByText('Yes, <b>both</b> work.')).toBeTruthy();
		expect(screen.queryByRole('button', { name: /^Ask/ })).toBeNull();
		expect(screen.queryByRole('link', { name: 'Open Settings → AI' })).toBeNull();
	});

	it('renders model text only as text', () => {
		expect(source).not.toMatch(/\{@html/);
	});
});
