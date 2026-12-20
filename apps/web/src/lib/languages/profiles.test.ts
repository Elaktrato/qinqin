import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/languages/profiles.json';
import { PROFILES, folds, hasCharacterMap, hasReadings, profileOf, writingSystemsOf } from './profiles';

// docs/contracts/languages/profiles.json: one core definition per language
// (#199); the Go table (server/internal/lang/profile.go) reads the same file.
describe('docs/contracts/languages/profiles.json', () => {
	it('holds exactly the fixture profiles, the fallback last', () => {
		expect(PROFILES).toEqual(fixture.profiles);
	});

	it.each(fixture.resolve)('resolves $code to $profile', ({ code, profile }) => {
		expect(profileOf(code).code).toBe(profile);
	});

	it('zh has tones, strokes and variants; ja kana; es none of them', () => {
		expect(profileOf('zh-TW')).toMatchObject({ script: 'han', tones: true, strokes: true, variants: true });
		expect(profileOf('ja')).toMatchObject({ script: 'han', tones: false, kana: true, segmentation: 'dictionary' });
		expect(profileOf('es')).toMatchObject({ script: 'latin', tones: false, segmentation: 'spaces', readings: [] });
		expect(profileOf('es').cardKinds).not.toContain('tone');
		expect(profileOf('es').practiceModes).not.toContain('characterMap');
	});

	it('names the writing systems of the trainer by language (#204)', () => {
		expect([
			writingSystemsOf('ja-JP'),
			writingSystemsOf('ko'),
			writingSystemsOf('ru'),
			writingSystemsOf('zh'),
			writingSystemsOf('es'),
			writingSystemsOf('')
		]).toEqual([['hiragana', 'katakana'], ['hangul'], ['cyrillic'], ['bopomofo'], [], []]);
	});

	it('hasCharacterMap follows practiceModes, hasReadings follows readings (#199 fix wave)', () => {
		expect([hasCharacterMap('zh-TW'), hasCharacterMap('ja'), hasCharacterMap('es'), hasCharacterMap('ko')]).toEqual(
			[true, true, false, false]
		);
		expect([hasReadings('zh-TW'), hasReadings('ja-JP'), hasReadings('es'), hasReadings('')]).toEqual([
			true,
			true,
			false,
			false
		]);
	});

	it('Russian: stress is its reading, written in the word, so the Display tab stays Han-only (#709)', () => {
		expect(profileOf('ru-RU').readings).toEqual(['stress']);
		expect([hasReadings('ru'), hasReadings('ru-RU')]).toEqual([false, false]);
	});

	it('folding: German umlauts, Russian stress and ё; nothing else (#709)', () => {
		expect([folds('de-AT', 'umlauts'), folds('de', 'yo'), folds('ru', 'stress'), folds('RU_ru', 'yo')]).toEqual([
			true,
			false,
			true,
			true
		]);
		expect([folds('ru', 'umlauts'), folds('es', 'stress'), folds(null, 'yo'), folds(undefined, 'umlauts')]).toEqual(
			[false, false, false, false]
		);
	});
});
