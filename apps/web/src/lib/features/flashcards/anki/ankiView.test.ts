import { describe, expect, it } from 'vitest';
import { ankiDeckOptions, mappingOptions, sampleWord } from './ankiView';

describe('the Anki import view helpers', () => {
	it('offers every field by its position', () => {
		expect(mappingOptions(['Front', 'Back'])).toEqual({
			written: [
				{ value: '0', label: 'Front' },
				{ value: '1', label: 'Back' }
			]
		});
	});

	it('names an unnamed field by its number', () => {
		expect(mappingOptions(['', 'B']).written[0]).toEqual({ value: '0', label: 'Field 1' });
	});

	it('shows the mapped field of the first sample, a cloze type its c1 text', () => {
		const nt = {
			cloze: false,
			samples: [
				['学习', 'xuéxí'],
				['水', 'shuǐ']
			]
		};
		expect(sampleWord(nt, { written: 0, reading: 1 })).toBe('学习');
		expect(sampleWord(nt, { written: 1, reading: -1 })).toBe('xuéxí');
		expect(sampleWord({ cloze: true, samples: [['我{{c1::学习::study}}中文']] }, { written: 0, reading: -1 })).toBe(
			'学习'
		);
		expect(sampleWord({ cloze: false, samples: [] }, { written: 0, reading: -1 })).toBe('');
		expect(sampleWord({ cloze: false, samples: [['x'.repeat(50)]] }, { written: 0, reading: -1 })).toBe(
			'x'.repeat(40) + '…'
		);
	});

	it('lists Anki decks first, then General and the learner decks', () => {
		expect(ankiDeckOptions([{ id: 'd1', name: 'HSK' }])).toEqual([
			{ value: 'anki', label: 'Decks as in Anki' },
			{ value: 'general', label: 'General' },
			{ value: 'd1', label: 'HSK' }
		]);
	});
});
