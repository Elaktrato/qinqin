import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import { testContext, updateWorkspaces } from '#lib/testing/context.ts';
import type { Workspace } from '#lib/api/types.ts';

import fixture from '../../../../../docs/contracts/inflection/tables.json';
import EntryInflection from './EntryInflection.svelte';

afterEach(cleanup);

function attrsOf(word: string): Record<string, string> {
	const c = fixture.cases.find((x) => x.word === word);
	if (!c) throw new Error(word);
	return c.attrs as Record<string, string>;
}

/** open: the Forms section of `attrs`, unfolded (#721: folded by default). */
async function open(
	attrs: Record<string, string>,
	language: string,
	{ settings = {}, word }: { settings?: Record<string, unknown>; word?: string } = {}
) {
	const ctx = testContext();
	const ws: Workspace = { id: 4, language, name: '', settings, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	render(EntryInflection, { props: { attrs, language, word }, context: ctx.context });
	await fireEvent.click(screen.getByRole('button', { name: 'Show forms' }));
}

/** The text of a row's cells as a reader sees it: a drawn stress mark is not text (#719). */
const cells = (r: HTMLElement): string =>
	[...r.querySelectorAll('th, td')].map((c) => (c.textContent ?? '').replace(/\s+/g, ' ').trim()).join(' | ');

/** The letters drawn with a stress mark in an element, in order. */
const marked = (el: Element): string[] => [...el.querySelectorAll('.stress-mark')].map((m) => m.textContent ?? '');

describe('EntryInflection', () => {
	it('draws a noun declension with case rows and number columns', async () => {
		await open(attrsOf('Haus'), 'de');
		const table = screen.getByRole('table', { name: 'Declension' });
		const rows = within(table).getAllByRole('row');
		expect(rows.map(cells)).toEqual([
			'Case | Singular | Plural',
			'Nominative | das Haus | die Häuser',
			'Genitive | des Hauses | der Häuser',
			'Dative | dem Haus / dem Hause | den Häusern',
			'Accusative | das Haus | die Häuser'
		]);
		expect(within(table).getByRole('rowheader', { name: 'Dative' })).toBeTruthy();
		expect(within(table).getByText('dem Hause').getAttribute('lang')).toBe('de');
	});

	it('draws a verb with its tenses, imperative, participle and auxiliary', async () => {
		await open(attrsOf('gehen'), 'de');
		const present = screen.getByRole('table', { name: 'Present' });
		expect(within(present).getAllByRole('row')).toHaveLength(6);
		expect(within(present).getByRole('rowheader', { name: 'er/sie/es' })).toBeTruthy();
		const text = (document.body.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('Imperative geh! (du) · geht! (ihr)');
		expect(text).toContain('Past participle (Partizip II) gegangen');
		expect(text).toContain('Perfect with sein');
	});

	it('draws a Russian adjective with gender columns and its short forms (#710), each form stressed (#721)', async () => {
		await open(attrsOf('хороший'), 'ru');
		const table = screen.getByRole('table', { name: 'Declension' });
		const rows = within(table).getAllByRole('row');
		expect(rows.map(cells)[0]).toBe('Case | Masculine | Feminine | Neuter | Plural');
		// The stress is drawn over its vowel, never written into the text (plan ruling R7.1).
		expect(rows.map(cells)).toContain('Instrumental | хорошим | хорошей / хорошею | хорошим | хорошими');
		expect(rows.map(cells).at(-1)).toBe('Short form | хорош | хороша | хорошо | хороши');
		const short = rows.at(-1) as HTMLElement;
		expect(marked(short)).toEqual(['о', 'а', 'о', 'и']);
		const instrumental = within(table).getByRole('rowheader', { name: 'Instrumental' })
			.parentElement as HTMLElement;
		expect([...instrumental.querySelectorAll('td [lang]')].map((e) => e.getAttribute('lang'))).toEqual(
			Array(5).fill('ru')
		);
		expect(table.textContent).not.toContain('\u0301');
		const text = (document.body.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('Comparative лучше');
	});

	it('draws a Russian verb with Russian pronouns, its future and its past by gender (#710)', async () => {
		await open(attrsOf('сказать'), 'ru');
		const future = screen.getByRole('table', { name: 'Future' });
		expect(within(future).getByRole('rowheader', { name: 'ты' })).toBeTruthy();
		const past = screen.getByRole('table', { name: 'Past' });
		const rows = within(past)
			.getAllByRole('row')
			.map((r) => [...r.querySelectorAll('th, td')].map((c) => (c.textContent ?? '').trim()).join(' | '));
		expect(rows).toEqual(['он | сказал', 'она | сказала', 'оно | сказало', 'они | сказали']);
		// она́, сказа́л, сказа́ла, оно́, сказа́ло, они́, сказа́ли (он has one vowel: no mark).
		expect(marked(past)).toEqual(['а', 'а', 'а', 'о', 'а', 'и', 'а']);
		const text = (document.body.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('Imperative скажи (ты) · скажите (вы)');
		expect(screen.queryByRole('table', { name: 'Simple past (Präteritum)' })).toBeNull();
	});

	it('draws a Portuguese verb: its tenses in order, both imperatives, the gerund and the participle (#736)', async () => {
		await open(attrsOf('ser'), 'pt');
		const captions = screen.getAllByRole('table').map((t) => t.querySelector('caption')?.textContent?.trim());
		expect(captions).toEqual([
			'Present (presente)',
			'Preterite (pretérito perfeito simples)',
			'Imperfect (pretérito imperfeito)',
			'Pluperfect (pretérito mais-que-perfeito simples)',
			'Future (futuro)',
			'Conditional (condicional)',
			'Present subjunctive (presente do conjuntivo)',
			'Imperfect subjunctive (pretérito imperfeito do conjuntivo)',
			'Future subjunctive (futuro do conjuntivo)',
			'Personal infinitive (infinitivo pessoal)'
		]);
		const present = screen.getByRole('table', { name: 'Present (presente)' });
		expect(within(present).getByText('és').getAttribute('lang')).toBe('pt-PT');
		// vós is folded as archaic or regional (#745): no row, no imperative form, until it is asked for.
		expect(within(present).queryByRole('rowheader', { name: 'vós' })).toBeNull();
		const text = (document.body.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('Imperative (imperativo) sê (tu) · seja (você) · sejamos (nós) · sejam (vocês)');
		expect(text).not.toContain('sois');
		const show = screen.getByRole('button', { name: 'Show vós (archaic or regional)' });
		expect(show.getAttribute('aria-expanded')).toBe('false');
		await fireEvent.click(show);
		expect(within(present).getByRole('rowheader', { name: 'vós' })).toBeTruthy();
		expect(within(present).getByText('sois')).toBeTruthy();
		expect((document.body.textContent ?? '').replace(/\s+/g, ' ')).toContain(
			'Imperative (imperativo) sê (tu) · seja (você) · sejamos (nós) · sede (vós) · sejam (vocês)'
		);
		expect(screen.getByRole('button', { name: 'Hide vós' }).getAttribute('aria-expanded')).toBe('true');
		expect(text).toContain('Negative imperative (imperativo negativo) não sejas (tu) · não seja (você)');
		expect(text).toContain('Gerund (gerúndio) sendo');
		expect(text).toContain('Past participle (particípio passado) sido');
		expect(text).not.toContain('Partizip');
	});

	it('draws a Spanish verb with vosotros, its tenses named as Spain names them and usted in the imperative (#207)', async () => {
		const row = (f: string[]) => ({
			'1s': [f[0]],
			'2s': [f[1]],
			'3s': [f[2]],
			'1p': [f[3]],
			'2p': [f[4]],
			'3p': [f[5]]
		});
		const conjugation = {
			present: row(['hablo', 'hablas', 'habla', 'hablamos', 'habláis', 'hablan']),
			preterite: row(['hablé', 'hablaste', 'habló', 'hablamos', 'hablasteis', 'hablaron']),
			imperfect: row(['hablaba', 'hablabas', 'hablaba', 'hablábamos', 'hablabais', 'hablaban']),
			'future-subjunctive': row(['hablare', 'hablares', 'hablare', 'habláremos', 'hablareis', 'hablaren']),
			imperative: { '2s': ['habla'], '3s': ['hable'], '1p': ['hablemos'], '2p': ['hablad'], '3p': ['hablen'] },
			gerund: ['hablando'],
			participle: ['hablado']
		};
		await open({ conjugation: JSON.stringify(conjugation) }, 'es');
		const captions = screen.getAllByRole('table').map((t) => t.querySelector('caption')?.textContent?.trim());
		expect(captions).toEqual([
			'Present (presente)',
			'Preterite (pretérito indefinido)',
			'Imperfect (pretérito imperfecto)',
			'Future subjunctive (futuro de subjuntivo, archaic)'
		]);
		const present = screen.getByRole('table', { name: 'Present (presente)' });
		// vosotros is taught in Spain: its row is shown, not folded.
		expect(within(present).getAllByRole('row').map(cells)).toEqual([
			'yo | hablo',
			'tú | hablas',
			'él/ella/usted | habla',
			'nosotros/nosotras | hablamos',
			'vosotros/vosotras | habláis',
			'ellos/ellas/ustedes | hablan'
		]);
		expect(screen.queryByRole('button', { name: /^Show / })).toBeNull();
		const text = (document.body.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('Imperative (imperativo) habla (tú) · hable (usted) · hablemos (nosotros/nosotras)');
		expect(text).toContain('Gerund (gerundio) hablando');
		expect(text).toContain('Past participle (participio) hablado');
		expect(text).not.toContain('gerúndio');
	});

	it('draws a French verb with je/j’, its tenses named as France names them and its participles', async () => {
		const row = (f: string[]) => ({
			'1s': [f[0]],
			'2s': [f[1]],
			'3s': [f[2]],
			'1p': [f[3]],
			'2p': [f[4]],
			'3p': [f[5]]
		});
		const conjugation = {
			present: row(['aime', 'aimes', 'aime', 'aimons', 'aimez', 'aiment']),
			preterite: row(['aimai', 'aimas', 'aima', 'aimâmes', 'aimâtes', 'aimèrent']),
			imperative: { '2s': ['aime'], '1p': ['aimons'], '2p': ['aimez'] },
			gerund: ['aimant'],
			participle: ['aimé']
		};
		await open({ conjugation: JSON.stringify(conjugation) }, 'fr');
		const captions = screen.getAllByRole('table').map((t) => t.querySelector('caption')?.textContent?.trim());
		expect(captions).toEqual(['Present (présent)', 'Past historic (passé simple)']);
		const present = screen.getByRole('table', { name: 'Present (présent)' });
		expect(within(present).getAllByRole('row').map(cells)[0]).toBe("je/j' | aime");
		const text = (document.body.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('Imperative (impératif)');
		expect(text).toContain('Present participle (participe présent) aimant');
		expect(text).toContain('Past participle (participe passé) aimé');
		expect(text).not.toContain('gerúndio');
		expect(text).not.toContain('Partizip');
	});

	it('draws an impersonal Portuguese verb with its third persons only (#736)', async () => {
		await open(attrsOf('chover'), 'pt');
		const present = screen.getByRole('table', { name: 'Present (presente)' });
		const rows = within(present).getAllByRole('row');
		expect(rows.map(cells)).toEqual(['ele/ela/você | chove', 'eles/elas/vocês | chovem']);
	});

	it('is folded by default: the heading and a Show forms button; the button unfolds and folds the tables (#721)', async () => {
		const ctx = testContext();
		render(EntryInflection, { props: { attrs: attrsOf('Haus'), language: 'de' }, context: ctx.context });
		expect(screen.getByRole('heading', { name: 'Forms' })).toBeTruthy();
		const show = screen.getByRole('button', { name: 'Show forms' });
		expect(show.getAttribute('aria-expanded')).toBe('false');
		expect(screen.queryByRole('table')).toBeNull();
		await fireEvent.click(show);
		const hide = screen.getByRole('button', { name: 'Hide forms' });
		expect(hide.getAttribute('aria-expanded')).toBe('true');
		expect(document.getElementById(hide.getAttribute('aria-controls') ?? '')?.querySelector('table')).toBeTruthy();
		await fireEvent.click(hide);
		expect(screen.queryByRole('table')).toBeNull();
	});

	it("notes under a Russian past that it agrees with the subject, with the word's own forms (#721)", async () => {
		await open(attrsOf('сказать'), 'ru', { word: 'сказа́ть' });
		const note = screen.getByTestId('past-note');
		expect(note.textContent?.replace(/\s+/g, ' ').trim()).toBe(
			'The past tense agrees with the subject in gender and number: a man says я сказал, a woman я сказала; the plural has one form: мы сказали.'
		);
		expect(marked(note)).toEqual(['а', 'а', 'а']);
		expect(note.querySelector('[lang="ru"]')).toBeTruthy();
	});

	it('gives no past note for a verb said of no я or of one sex only (the teachers, R8.4)', async () => {
		for (const word of ['хоте́ться', 'жени́ться', 'нача́ться']) {
			await open(attrsOf('сказать'), 'ru', { word });
			expect(screen.queryByTestId('past-note'), word).toBeNull();
			cleanup();
		}
	});

	it('notes the future of an imperfective verb: буду, будешь … with the infinitive (#721)', async () => {
		const grammar = JSON.stringify({ pos: 'verb', aspect: 'imperfective', aspectPartners: ['сказа́ть'] });
		await open({ ...attrsOf('идти'), grammar }, 'ru', { word: 'говори́ть' });
		const note = screen.getByTestId('future-note');
		expect(note.textContent?.replace(/\s+/g, ' ').trim()).toBe(
			'Imperfective verbs form the future with буду, будешь, будет … and the infinitive: я буду говорить.'
		);
		// бу́ду, бу́дешь, бу́дет, then я бу́ду говори́ть.
		expect(marked(note)).toEqual(['у', 'у', 'у', 'у', 'и']);
	});

	it('gives no future note for a perfective verb, быть, мочь or a one-direction motion verb (the teachers, R8.4)', async () => {
		await open({ ...attrsOf('сказать'), grammar: JSON.stringify({ pos: 'verb', aspect: 'perfective' }) }, 'ru', {
			word: 'сказа́ть'
		});
		expect(screen.queryByTestId('future-note')).toBeNull();
		const grammar = JSON.stringify({ pos: 'verb', aspect: 'imperfective' });
		for (const word of ['идти́', 'быть', 'мочь', 'е́хать', 'хоте́ться']) {
			cleanup();
			await open({ ...attrsOf('идти'), grammar }, 'ru', { word });
			expect(screen.queryByTestId('future-note'), word).toBeNull();
		}
	});

	it('draws the six Russian case rows in their case colours with the aid on (#721)', async () => {
		await open(attrsOf('рука'), 'ru', { settings: { visualAids: { caseColors: true } } });
		const table = screen.getByRole('table', { name: 'Declension' });
		const rows = [...table.querySelectorAll<HTMLElement>('tbody tr')];
		expect(rows.map((r) => r.dataset.case)).toEqual([
			'nominative',
			'genitive',
			'dative',
			'accusative',
			'instrumental',
			'prepositional'
		]);
		const colours = rows.map((r) => r.style.color);
		expect(colours.every((c) => c !== '')).toBe(true);
		expect(new Set(colours).size).toBe(6);
	});

	it('draws nothing without a table', () => {
		const ctx = testContext();
		render(EntryInflection, { props: { attrs: { strokes: '5' }, language: 'de' }, context: ctx.context });
		expect(screen.queryByRole('region')).toBeNull();
		expect(document.body.textContent?.trim()).toBe('');
	});
});
