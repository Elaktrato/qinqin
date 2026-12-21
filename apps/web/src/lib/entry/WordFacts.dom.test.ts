import { cleanup, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';
import { testContext, updateWorkspaces } from '#lib/testing/context.ts';
import type { PartnerHit } from './aspectPartners';
import WordFacts from './WordFacts.svelte';

afterEach(cleanup);

const grammar = (g: object) => ({ grammar: JSON.stringify(g) });

function open(
	language: string,
	attrs: Record<string, string>,
	{
		settings = {},
		hits = {},
		word = ''
	}: { settings?: Record<string, unknown>; hits?: Record<string, PartnerHit[]>; word?: string } = {}
) {
	const ctx = testContext();
	const ws: Workspace = { id: 4, language, name: '', settings, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	return render(WordFacts, {
		props: { language, attrs, word, find: async (q: string) => hits[q] ?? [] },
		context: ctx.context
	});
}

const line = () => screen.getByTestId('word-facts').textContent?.replace(/\s+/g, ' ').trim();

describe('WordFacts (#721)', () => {
	it("names a Russian noun's gender, animacy, number and indeclinability", () => {
		open('ru', grammar({ pos: 'noun', gender: 'm', animate: true }));
		expect(line()).toBe('masculine · animate');
		cleanup();
		open('ru', grammar({ pos: 'noun', gender: 'n', animate: false, number: 'singular-only' }));
		expect(line()).toBe('neuter · inanimate · singular only');
		cleanup();
		open('ru', grammar({ pos: 'noun', gender: 'm', animate: false, indeclinable: true }));
		expect(line()).toBe('masculine · inanimate · indeclinable');
		cleanup();
		open('ru', grammar({ pos: 'noun', gender: 'common', animate: true }));
		expect(line()).toBe('masculine or feminine · animate');
	});

	it('leaves out the gender of a plural-only noun', () => {
		open('ru', grammar({ pos: 'noun', gender: 'f', animate: false, number: 'plural-only' }));
		expect(line()).toBe('inanimate · plural only');
	});

	it('draws the gender in its colour, with its underline style, only with the aid on', () => {
		open('ru', grammar({ pos: 'noun', gender: 'f' }), { settings: { visualAids: { genderColors: true } } });
		const g = screen.getByText('feminine');
		expect(g.dataset.gender).toBe('die');
		expect(g.style.color).not.toBe('');
		expect(g.classList.contains('coloured')).toBe(true);
		cleanup();
		open('ru', grammar({ pos: 'noun', gender: 'f' }), { settings: { visualAids: { genderColors: false } } });
		expect(screen.getByText('feminine').style.color).toBe('');
	});

	it("names a verb's aspect and links its partner when the pairing is mutual (R8.2)", async () => {
		const verb = (id: number, written: string, stress: string, aspect: string, partners: string[]) => ({
			id,
			written,
			readings: [{ type: 'stress', value: stress }],
			attrs: grammar({ pos: 'verb', aspect, aspectPartners: partners })
		});
		const hits = {
			сказать: [verb(7, 'сказать', 'сказа́ть', 'perfective', ['говори́ть'])],
			говорить: [verb(9, 'говорить', 'говори́ть', 'imperfective', ['сказа́ть', 'поговорить'])]
		};
		open('ru', grammar({ pos: 'verb', aspect: 'imperfective', aspectPartners: ['сказа́ть', 'поговорить'] }), {
			hits,
			word: 'говори́ть'
		});
		const link = await screen.findByRole('link', { name: 'сказать' });
		expect(line()).toBe('imperfective · perfective: сказать');
		expect(link.getAttribute('href')).toBe('/entry/7');
		expect(link.getAttribute('lang')).toBe('ru');
		expect(link.querySelector('.stress-mark')?.textContent).toBe('а');
		cleanup();
		// поговори́ть names говори́ть first, but говори́ть's pair is сказа́ть: no partner is shown.
		open('ru', grammar({ pos: 'verb', aspect: 'perfective', aspectPartners: ['говори́ть'] }), {
			hits,
			word: 'поговори́ть'
		});
		await waitFor(() => expect(line()).toBe('perfective'));
		expect(screen.queryByRole('link')).toBeNull();
		cleanup();
		open('ru', grammar({ pos: 'verb', aspect: 'biaspectual' }));
		expect(line()).toBe('imperfective and perfective');
	});

	it('draws nothing for an adjective, a word without grammar or German', () => {
		open('ru', grammar({ pos: 'adjective' }));
		expect(screen.queryByTestId('word-facts')).toBeNull();
		cleanup();
		open('ru', {});
		expect(screen.queryByTestId('word-facts')).toBeNull();
		cleanup();
		open('de', grammar({ pos: 'noun', gender: 'm' }));
		expect(screen.queryByTestId('word-facts')).toBeNull();
	});
});
