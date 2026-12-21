// The glosses of a card's answer (#503): every dictionary open, in the order given, under its name; only vulgar,
// derogatory and slur meanings behind "Show n more meanings", which names the strongest (#789); structured content
// rendered like the popup's.
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import CardGlosses from './CardGlosses.svelte';
import type { VocabGlossGroup } from './cardView';

afterEach(cleanup);

const plain = (text: string) => ({ text, mark: null });

describe('CardGlosses (#503)', () => {
	it('shows every dictionary open, in order, each under its name, with no fold', () => {
		const glosses: VocabGlossGroup[] = [
			{ dictionaryName: '大辞林', glosses: [plain('心がひかれること。')] },
			{ dictionaryName: 'JMdict', glosses: [plain('liked'), plain('well-liked')] },
			{ dictionaryName: 'Short meanings', glosses: [plain('likeable')] }
		];
		const { container } = render(CardGlosses, { glosses, folded: [] });
		const groups = [...container.querySelectorAll('article.dictionary')].map((a) => [
			[...a.querySelectorAll('li')].map((li) => li.textContent),
			a.querySelector('.fa-source')?.textContent
		]);
		expect(groups).toEqual([
			[['心がひかれること。'], '大辞林'],
			[['liked', 'well-liked'], 'JMdict'],
			[['likeable'], 'Short meanings']
		]);
		expect(screen.queryByRole('button')).toBeNull();
	});

	it('keeps the fold for sensitive meanings only', async () => {
		render(CardGlosses, {
			glosses: [{ dictionaryName: 'CC-CEDICT', glosses: [plain('fowl')] }],
			folded: [{ dictionaryName: 'CC-CEDICT', glosses: [{ text: '(slang) prostitute', mark: 'vulg' }] }]
		});
		expect(screen.queryByText('(slang) prostitute')).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Show 1 more meaning · vulgar' }));
		expect(screen.getByText('(slang) prostitute')).toBeTruthy();
	});

	it('the fold says what it hides: the strongest mark of the folded meanings (#789)', () => {
		render(CardGlosses, {
			glosses: [{ dictionaryName: 'Wiktionary', glosses: [plain('to finish, to end')] }],
			folded: [
				{
					dictionaryName: 'Wiktionary',
					glosses: [
						{ text: '(derogatory) loser', mark: 'derog' },
						{ text: '(vulgar, slang) to come, to cum', mark: 'vulg' }
					]
				}
			]
		});
		expect(screen.getByRole('button', { name: 'Show 2 more meanings · vulgar' })).toBeTruthy();
	});

	it('renders a gloss with structured content like the popup', () => {
		const { container } = render(CardGlosses, {
			glosses: [
				{
					dictionaryName: '大辞林',
					glosses: [
						{
							text: '好きな人',
							mark: null,
							rich: [{ tag: 'span', style: ['bold'], content: ['好き'] }, 'な人']
						}
					]
				}
			],
			folded: []
		});
		const li = container.querySelector('li')!;
		expect(li.textContent).toBe('好きな人');
		expect(li.querySelector('.rich .rich-bold')?.textContent).toBe('好き');
	});
});
