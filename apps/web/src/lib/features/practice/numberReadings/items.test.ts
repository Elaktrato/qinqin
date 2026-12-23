import { describe, expect, it } from 'vitest';
import { numberChoices, numberItems, numberReading } from './items';

describe('number items', () => {
	it('reads native and Sino-Korean counters and the months', () => {
		expect(numberReading({ counter: '개', system: 'native' }, 3)).toBe('세 개');
		expect(numberReading({ counter: '살', system: 'native' }, 20)).toBe('스무 살');
		expect(numberReading({ counter: '층', system: 'sino' }, 3)).toBe('삼 층');
		expect(numberReading({ counter: '월', system: 'sino' }, 6)).toBe('유월');
	});

	it('offers the other system, the whole native form and the unsaid month', () => {
		expect(numberChoices({ counter: '개', system: 'native' }, 3)).toEqual(['세 개', '삼 개', '셋 개']);
		expect(numberChoices({ counter: '개', system: 'native' }, 5)).toEqual(['다섯 개', '오 개']);
		expect(numberChoices({ counter: '층', system: 'sino' }, 2)).toEqual(['이 층', '두 층', '둘 층']);
		expect(numberChoices({ counter: '월', system: 'sino' }, 10)).toEqual(['시월', '열 월', '십월']);
		expect(numberChoices({ counter: '월', system: 'sino' }, 3)).toEqual(['삼월', '세 월', '셋 월']);
	});

	it('offers no Sino-Korean reading for a native count from 20 up, except for ages', () => {
		expect(numberChoices({ counter: '개', system: 'native' }, 19)).toEqual(['열아홉 개', '십구 개']);
		expect(numberChoices({ counter: '개', system: 'native' }, 20)).toEqual(['스무 개', '스물 개']);
		expect(numberChoices({ counter: '명', system: 'native' }, 24)).toEqual(['스물네 명', '스물넷 명']);
		expect(numberChoices({ counter: '살', system: 'native' }, 20)).toEqual(['스무 살', '이십 살', '스물 살']);
	});

	it('asks a count of months only from 6 up (세 개월 is heard in speech)', () => {
		expect(numberChoices({ counter: '개월', system: 'sino' }, 3)).toEqual(['삼 개월']);
		expect(
			numberItems({ counters: [{ counter: '개월', system: 'sino', context: '', numbers: [3, 6] }] }).map(
				(i) => i.key
			)
		).toEqual(['개월:6']);
		expect(numberChoices({ counter: '개월', system: 'sino' }, 6)).toEqual(['육 개월', '여섯 개월']);
		expect(numberChoices({ counter: '개월', system: 'sino' }, 24)).toEqual([
			'이십사 개월',
			'스물네 개월',
			'스물넷 개월'
		]);
	});

	it('builds items in passes, with the context word and a stable order', () => {
		const data = {
			counters: [
				{ counter: '개', system: 'native' as const, context: '사과', numbers: [1, 2] },
				{ counter: '층', system: 'sino' as const, context: '', numbers: [3] }
			]
		};
		const items = numberItems(data);
		expect(items.map((i) => i.key)).toEqual(['개:1', '층:3', '개:2']);
		expect(items[0].data).toMatchObject({ shown: '사과 1개', answer: '한 개' });
		expect(items[1].data).toMatchObject({ shown: '3층', answer: '삼 층' });
		expect([...items[0].data!.choices].sort()).toEqual(['일 개', '하나 개', '한 개'].sort());
		expect(numberItems(data)[0].data!.choices).toEqual(items[0].data!.choices);
	});
});
