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

describe('WordFacts for Portuguese (#745)', () => {
	const pt = (g: object, more: Record<string, string> = {}) => ({ grammar: JSON.stringify(g), ...more });

	it("names a noun's gender in its colour, its plural and its feminine", () => {
		open('pt', pt({ pos: 'noun', gender: 'm', plural: ['cães'], feminine: ['cadela'] }));
		expect(line()).toBe('masculine · plural cães · feminine cadela');
		const named = screen.getByTestId('word-facts').querySelector('[data-gender="der"]');
		expect(named?.classList.contains('coloured')).toBe(true);
		expect(screen.getByText('cães').getAttribute('lang')).toBe('pt-PT');
		cleanup();
		open('pt', pt({ pos: 'noun', gender: 'common', plural: ['estudantes'] }));
		expect(line()).toBe('masculine or feminine · plural estudantes');
		cleanup();
		// A noun whose gender changes with its meaning (o/a capital) has none in the data: only its plural.
		open('pt', pt({ pos: 'noun', plural: ['capitais'] }));
		expect(line()).toBe('plural capitais');
	});

	it("names an adjective's feminine and plurals, or one form for both genders", () => {
		open('pt', pt({ pos: 'adjective', plural: ['bons'], feminine: ['boa'], femininePlural: ['boas'] }));
		expect(line()).toBe('feminine boa · plural bons · feminine plural boas');
		cleanup();
		open('pt', pt({ pos: 'adjective', uniform: true, plural: ['felizes'] }));
		expect(line()).toBe('one form for both genders · plural felizes');
	});

	it('labels a Brazilian word, and a spelling of Brazil or from before 1990 with the word of Portugal linked', async () => {
		open('pt', pt({ pos: 'noun', gender: 'm', plural: ['ônibus'] }, { variety: 'BR' }));
		expect(line()).toBe('Brazil · masculine · plural ônibus');
		cleanup();
		const hits: Record<string, PartnerHit[]> = {
			económico: [
				{ id: 9, written: 'econômico', attrs: { variety: 'BR', spelling: 'económico' } },
				{ id: 8, written: 'económico', attrs: {} }
			],
			ação: [{ id: 5, written: 'ação', attrs: {} }]
		};
		open('pt', pt({ pos: 'adjective' }, { variety: 'BR', spelling: 'económico' }), { hits });
		const link = await screen.findByRole('link', { name: 'económico' });
		expect(line()).toBe('Brazilian spelling · in Portugal: económico');
		expect(link.getAttribute('href')).toBe('/entry/8');
		expect(link.getAttribute('lang')).toBe('pt-PT');
		cleanup();
		open('pt', pt({ pos: 'noun' }, { variety: 'pre1990', spelling: 'ação' }), { hits });
		await screen.findByRole('link', { name: 'ação' });
		expect(line()).toBe('spelling before the 1990 agreement · today: ação');
		cleanup();
		// A word of Portugal needs no label: it is the norm taught.
		open('pt', pt({ pos: 'noun', gender: 'm', plural: ['autocarros'] }, { variety: 'PT' }));
		expect(line()).toBe('masculine · plural autocarros');
	});

	it('names the headword of Portugal as text when its entry cannot be found', async () => {
		open('pt', pt({ pos: 'noun' }, { variety: 'BR', spelling: 'contacto' }));
		await waitFor(() => expect(line()).toBe('Brazilian spelling · in Portugal: contacto'));
		expect(screen.queryByRole('link')).toBeNull();
	});

	it('labels an English American spelling, links its British headword and shows the American IPA last', async () => {
		open(
			'en',
			{ variety: 'US', spelling: 'colour', ipaUS: '/ˈkʌlɚ/' },
			{ hits: { colour: [{ id: 9, written: 'colour' }] } }
		);
		await waitFor(() =>
			expect(line()).toBe('American spelling · in Britain: colour · American pronunciation: /ˈkʌlɚ/')
		);
		expect(screen.getByRole('link', { name: 'colour' }).getAttribute('href')).toBe('/entry/9');
		cleanup();
		open('en', { variety: 'US' });
		expect(line()).toBe('North America');
		cleanup();
		open('en', { ipaUS: '/ˈwɔːtɚ/' });
		expect(line()).toBe('American pronunciation: /ˈwɔːtɚ/');
	});
});

describe('WordFacts for French', () => {
	it('labels a regional word, and a regional form with the word it stands for linked', async () => {
		open('fr', { variety: 'regional', spelling: 'il' }, { hits: { il: [{ id: 4, written: 'il' }] } });
		await waitFor(() => expect(line()).toBe('regional form · for il'));
		expect(screen.getByRole('link', { name: 'il' }).getAttribute('href')).toBe('/entry/4');
		cleanup();
		open('fr', { variety: 'regional' });
		expect(line()).toBe('regional');
		cleanup();
		// tabarnac stands for tabarnak, itself a regional word with a page of its own: still linked.
		open(
			'fr',
			{ variety: 'regional', spelling: 'tabarnak' },
			{ hits: { tabarnak: [{ id: 7, written: 'tabarnak', attrs: { variety: 'regional' } }] } }
		);
		await screen.findByRole('link', { name: 'tabarnak' });
		expect(line()).toBe('regional form · for tabarnak');
	});
});
