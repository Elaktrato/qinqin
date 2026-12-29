import { describe, expect, it } from 'vitest';

import {
	cardStarterReviews,
	isNormalStage,
	stageNote,
	readStarterSettings,
	starterForcedHints,
	starterFront,
	starterPatch,
	starterProfile,
	starterSetDeckId,
	withArticle,
	withGermanArticle,
	usuallyKanaOf
} from './starter';
import type { ReviewEvent } from '#lib/studycore/types.ts';

function review(cardId: string, grade: number, ts: string): ReviewEvent {
	return {
		id: `${cardId}-${ts}`,
		workspaceId: 1,
		device: 'd',
		ts,
		type: 'review',
		payload: { cardId, mode: 'vocab', grade: grade as 1 }
	};
}

describe('cardStarterReviews', () => {
	it('keeps only the card own reviews, as {at, grade}', () => {
		const events = [
			review('a', 3, '2026-03-01T09:00:00Z'),
			review('b', 1, '2026-03-01T09:00:00Z'),
			review('a', 2, '2026-03-02T09:00:00Z')
		];
		expect(cardStarterReviews('a', events)).toEqual([
			{ at: '2026-03-01T09:00:00Z', grade: 3 },
			{ at: '2026-03-02T09:00:00Z', grade: 2 }
		]);
	});
});

describe('starterProfile', () => {
	it('knows the languages with stages', () => {
		expect(starterProfile('ja')).toBe('ja');
		expect(starterProfile('zh')).toBe('zh');
		expect(starterProfile('zh-hant')).toBe('zh');
		expect(starterProfile('ru')).toBe('ru');
		expect(starterProfile('pt')).toBe('pt');
		expect(starterProfile('pt-PT')).toBe('pt');
		expect(starterProfile('ko')).toBe('ko');
		expect(starterProfile('ko-KR')).toBe('ko');
		expect(starterProfile('de')).toBe('de');
		expect(starterProfile('es')).toBe('es');
		expect(starterProfile('es-ES')).toBe('es');
		expect(starterProfile('it')).toBe('it');
		expect(starterProfile('fr')).toBe('fr');
		expect(starterProfile('fr-FR')).toBe('fr');
		expect(starterProfile('nl')).toBeNull();
	});
});

describe('usuallyKanaOf', () => {
	it('reads the uk tag of the first sense', () => {
		expect(usuallyKanaOf({ senseGroups: [{ tags: ['uk'] }, { tags: [] }] })).toBe(true);
		expect(usuallyKanaOf({ senseGroups: [{ tags: [] }, { tags: ['uk'] }] })).toBe(false);
		expect(usuallyKanaOf({})).toBe(false);
	});
});

describe('starter settings', () => {
	it('defaults to off, base set only', () => {
		expect(readStarterSettings(undefined)).toEqual({ enabled: false, scope: 'base' });
		expect(readStarterSettings({ starter: 'yes' })).toEqual({ enabled: false, scope: 'base' });
	});
	it('reads valid members and ignores the rest', () => {
		expect(readStarterSettings({ starter: { enabled: true, scope: 'all' } })).toEqual({
			enabled: true,
			scope: 'all'
		});
		expect(readStarterSettings({ starter: { enabled: 'x', scope: 'everything' } })).toEqual({
			enabled: false,
			scope: 'base'
		});
	});
	it('patches one member', () => {
		expect(starterPatch({ enabled: true })).toEqual({ starter: { enabled: true } });
		expect(starterPatch({ scope: 'all' })).toEqual({ starter: { scope: 'all' } });
	});
});

describe('starterForcedHints', () => {
	it('is the stage row forced member', () => {
		expect(starterForcedHints('ja', 4, { usuallyKana: false })).toEqual({ picture: 'hint', reading: 'never' });
		expect(starterForcedHints('ja', 6, { usuallyKana: false })).toEqual({});
	});
});

