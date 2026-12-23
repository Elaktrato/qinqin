import { describe, expect, it } from 'vitest';
import { memoryStorage } from '#lib/testing/context.ts';
import {
	SCREEN_KEYBOARD_DEFAULTS,
	forgetScreenKeyboard,
	keyboardLayoutOf,
	readScreenKeyboard,
	writeScreenKeyboard
} from './screenKeyboard';

const RUSSIAN = 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя';
const letters = (rows: readonly (readonly string[])[]) => rows.flat().slice().sort().join('');

describe('keyboardLayoutOf', () => {
	it('gives Russian the ЙЦУКЕН rows with ё and ъ: every letter once', () => {
		const layout = keyboardLayoutOf('ru');
		expect(layout).not.toBeNull();
		expect(layout!.standard[0].join('')).toBe('йцукенгшщзхъ');
		expect(layout!.standard[1].join('')).toBe('фывапролджэ');
		expect(layout!.standard.flat()).toContain('ё');
		expect(letters(layout!.standard)).toBe([...RUSSIAN].sort().join(''));
	});

	it('puts the same letters in the phonetic order (ЯВЕРТЫ), on the Latin key that sounds alike', () => {
		const layout = keyboardLayoutOf('ru')!;
		expect(layout.shifted).toBeUndefined();
		expect(layout.compose).toBeUndefined();
		expect(layout.phonetic![0].join('')).toBe('явертыуиопшщ');
		expect(layout.phonetic![1].slice(0, 9).join('')).toBe('асдфгчйкл');
		expect(layout.phonetic![2].slice(0, 7).join('')).toBe('зхцжбнм');
		expect(letters(layout.phonetic!)).toBe([...RUSSIAN].sort().join(''));
	});

	it('gives Korean the 2-set (두벌식) rows that compose, with Shift for the tense consonants and ㅒ ㅖ', () => {
		const layout = keyboardLayoutOf('ko')!;
		expect(layout.compose).toBe('hangul');
		expect(layout.phonetic).toBeUndefined();
		expect(layout.standard.map((row) => row.join(''))).toEqual([
			'ㅂㅈㄷㄱㅅㅛㅕㅑㅐㅔ',
			'ㅁㄴㅇㄹㅎㅗㅓㅏㅣ',
			'ㅋㅌㅊㅍㅠㅜㅡ'
		]);
		expect(layout.shifted!.map((row) => row.join(''))).toEqual([
			'ㅃㅉㄸㄲㅆㅛㅕㅑㅒㅖ',
			'ㅁㄴㅇㄹㅎㅗㅓㅏㅣ',
			'ㅋㅌㅊㅍㅠㅜㅡ'
		]);
	});

	it('follows the profile, not the code: a region subtag counts, a language without a layout has none', () => {
		expect(keyboardLayoutOf('ru-RU')).toBe(keyboardLayoutOf('ru'));
		expect(keyboardLayoutOf('ja')).toBeNull();
		expect(keyboardLayoutOf('de')).toBeNull();
		expect(keyboardLayoutOf('')).toBeNull();
		expect(keyboardLayoutOf(undefined)).toBeNull();
	});
});

describe('the keyboard setting of a workspace on this device', () => {
	it('is off and in the standard order until it is set', () => {
		expect(readScreenKeyboard(memoryStorage(), 3)).toEqual(SCREEN_KEYBOARD_DEFAULTS);
		expect(SCREEN_KEYBOARD_DEFAULTS).toEqual({ on: false, order: 'standard' });
		expect(readScreenKeyboard(null, 3)).toEqual(SCREEN_KEYBOARD_DEFAULTS);
	});

	it('is kept per workspace', () => {
		const storage = memoryStorage();
		writeScreenKeyboard(storage, 3, { on: true, order: 'phonetic' });
		expect(readScreenKeyboard(storage, 3)).toEqual({ on: true, order: 'phonetic' });
		expect(readScreenKeyboard(storage, 4)).toEqual(SCREEN_KEYBOARD_DEFAULTS);
	});

	it('stores the default as nothing, and forgets a deleted workspace', () => {
		const storage = memoryStorage();
		writeScreenKeyboard(storage, 3, { on: true, order: 'standard' });
		expect(storage.length).toBe(1);
		writeScreenKeyboard(storage, 3, SCREEN_KEYBOARD_DEFAULTS);
		expect(storage.length).toBe(0);
		writeScreenKeyboard(storage, 3, { on: false, order: 'phonetic' });
		forgetScreenKeyboard(storage, 3);
		expect(storage.length).toBe(0);
	});

	it('reads anything it did not write as the default, member by member', () => {
		const storage = memoryStorage();
		storage.setItem('qinqin.screenKeyboard.3', '{"on":"yes","order":"dvorak"}');
		expect(readScreenKeyboard(storage, 3)).toEqual(SCREEN_KEYBOARD_DEFAULTS);
		storage.setItem('qinqin.screenKeyboard.3', 'not json');
		expect(readScreenKeyboard(storage, 3)).toEqual(SCREEN_KEYBOARD_DEFAULTS);
		storage.setItem('qinqin.screenKeyboard.3', '{"on":true}');
		expect(readScreenKeyboard(storage, 3)).toEqual({ on: true, order: 'standard' });
	});

	it('survives storage that throws (a private window): the default, and the write is dropped', () => {
		const broken = {
			getItem: () => {
				throw new Error('denied');
			},
			setItem: () => {
				throw new Error('denied');
			},
			removeItem: () => {
				throw new Error('denied');
			}
		} as unknown as Storage;
		expect(readScreenKeyboard(broken, 3)).toEqual(SCREEN_KEYBOARD_DEFAULTS);
		expect(() => writeScreenKeyboard(broken, 3, { on: true, order: 'standard' })).not.toThrow();
		expect(() => forgetScreenKeyboard(broken, 3)).not.toThrow();
	});
});
