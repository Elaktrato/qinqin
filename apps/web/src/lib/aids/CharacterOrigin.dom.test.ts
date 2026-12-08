import { testContext } from '#lib/testing/context.ts';
import { cleanup, render, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../docs/contracts/origins/answer.json';
import { decodeOriginAnswer } from '#lib/origins/answer.ts';

const { getEntryOrigin } = vi.hoisted(() => ({ getEntryOrigin: vi.fn() }));
vi.mock('#lib/api/origins.ts', async (original) => ({ ...(await original<typeof import('#lib/api/origins.ts')>()), getEntryOrigin }));

import CharacterOrigin from './CharacterOrigin.svelte';

const ma = decodeOriginAnswer(fixture.answers[0].answer)!;

function open(props: Record<string, unknown> = {}, options: { user?: null } = {}) {
	const ctx = testContext(options);
	return render(CharacterOrigin, { props: { entryId: 7, written: '媽', language: 'zh', ...props }, context: ctx.context });
}

beforeEach(() => getEntryOrigin.mockReset());
afterEach(cleanup);

describe('CharacterOrigin (#230)', () => {
	it('shows the kind, the parts with their roles linked to their entries, the text and the Wiktionary credit', async () => {
		getEntryOrigin.mockResolvedValue(ma);
		const view = open();
		const section = await view.findByTestId('origin');
		expect(view.getByRole('heading', { name: 'Character origin' })).toBeTruthy();
		expect(section.textContent).toContain('Phono-semantic compound');
		const parts = view.getByRole('list', { name: 'Parts' });
		const links = [...parts.querySelectorAll('a')].map((a) => [a.textContent, a.getAttribute('href')]);
		expect(links).toEqual([
			['女', '/entry/12'],
			['馬', '/entry/13']
		]);
		expect(parts.textContent).toContain('meaning');
		expect(parts.textContent).toContain('sound');
		expect(parts.textContent).toContain('woman');
		expect(section.textContent).toContain(ma.text);
		const wiki = view.getByRole('link', { name: 'Wiktionary' });
		expect(wiki.getAttribute('href')).toBe('https://en.wiktionary.org/wiki/%E5%AA%BD#Chinese');
		expect(wiki.getAttribute('rel')).toContain('noopener');
		expect(view.getByRole('link', { name: 'CC BY-SA 4.0' })).toBeTruthy();
		expect(getEntryOrigin).toHaveBeenCalledWith(7);
	});

	it('names the variant shown and the language of the explaining entry; no links on a course card', async () => {
		getEntryOrigin.mockResolvedValue(ma);
		const view = open({ written: '妈', language: 'ja', links: false, heading: null });
		const section = await view.findByTestId('origin');
		expect(section.textContent).toContain('Shown for the form 媽.');
		expect(section.textContent).toContain("From Wiktionary's Chinese entry.");
		expect(view.getByRole('list', { name: 'Parts' }).querySelector('a')).toBeNull();
		expect(view.queryByRole('heading')).toBeNull();
	});

	it('draws nothing without an origin, on a failure, for a word, or signed out', async () => {
		getEntryOrigin.mockResolvedValue(null);
		let view = open();
		await waitFor(() => expect(getEntryOrigin).toHaveBeenCalledTimes(1));
		expect(view.queryByTestId('origin')).toBeNull();
		cleanup();

		getEntryOrigin.mockRejectedValueOnce(new Error('offline'));
		view = open();
		await waitFor(() => expect(getEntryOrigin).toHaveBeenCalledTimes(2));
		expect(view.queryByTestId('origin')).toBeNull();
		cleanup();

		view = open({ written: '好人' });
		view = open({}, { user: null });
		expect(getEntryOrigin).toHaveBeenCalledTimes(2);
		expect(view.queryByTestId('origin')).toBeNull();
	});
});