describe('starterFront', () => {
	const entry = {
		language: 'ja',
		written: '林檎',
		readings: [
			{ type: 'kana', value: 'りんご' },
			{ type: 'romaji', value: 'ringo' }
		]
	};
	it('stage 1 shows the romaji only', () => {
		expect(starterFront('ja', 1, { usuallyKana: false }, entry)).toEqual({
			main: 'ringo',
			mainLang: 'ja-Latn',
			annotation: null,
			annotationLang: null,
			placement: null
		});
	});
	it('stage 2 shows kana with romaji', () => {
		expect(starterFront('ja', 2, { usuallyKana: false }, entry)).toMatchObject({
			main: 'りんご',
			annotation: 'ringo'
		});
	});
	it('stage 5 shows the word with kana above', () => {
		expect(starterFront('ja', 5, { usuallyKana: false }, entry)).toMatchObject({
			main: '林檎',
			annotation: 'りんご',
			placement: 'above'
		});
	});
	it('stage 2 puts the romaji below the kana', () => {
		expect(starterFront('ja', 2, { usuallyKana: false }, entry)).toMatchObject({ placement: 'below' });
	});
	it('drops an annotation equal to the main text (a loanword at stage 5)', () => {
		const coffee = { language: 'ja', written: 'コーヒー', readings: [{ type: 'kana', value: 'コーヒー' }] };
		expect(starterFront('ja', 5, { usuallyKana: false }, coffee)).toMatchObject({
			main: 'コーヒー',
			annotation: null,
			placement: null
		});
	});
	it('a usually-kana word at its normal card shows its kana', () => {
		expect(starterFront('ja', 4, { usuallyKana: true }, entry)).toMatchObject({ main: 'りんご', annotation: null });
	});
	it('a loanword keeps its katakana', () => {
		const coffee = {
			language: 'ja',
			written: 'コーヒー',
			readings: [
				{ type: 'kana', value: 'コーヒー' },
				{ type: 'romaji', value: 'kōhī' }
			]
		};
		expect(starterFront('ja', 3, { usuallyKana: false }, coffee)).toMatchObject({ main: 'コーヒー' });
	});
	it('the normal card has no front of its own', () => {
		expect(starterFront('ja', 6, { usuallyKana: false }, entry)).toBeNull();
	});
	it('a word without a needed reading falls back to the written form', () => {
		const bare = { language: 'ja', written: '林檎', readings: [] };
		expect(starterFront('ja', 1, { usuallyKana: false }, bare)).toMatchObject({ main: '林檎' });
	});
	it('Chinese stage 1 shows pinyin, stage 2 hanzi with pinyin', () => {
		const zh = { language: 'zh', written: '苹果', readings: [{ type: 'pinyin', value: 'píngguǒ' }] };
		expect(starterFront('zh', 1, { usuallyKana: false }, zh)).toMatchObject({
			main: 'píngguǒ',
			mainLang: 'zh-Latn-pinyin'
		});
		expect(starterFront('zh', 2, { usuallyKana: false }, zh)).toMatchObject({
			main: '苹果',
			annotation: 'píngguǒ',
			annotationLang: 'zh-Latn-pinyin'
		});
	});
	it('Chinese shows the characters on the answer only while the front is pinyin alone', () => {
		const zh = { language: 'zh', written: '茶', readings: [{ type: 'pinyin', value: 'chá' }] };
		const plain = { usuallyKana: false };
		expect([1, 2, 3, 4].map((s) => starterFront('zh', s, plain, zh)?.writtenOnAnswer)).toEqual([
			true,
			undefined,
			undefined,
			undefined
		]);
		// Japanese keeps its own order (kana before kanji): no characters on the answer before stage 5.
		const ja = { language: 'ja', written: '林檎', readings: [{ type: 'kana', value: 'りんご' }] };
		expect(starterFront('ja', 1, plain, ja)?.writtenOnAnswer).toBeUndefined();
	});
});

