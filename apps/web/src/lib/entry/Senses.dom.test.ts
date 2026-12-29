import { updateWorkspaces, testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, beforeEach } from 'vitest';
import type { SenseGroup, SenseView } from '#lib/api/types.ts';
import Senses from './Senses.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

function sense(dictionaryId: number, name: string, gloss: string): SenseView {
	return { dictionaryId, dictionaryName: name, packId: name, license: '', attribution: '', gloss };
}

function hide(ids: unknown): void {
	const ws = { id: 1, language: 'zh', name: '', settings: { hiddenDictionaries: ids }, updatedAt: 't' };
	ctx.session.workspaces.set({ list: [ws], current: ws });
}

afterEach(() => {
	cleanup();
	ctx.session.workspaces.set({ list: [], current: null });
});

describe('Senses with hidden dictionaries', () => {
	const senses = [sense(1, 'CEDICT', 'hello'), sense(2, 'Unihan', 'greeting')];

	it('collapses hidden senses behind a button that reveals them', async () => {
		hide([2]);
		render(Senses, { props: { senses }, context: ctx.context });
		expect(screen.queryByText('greeting')).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Show 1 from hidden dictionaries' }));
		expect(screen.getByText('greeting')).toBeTruthy();
	});

	it('never renders an empty entry when every dictionary is hidden', () => {
		hide([1, 2]);
		render(Senses, { props: { senses }, context: ctx.context });
		expect(screen.getByText('hello')).toBeTruthy();
		expect(screen.getByText('Shown although its dictionaries are hidden in this workspace')).toBeTruthy();
	});

	it('ignores stale ids', () => {
		hide([99, 'x']);
		render(Senses, { props: { senses }, context: ctx.context });
		expect(screen.getByText('greeting')).toBeTruthy();
		expect(screen.queryByRole('button')).toBeNull();
	});

	it('keeps keyboard focus in the section after revealing', async () => {
		hide([2]);
		render(Senses, { props: { senses }, context: ctx.context });
		await fireEvent.click(screen.getByRole('button', { name: 'Show 1 from hidden dictionaries' }));
		await waitFor(() =>
			expect(document.activeElement).toBe(screen.getByRole('heading', { name: 'Meanings · CEDICT' }))
		);
	});

	it('does not leak the revealed state to another entry when keyed', async () => {
		hide([2]);
		const view = render(Senses, { props: { senses }, context: ctx.context });
		await fireEvent.click(screen.getByRole('button', { name: 'Show 1 from hidden dictionaries' }));
		view.unmount();
		render(Senses, { props: { senses }, context: ctx.context });
		expect(screen.getByRole('button', { name: 'Show 1 from hidden dictionaries' })).toBeTruthy();
	});
});

describe('Senses licence', () => {
	it('links a recognised licence to its text', () => {
		render(Senses, {
			props: { senses: [{ ...sense(1, 'CEDICT', 'hello'), license: 'CC BY-SA 4.0' }] },
			context: ctx.context
		});
		const link = screen.getByRole('link', { name: 'CC BY-SA 4.0' });
		expect(link.getAttribute('href')).toBe('https://creativecommons.org/licenses/by-sa/4.0/');
		expect(link.getAttribute('rel')).toContain('noopener');
	});

	it('keeps an unrecognised licence as plain text', () => {
		render(Senses, {
			props: { senses: [{ ...sense(1, 'Test', 'hello'), license: 'Unicode License v3 (fixture)' }] },
			context: ctx.context
		});
		expect(screen.getByText('Unicode License v3 (fixture)')).toBeTruthy();
		expect(screen.queryByRole('link')).toBeNull();
	});
});

