import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/languages/hangul-input.json';
import { addJamo, backJamo, isJamoKey, jamoKeys, typeJamo } from './hangulInput';

// docs/contracts/languages/hangul-input.json (#209, Korean plan K11): the 2-set input of the on-screen keyboard.
describe('docs/contracts/languages/hangul-input.json', () => {
	it.each(fixture.cases.map((c) => [c.keys.join('·'), c.text, c.why, c.keys] as const))(
		'%s → %s (%s)',
		(_name, text, _why, keys) => {
			expect(typeJamo(keys)).toBe(text);
		}
	);
});

describe('addJamo and backJamo', () => {
	it('start a block from nothing and give the whole replacement', () => {
		expect(addJamo(null, 'ㄱ')).toBe('ㄱ');
		expect(addJamo('한', 'ㅏ')).toBe('하나');
		expect(backJamo('ㄱ')).toBe('');
	});
	it('isJamoKey knows the keyboard letters only', () => {
		expect(isJamoKey('ㅎ')).toBe(true);
		expect(isJamoKey('ㅢ')).toBe(true);
		expect(isJamoKey('ㄺ')).toBe(false);
		expect(isJamoKey('-')).toBe(false);
		expect(isJamoKey(' ')).toBe(false);
	});
});

describe('jamoKeys', () => {
	it('writes compound vowels and final clusters as the two keys that type them', () => {
		expect(jamoKeys('ㅇㅘㅇㅛ')).toBe('ㅇㅗㅏㅇㅛ');
		expect(jamoKeys('ㅇㅏㄵㄱㅗ')).toBe('ㅇㅏㄴㅈㄱㅗ');
		expect(jamoKeys('ㅁㅓㄱ 와')).toBe('ㅁㅓㄱ 와');
	});
});