describe('Russian Starter fronts (#724)', () => {
	const ru = { language: 'ru', written: 'кошка', readings: [{ type: 'stress', value: 'ко́шка' }] };
	const word = { usuallyKana: false };
	it('stages 1 and 2 show the stressed word, no romanisation and nothing above or below it', () => {
		for (const stage of [1, 2]) {
			expect(starterFront('ru', stage, word, ru)).toEqual({
				main: 'ко́шка',
				mainLang: 'ru',
				annotation: null,
				annotationLang: null,
				placement: null
			});
		}
	});
	it('a word without a stress reading shows its written form', () => {
		expect(starterFront('ru', 1, word, { language: 'ru', written: 'дом', readings: [] })).toMatchObject({
			main: 'дом'
		});
	});
	it('the third stage is the normal card', () => {
		expect(starterFront('ru', 3, word, ru)).toBeNull();
		expect(isNormalStage('ru', 3, word)).toBe(true);
	});
	it('the picture is on the front, then a hint', () => {
		expect(starterForcedHints('ru', 1, word)).toEqual({ picture: 'always', reading: 'never' });
		expect(starterForcedHints('ru', 2, word)).toEqual({ picture: 'hint', reading: 'never' });
		expect(starterForcedHints('ru', 3, word)).toEqual({});
	});
	it('names what a Russian stage changes', () => {
		expect([1, 2, 3].map((s) => stageNote('ru', s, word))).toEqual([null, 'pictureHint', 'normal']);
	});
	it('the Starter deck of a Russian workspace', () => {
		expect(starterSetDeckId('ru')).toBe('d-starter-ru');
	});
});

describe('stageNote', () => {
	const plain = { usuallyKana: false };
	it('names what a Japanese stage adds', () => {
		expect([1, 2, 3, 4, 5, 6].map((s) => stageNote('ja', s, plain))).toEqual([
			null,
			'kana',
			'noRomaji',
			'pictureHint',
			'kanji',
			'normal'
		]);
	});
	it('says katakana for a loanword', () => {
		expect(stageNote('ja', 2, plain, { katakana: true })).toBe('katakana');
	});
	it('names what a Chinese stage adds', () => {
		expect([1, 2, 3, 4, 5].map((s) => stageNote('zh', s, plain))).toEqual([
			null,
			'hanzi',
			'pictureHint',
			'noPinyin',
			'normal'
		]);
	});
	it('a usually-kana word reaches its normal card at stage 4', () => {
		expect(stageNote('ja', 4, { usuallyKana: true })).toBe('normal');
	});
});