describe('Senses as Meanings (#104)', () => {
	const senses = [
		sense(1, 'CEDICT', 'diligent; industrious'),
		sense(1, 'CEDICT', 'diligence'),
		sense(2, 'Unihan', 'hard work')
	];
	const groups: SenseGroup[] = [
		{
			dictionaryId: 1,
			dictionaryName: 'CEDICT',
			packId: 'cedict',
			license: 'CC BY-SA 4.0',
			attribution: 'MDBG',
			pos: ['adj'],
			tags: [],
			glosses: ['diligent; industrious', 'diligence'],
			xrefs: []
		},
		{
			dictionaryId: 2,
			dictionaryName: 'Unihan',
			packId: 'unihan',
			license: '',
			attribution: '',
			pos: ['n'],
			tags: [],
			glosses: ['hard work'],
			xrefs: []
		}
	];

	it('renders one Meanings · dictionary heading per dictionary, not "Senses"', () => {
		render(Senses, { props: { senses, senseGroups: groups }, context: ctx.context });
		expect(screen.getByRole('heading', { name: 'Meanings · CEDICT' })).toBeTruthy();
		expect(screen.getByRole('heading', { name: 'Meanings · Unihan' })).toBeTruthy();
		expect(screen.queryByRole('heading', { name: 'Senses' })).toBeNull();
	});

	it('keeps the numbered glosses and shows the part of speech muted', () => {
		const { container } = render(Senses, { props: { senses, senseGroups: groups }, context: ctx.context });
		const first = container.querySelector('ol')!;
		expect(first.tagName).toBe('OL');
		expect(first.querySelectorAll('li')).toHaveLength(2);
		expect(first.querySelector('li .pos')?.textContent).toBe('adj');
		expect(container.textContent).toContain('diligence');
	});

	it('has no uppercase section label', async () => {
		const source = (await import('./Senses.svelte?raw')).default as string;
		expect(source).not.toMatch(/text-transform:\s*uppercase/);
	});
});

describe('Senses in the person dictionary order (#361, set by #397)', () => {
	it('orders the dictionary groups by the workspace dictionaryOrder; unnamed ones follow', () => {
		const ws = { id: 1, language: 'zh', name: '', settings: { dictionaryOrder: [3, 1] }, updatedAt: 't' };
		ctx.session.workspaces.set({ list: [ws], current: ws });
		render(Senses, {
			props: { senses: [sense(1, 'CEDICT', 'a'), sense(2, 'Unihan', 'b'), sense(3, 'Mine', 'c')] },
			context: ctx.context
		});
		expect(screen.getAllByRole('heading').map((h) => h.textContent)).toEqual([
			'Meanings · Mine',
			'Meanings · CEDICT',
			'Meanings · Unihan'
		]);
	});

	it('shows the person’s own name for a dictionary (#397); another workspace keeps the pack’s name', () => {
		const ws = {
			id: 1,
			language: 'zh',
			name: '',
			settings: { dictionaryNames: { '1': 'Everyday' } },
			updatedAt: 't'
		};
		ctx.session.workspaces.set({ list: [ws], current: ws });
		render(Senses, { props: { senses: [sense(1, 'CEDICT', 'a'), sense(2, 'Unihan', 'b')] }, context: ctx.context });
		expect(screen.getAllByRole('heading').map((h) => h.textContent)).toEqual([
			'Meanings · Everyday',
			'Meanings · Unihan'
		]);
	});
});

describe("Senses: a gloss's lang", () => {
	it("is the sense's own glossLanguage, without the installed list; none when nothing names it", () => {
		const senses = [
			{ ...sense(1, 'JMdict', 'school'), glossLanguage: 'en' },
			{ ...sense(2, 'JMdict es', 'escuela'), glossLanguage: 'es' },
			sense(3, 'Older answer', 'gakkou')
		];
		render(Senses, { props: { senses }, context: ctx.context });
		expect(screen.getByText('school').closest('li')?.getAttribute('lang')).toBe('en');
		expect(screen.getByText('escuela').closest('li')?.getAttribute('lang')).toBe('es');
		expect(screen.getByText('gakkou').closest('li')?.hasAttribute('lang')).toBe(false);
	});
});