describe('Starter mode and hidden romanisation (#284)', () => {
	const ja = {
		language: 'ja',
		written: '林檎',
		readings: [
			{ type: 'kana', value: 'りんご' },
			{ type: 'romaji', value: 'ringo' }
		]
	};
	const zh = {
		language: 'zh',
		written: '苹果',
		readings: [
			{ type: 'pinyin', value: 'píngguǒ' },
			{ type: 'bopomofo', value: 'ㄆㄧㄥˊ ㄍㄨㄛˇ' }
		]
	};
	const noRomaji = (type: string) => type !== 'romaji';
	const noPinyin = (type: string) => type !== 'pinyin';
	const neither = (type: string) => type !== 'pinyin' && type !== 'bopomofo';
	const word = { usuallyKana: false };

	it('Japanese with romaji hidden starts at the kana, with no romaji under it', () => {
		expect(starterFront('ja', 1, word, ja, { shows: noRomaji })).toMatchObject({
			main: 'りんご',
			annotation: null,
			placement: null
		});
		expect(starterFront('ja', 2, word, ja, { shows: noRomaji })).toMatchObject({
			main: 'りんご',
			annotation: null
		});
		expect(starterFront('ja', 5, word, ja, { shows: noRomaji })).toMatchObject({
			main: '林檎',
			annotation: 'りんご'
		});
	});

	it('Chinese with pinyin and bopomofo hidden: no pinyin stage, the characters from the start', () => {
		expect(starterFront('zh', 1, word, zh, { shows: neither })).toMatchObject({ main: '苹果', annotation: null });
		expect(starterFront('zh', 2, word, zh, { shows: neither })).toMatchObject({ main: '苹果', annotation: null });
	});

	it('Chinese with only pinyin hidden: bopomofo stands in for it', () => {
		expect(starterFront('zh', 1, word, zh, { shows: noPinyin })).toMatchObject({ main: 'ㄆㄧㄥˊ ㄍㄨㄛˇ' });
		expect(starterFront('zh', 2, word, zh, { shows: noPinyin })).toMatchObject({
			main: '苹果',
			annotation: 'ㄆㄧㄥˊ ㄍㄨㄛˇ',
			placement: 'above'
		});
	});

	it('no "now in kana" or "the romaji are gone" note with romaji hidden', () => {
		expect(stageNote('ja', 2, word, { shows: noRomaji })).toBeNull();
		expect(stageNote('ja', 3, word, { shows: noRomaji })).toBeNull();
		expect(stageNote('ja', 4, word, { shows: noRomaji })).toBe('pictureHint');
	});

	it('no "now with the hanzi" or "the pinyin are gone" note when no reading stands in', () => {
		expect(stageNote('zh', 2, word, { shows: neither })).toBeNull();
		expect(stageNote('zh', 4, word, { shows: neither })).toBeNull();
		expect(stageNote('zh', 3, word, { shows: neither })).toBe('pictureHint');
		expect(stageNote('zh', 2, word, { shows: noPinyin })).toBe('hanzi');
	});
});

describe('Malay Starter fronts (#210)', () => {
	const kucing = { language: 'ms', written: 'kucing', readings: [{ type: 'ipa', value: '/ˈkut͡ʃiŋ/' }] };
	const word = { usuallyKana: false };
	it('stages 1 and 2 show the word as it is written, never the IPA', () => {
		expect(starterProfile('ms-MY')).toBe('ms');
		for (const stage of [1, 2]) {
			expect(starterFront('ms', stage, word, kucing)?.main).toBe('kucing');
		}
	});
	it('the third stage is the normal card, the picture on the front, then a hint', () => {
		expect(starterFront('ms', 3, word, kucing)).toBeNull();
		expect(starterForcedHints('ms', 1, word)).toEqual({ picture: 'always', reading: 'never' });
		expect(starterForcedHints('ms', 2, word)).toEqual({ picture: 'hint', reading: 'never' });
		expect([1, 2, 3].map((s) => stageNote('ms', s, word))).toEqual([null, 'pictureHint', 'normal']);
	});
});

describe('Lithuanian Starter fronts (#206)', () => {
	const vaikas = { language: 'lt', written: 'vaikas', readings: [{ type: 'stress', value: 'vaĩkas' }] };
	const plain = { language: 'lt', written: 'ledai', readings: [] };
	const word = { usuallyKana: false };
	it('stages 1 and 2 show the word with its accent marks, or as written without them', () => {
		expect(starterProfile('lt-LT')).toBe('lt');
		for (const stage of [1, 2]) {
			expect(starterFront('lt', stage, word, vaikas)?.main).toBe('vaĩkas');
			expect(starterFront('lt', stage, word, plain)?.main).toBe('ledai');
		}
	});
	it('the third stage is the normal card, the picture on the front, then a hint', () => {
		expect(starterFront('lt', 3, word, vaikas)).toBeNull();
		expect(starterForcedHints('lt', 1, word)).toEqual({ picture: 'always', reading: 'never' });
		expect(starterForcedHints('lt', 2, word)).toEqual({ picture: 'hint', reading: 'never' });
		expect([1, 2, 3].map((s) => stageNote('lt', s, word))).toEqual([null, 'pictureHint', 'normal']);
	});
});

describe('German Starter fronts', () => {
	const noun = (written: string, line: string) => ({
		language: 'de',
		written,
		readings: [
			{ type: 'article', value: line },
			{ type: 'ipa', value: '/x/' }
		]
	});
	const word = { usuallyKana: false };
	it('stages 1 and 2 show a noun with the first article of its article line, any other word as written', () => {
		expect(starterProfile('de-AT')).toBe('de');
		for (const stage of [1, 2]) {
			expect(starterFront('de', stage, word, noun('Katze', 'die Katze, die Katzen'))?.main).toBe('die Katze');
			expect(starterFront('de', stage, word, noun('Teller', 'der/das Teller'))?.main).toBe('der Teller');
			expect(starterFront('de', stage, word, { language: 'de', written: 'essen', readings: [] })?.main).toBe(
				'essen'
			);
		}
		expect(withGermanArticle(noun('Haus', 'das Haus, die Häuser'))).toBe('das Haus');
		expect(
			withGermanArticle({ language: 'de', written: 'rot', readings: [{ type: 'ipa', value: '/roːt/' }] })
		).toBe('rot');
	});
	it('the third stage is the normal card, the picture on the front, then a hint', () => {
		expect(starterFront('de', 3, word, noun('Katze', 'die Katze'))).toBeNull();
		expect(starterForcedHints('de', 1, word)).toEqual({ picture: 'always', reading: 'never' });
		expect(starterForcedHints('de', 2, word)).toEqual({ picture: 'hint', reading: 'never' });
		expect([1, 2, 3].map((s) => stageNote('de', s, word))).toEqual([null, 'pictureHint', 'normal']);
	});
});

describe('Portuguese Starter fronts (#748)', () => {
	const noun = (written: string, grammar: object) => ({
		language: 'pt',
		written,
		readings: [{ type: 'ipa', value: '/x/' }],
		attrs: { grammar: JSON.stringify(grammar) }
	});
	const gato = noun('gato', { pos: 'noun', gender: 'm' });
	const word = { usuallyKana: false };
	it('stages 1 and 2 show a noun with its definite article, never the IPA', () => {
		for (const stage of [1, 2]) {
			expect(starterFront('pt', stage, word, gato)).toEqual({
				main: 'o gato',
				mainLang: 'pt-PT',
				annotation: null,
				annotationLang: null,
				placement: null
			});
		}
	});
	it('the article follows the gender and a plural-only noun', () => {
		expect(withArticle(noun('casa', { pos: 'noun', gender: 'f' }))).toBe('a casa');
		expect(withArticle(noun('óculos', { pos: 'noun', gender: 'm', number: 'plural-only' }))).toBe('os óculos');
		expect(withArticle(noun('calças', { pos: 'noun', gender: 'f', number: 'plural-only' }))).toBe('as calças');
	});
	it('a common-gender noun, a noun without a gender and any other word stay bare', () => {
		expect(withArticle(noun('estudante', { pos: 'noun', gender: 'common' }))).toBe('estudante');
		expect(withArticle(noun('capital', { pos: 'noun' }))).toBe('capital');
		expect(withArticle(noun('beber', { pos: 'verb' }))).toBe('beber');
		expect(withArticle(noun('azul', { pos: 'adjective' }))).toBe('azul');
		expect(withArticle({ language: 'pt', written: 'dois', readings: [] })).toBe('dois');
		expect(withArticle({ language: 'pt', written: 'mesa', readings: [], attrs: { grammar: '{' } })).toBe('mesa');
	});
	it('the third stage is the normal card, the picture on the front, then a hint', () => {
		expect(starterFront('pt', 3, word, gato)).toBeNull();
		expect(starterForcedHints('pt', 1, word)).toEqual({ picture: 'always', reading: 'never' });
		expect(starterForcedHints('pt', 2, word)).toEqual({ picture: 'hint', reading: 'never' });
		expect([1, 2, 3].map((s) => stageNote('pt', s, word))).toEqual([null, 'pictureHint', 'normal']);
	});
	it('the Starter deck of a Portuguese workspace', () => {
		expect(starterSetDeckId('pt')).toBe('d-starter-pt');
	});
});