describe('Senses of a word without a meaning (#710)', () => {
	const wordOnly: SenseGroup = {
		dictionaryId: 7,
		dictionaryName: 'Russian words (OpenRussian)',
		packId: 'ru-words',
		license: '',
		attribution: '',
		pos: ['noun'],
		tags: ['reading:замо́к'],
		glosses: [],
		xrefs: []
	};

	it('says that the word has no meaning yet, never an empty section', () => {
		render(Senses, { props: { senses: [], senseGroups: [wordOnly] }, context: ctx.context });
		expect(screen.getByText('No meaning in English yet.')).toBeTruthy();
		expect(screen.queryByRole('heading')).toBeNull();
	});

	it("names the workspace's meaning language: the first of its dictionaries of the word's language (#721)", () => {
		// A Russian workspace whose meanings are German (Setup's meaning choice wrote the order), in an English interface.
		const ws = {
			id: 9,
			language: 'ru',
			name: '',
			settings: { dictionaryOrder: [8, 7] },
			updatedAt: 't'
		};
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
		ctx.session.dictionaries.set([
			{ id: 7, language: 'ru' },
			{ id: 8, language: 'ru', glossLanguage: 'de' },
			{ id: 3, language: 'ja', glossLanguage: 'es' }
		]);
		render(Senses, { props: { senses: [], senseGroups: [wordOnly], language: 'ru' }, context: ctx.context });
		expect(screen.getByText('No meaning in German yet.')).toBeTruthy();
	});

	it('shows nothing for an entry without senses, as before', () => {
		const { container } = render(Senses, { props: { senses: [], senseGroups: [] }, context: ctx.context });
		expect(container.textContent?.trim()).toBe('');
	});

	it('shows the meanings of another pack and no note', () => {
		const de: SenseGroup = {
			...wordOnly,
			dictionaryId: 8,
			dictionaryName: 'OpenRussian Russian–German',
			pos: [],
			glosses: ['Schloss']
		};
		render(Senses, {
			props: { senses: [sense(8, 'OpenRussian Russian–German', 'Schloss')], senseGroups: [wordOnly, de] },
			context: ctx.context
		});
		expect(screen.getByText('Schloss')).toBeTruthy();
		expect(screen.queryByText(/No meaning/)).toBeNull();
	});
});

describe('Senses of Brazil (#745)', () => {
	it('labels a sense whose leading note names Brazil, and keeps its other labels', () => {
		const senses = [
			sense(1, 'Wiktionary', '(Portugal) girl; young woman'),
			sense(1, 'Wiktionary', '(Brazil, derogatory) prostitute')
		];
		const { container } = render(Senses, { props: { senses }, context: ctx.context });
		const items = [...container.querySelectorAll('li')];
		const chips = (li: Element) => [...li.querySelectorAll('.mark')].map((m) => m.textContent?.trim());
		expect(chips(items[0])).toEqual([]);
		expect(items[0].textContent?.trim()).toBe('(Portugal) girl; young woman');
		// The derogatory mark keeps its own chip (#789), and the note keeps its other label.
		expect(chips(items[1])).toEqual(['derogatory', 'Brazil']);
		expect(items[1].textContent?.trim()).toMatch(/Brazil\s*\(derogatory\) prostitute$/);
		expect(items[1].textContent).not.toContain('Brazil,');
	});
});

describe('Senses of a dialect (#1041)', () => {
	it('labels a JMdict sense tagged with a dialect', () => {
		const group = (tags: string[], gloss: string): SenseGroup => ({
			dictionaryId: 3,
			dictionaryName: 'JMdict',
			packId: 'jmdict',
			license: '',
			attribution: '',
			pos: ['conj'],
			tags,
			glosses: [gloss],
			xrefs: []
		});
		const senseGroups = [group([], 'to fix'), group(['dial:ksb'], 'to put away')];
		const senses = [sense(3, 'JMdict', 'to fix'), sense(3, 'JMdict', 'to put away')];
		const { container } = render(Senses, { props: { senses, senseGroups }, context: ctx.context });
		const items = [...container.querySelectorAll('li')];
		const chips = (li: Element) => [...li.querySelectorAll('.mark')].map((m) => m.textContent?.trim());
		expect(chips(items[0])).toEqual([]);
		expect(chips(items[1])).toEqual(['Kansai dialect']);
	});
});