describe('Korean Starter fronts (#209)', () => {
	const entry = (written: string, pron?: string) => ({
		language: 'ko',
		written,
		readings: pron === undefined ? [] : [{ type: 'pron', value: pron }]
	});
	const word = { usuallyKana: false };
	it('stages 1 and 2 show the word with its pronunciation in brackets below it', () => {
		for (const stage of [1, 2]) {
			expect(starterFront('ko', stage, word, entry('학교', '학꾜'))).toEqual({
				main: '학교',
				mainLang: 'ko',
				annotation: '[학꾜]',
				annotationLang: 'ko',
				placement: 'below'
			});
		}
	});
	it('a word that sounds as written, or has no pronunciation, shows alone', () => {
		expect(starterFront('ko', 1, word, entry('나무', '나무'))).toEqual({
			main: '나무',
			mainLang: 'ko',
			annotation: null,
			annotationLang: null,
			placement: null
		});
		expect(starterFront('ko', 1, word, entry('버스'))?.annotation).toBeNull();
	});
	it('the third stage is the normal card, the picture on the front, then a hint', () => {
		expect(starterFront('ko', 3, word, entry('학교', '학꾜'))).toBeNull();
		expect(starterForcedHints('ko', 1, word)).toEqual({ picture: 'always', reading: 'never' });
		expect(starterForcedHints('ko', 2, word)).toEqual({ picture: 'hint', reading: 'never' });
		expect([1, 2, 3].map((s) => stageNote('ko', s, word))).toEqual([null, 'pictureHint', 'normal']);
	});
	it('the Starter deck of a Korean workspace', () => {
		expect(starterSetDeckId('ko')).toBe('d-starter-ko');
	});
});

describe('Spanish Starter fronts (#207)', () => {
	const noun = (written: string, ipa: string | null, grammar: object) => ({
		language: 'es',
		written,
		readings: ipa === null ? [] : [{ type: 'ipa', value: ipa }],
		attrs: { grammar: JSON.stringify(grammar) }
	});
	const f = { pos: 'noun', gender: 'f' };
	const gato = noun('gato', '/ˈɡato/', { pos: 'noun', gender: 'm' });
	const word = { usuallyKana: false };
	it('stages 1 and 2 show a noun with its definite article, never the IPA', () => {
		for (const stage of [1, 2]) {
			expect(starterFront('es', stage, word, gato)).toEqual({
				main: 'el gato',
				mainLang: 'es-ES',
				annotation: null,
				annotationLang: null,
				placement: null
			});
		}
	});
	it('a feminine noun with a stressed initial a takes el, an unstressed one la', () => {
		expect(withArticle(noun('agua', '/ˈaɡwa/', f))).toBe('el agua');
		expect(withArticle(noun('hambre', '/ˈambɾe/', f))).toBe('el hambre');
		expect(withArticle(noun('abuela', '/aˈbwela/', f))).toBe('la abuela');
		expect(withArticle(noun('mesa', '/ˈmesa/', f))).toBe('la mesa');
		expect(withArticle(noun('área', null, f))).toBe('el área');
		expect(withArticle(noun('almohada', null, f))).toBe('la almohada');
	});
	it('a plural-only noun takes los or las, never el', () => {
		expect(withArticle(noun('gafas', '/ˈɡafas/', { ...f, number: 'plural-only' }))).toBe('las gafas');
		expect(withArticle(noun('alas', '/ˈalas/', { ...f, number: 'plural-only' }))).toBe('las alas');
		expect(withArticle(noun('víveres', '/ˈbibeɾes/', { pos: 'noun', gender: 'm', number: 'plural-only' }))).toBe(
			'los víveres'
		);
	});
	it('a common-gender noun, a noun without a gender and any other word stay bare', () => {
		expect(withArticle(noun('médico', '/ˈmediko/', { pos: 'noun', gender: 'common' }))).toBe('médico');
		expect(withArticle(noun('capital', '/kapiˈtal/', { pos: 'noun' }))).toBe('capital');
		expect(withArticle(noun('comer', '/koˈmeɾ/', { pos: 'verb' }))).toBe('comer');
		expect(withArticle({ language: 'es', written: 'dos', readings: [] })).toBe('dos');
	});
	it('a Portuguese noun keeps its own article, with no el rule', () => {
		expect(withArticle({ ...noun('água', '/ˈaɡwɐ/', f), language: 'pt' })).toBe('a água');
	});
	it('the third stage is the normal card, the picture on the front, then a hint', () => {
		expect(starterFront('es', 3, word, gato)).toBeNull();
		expect(starterForcedHints('es', 1, word)).toEqual({ picture: 'always', reading: 'never' });
		expect(starterForcedHints('es', 2, word)).toEqual({ picture: 'hint', reading: 'never' });
		expect([1, 2, 3].map((s) => stageNote('es', s, word))).toEqual([null, 'pictureHint', 'normal']);
	});
	it('the Starter deck of a Spanish workspace', () => {
		expect(starterSetDeckId('es')).toBe('d-starter-es');
	});
});

describe('English Starter fronts', () => {
	const word = { usuallyKana: false };
	const cat = { language: 'en', written: 'cat', readings: [{ type: 'ipa', value: '/kæt/' }] };
	it('stages 1 and 2 show the word as it is written, never its IPA', () => {
		expect(starterProfile('en-GB')).toBe('en');
		for (const stage of [1, 2]) expect(starterFront('en', stage, word, cat)?.main).toBe('cat');
	});
	it('the third stage is the normal card, the picture on the front, then a hint', () => {
		expect(starterFront('en', 3, word, cat)).toBeNull();
		expect(starterForcedHints('en', 1, word)).toEqual({ picture: 'always', reading: 'never' });
		expect(starterForcedHints('en', 2, word)).toEqual({ picture: 'hint', reading: 'never' });
		expect([1, 2, 3].map((s) => stageNote('en', s, word))).toEqual([null, 'pictureHint', 'normal']);
	});
});

describe('Italian Starter fronts (Italian plan I7)', () => {
	const entry = (written: string, gender: string) => ({
		language: 'it',
		written,
		readings: [{ type: 'ipa', value: '/x/' }],
		attrs: { grammar: JSON.stringify({ pos: 'noun', gender }) }
	});
	it('shows the noun with its article by its first sound, never the IPA', () => {
		expect(starterFront('it', 1, { usuallyKana: false }, entry('zaino', 'm'))?.main).toBe('lo zaino');
		expect(starterFront('it', 1, { usuallyKana: false }, entry('acqua', 'f'))?.main).toBe("l'acqua");
		expect(starterFront('it', 3, { usuallyKana: false }, entry('gatto', 'm'))).toBeNull();
	});
});

describe('French Starter fronts', () => {
	const entry = (written: string, gender: string) => ({
		language: 'fr',
		written,
		readings: [{ type: 'ipa', value: '/x/' }],
		attrs: { grammar: JSON.stringify({ pos: 'noun', gender }) }
	});
	it('shows the noun with its article, the gender after an elided one, never the IPA', () => {
		expect(starterFront('fr', 1, { usuallyKana: false }, entry('chat', 'm'))?.main).toBe('le chat');
		expect(starterFront('fr', 2, { usuallyKana: false }, entry('eau', 'f'))?.main).toBe("l'eau (f.)");
		expect(starterFront('fr', 1, { usuallyKana: false }, entry('hache', 'f'))?.main).toBe('la hache');
		expect(starterFront('fr', 3, { usuallyKana: false }, entry('chat', 'm'))).toBeNull();
	});
});
