import { describe, expect, it } from 'vitest';
import { infinitive, mistakes, politeForm, type VerbClass } from './conjugate';

// [dictionary form, class, polite present, polite past], written from the rules (not from the code).
const TABLE: [string, VerbClass, string, string][] = [
	['먹다', 'regular', '먹어요', '먹었어요'],
	['앉다', 'regular', '앉아요', '앉았어요'],
	['입다', 'regular', '입어요', '입었어요'],
	['닫다', 'regular', '닫아요', '닫았어요'],
	['웃다', 'regular', '웃어요', '웃었어요'],
	['좋다', 'regular', '좋아요', '좋았어요'],
	['가다', 'regular', '가요', '갔어요'],
	['서다', 'regular', '서요', '섰어요'],
	['켜다', 'regular', '켜요', '켰어요'],
	['오다', 'regular', '와요', '왔어요'],
	['배우다', 'regular', '배워요', '배웠어요'],
	['마시다', 'regular', '마셔요', '마셨어요'],
	['되다', 'regular', '돼요', '됐어요'],
	['쉬다', 'regular', '쉬어요', '쉬었어요'],
	['살다', 'ㄹ', '살아요', '살았어요'],
	['만들다', 'ㄹ', '만들어요', '만들었어요'],
	['공부하다', '하', '공부해요', '공부했어요'],
	['덥다', 'ㅂ', '더워요', '더웠어요'],
	['돕다', 'ㅂ', '도와요', '도왔어요'],
	['듣다', 'ㄷ', '들어요', '들었어요'],
	['짓다', 'ㅅ', '지어요', '지었어요'],
	['낫다', 'ㅅ', '나아요', '나았어요'],
	['모르다', '르', '몰라요', '몰랐어요'],
	['부르다', '르', '불러요', '불렀어요'],
	['그렇다', 'ㅎ', '그래요', '그랬어요'],
	['하얗다', 'ㅎ', '하얘요', '하얬어요'],
	['쓰다', '으', '써요', '썼어요'],
	['바쁘다', '으', '바빠요', '바빴어요'],
	['예쁘다', '으', '예뻐요', '예뻤어요']
];

// Standard spellings a mistake must never be (the uncontracted forms Korean allows).
const STANDARD = ['보아요', '배우어요', '마시어요', '되어요', '되었어요', '보았어요', '하여요', '공부하여요'];

describe('politeForm', () => {
	it.each(TABLE)('%s (%s): %s, %s', (verb, cls, present, past) => {
		expect(politeForm(verb, cls, 'present')).toBe(present);
		expect(politeForm(verb, cls, 'past')).toBe(past);
	});

	it('refuses a verb that does not fit its class', () => {
		expect(politeForm('먹다', 'ㅂ', 'present')).toBeNull();
		expect(politeForm('쓰다', 'regular', 'present')).toBeNull();
		expect(politeForm('좋다', 'ㅎ', 'present')).toBeNull();
		expect(politeForm('가다', '하', 'present')).toBeNull();
		expect(politeForm('르다', '르', 'present')).toBeNull();
		expect(politeForm('먹어', 'regular', 'present')).toBeNull();
		expect(politeForm('eat다', 'regular', 'present')).toBeNull();
	});

	it('takes the other vowel only where a learner does', () => {
		expect(infinitive('먹다', 'regular', true)).toBe('먹아');
		expect(infinitive('배우다', 'regular', true)).toBe('배와');
		expect(infinitive('가다', 'regular', true)).toBeNull();
		expect(infinitive('바쁘다', '으', true)).toBeNull();
		expect(infinitive('예쁘다', '으', true)).toBe('예빠');
		expect(infinitive('쓰다', '으', true)).toBeNull();
		expect(infinitive('모르다', '르', true)).toBe('몰러');
		expect(infinitive('덥다', 'ㅂ', true)).toBe('더와');
		expect(infinitive('돕다', 'ㅂ', true)).toBe('도워');
		expect(infinitive('어렵다', 'ㅂ', true)).toBe('어려와');
		// 가까와, 고마와: the standard spelling before 1988.
		expect(infinitive('가깝다', 'ㅂ', true)).toBeNull();
		expect(infinitive('고맙다', 'ㅂ', true)).toBeNull();
	});
});

describe('mistakes', () => {
	it("names each class's typical mistakes", () => {
		expect(mistakes('덥다', 'ㅂ', 'present')).toContain('덥어요');
		expect(mistakes('듣다', 'ㄷ', 'past')).toContain('듣었어요');
		expect(mistakes('짓다', 'ㅅ', 'present')).toEqual(expect.arrayContaining(['짓어요', '져요']));
		expect(mistakes('모르다', '르', 'present')).toContain('모라요');
		expect(mistakes('빨갛다', 'ㅎ', 'present')).toEqual(expect.arrayContaining(['빨갛아요', '빨가요']));
		expect(mistakes('쓰다', '으', 'present')).toEqual(expect.arrayContaining(['쓰어요', '쓰요']));
		expect(mistakes('되다', 'regular', 'present')).toContain('되요');
		expect(mistakes('되다', 'regular', 'past')).toContain('됬어요');
		expect(mistakes('가다', 'regular', 'present')).toContain('가아요');
		expect(mistakes('켜다', 'regular', 'present')).toContain('켜어요');
		expect(mistakes('입다', 'regular', 'present')).toContain('이워요');
		expect(mistakes('닫다', 'regular', 'past')).toContain('달았어요');
		expect(mistakes('먹다', 'regular', 'past')).toContain('먹었요');
		expect(mistakes('공부하다', '하', 'present')).toContain('공부하요');
	});

	it('offers the uncontracted 바쁘아요, never 바뻐요 or 아퍼요 (common in casual speech)', () => {
		expect(mistakes('바쁘다', '으', 'present').slice(0, 2)).toEqual(['바쁘어요', '바쁘아요']);
		expect(mistakes('아프다', '으', 'past').slice(0, 2)).toEqual(['아프었어요', '아프았어요']);
		expect(mistakes('배고프다', '으', 'present').slice(0, 2)).toEqual(['배고프어요', '배고프아요']);
		for (const verb of ['바쁘다', '아프다', '배고프다'])
			for (const tense of ['present', 'past'] as const)
				for (const m of mistakes(verb, '으', tense)) expect(m).not.toMatch(/[뻐퍼][요]|[뻤펐]어요/u);
	});

	it('offers 가깝어요, never 가까와요 (the spelling before 1988)', () => {
		expect(mistakes('가깝다', 'ㅂ', 'present').slice(0, 2)).toEqual(['가깝아요', '가깝어요']);
		expect(mistakes('가깝다', 'ㅂ', 'past').slice(0, 2)).toEqual(['가깝았어요', '가깝었어요']);
		for (const verb of ['가깝다', '고맙다', '반갑다'])
			for (const tense of ['present', 'past'] as const)
				for (const m of mistakes(verb, 'ㅂ', tense)) expect(m).not.toMatch(/[와왔]/u);
	});

	it('never offers the right form or a standard spelling', () => {
		for (const [verb, cls] of [...TABLE, ['보다', 'regular'] as const, ['하다', '하'] as const]) {
			for (const tense of ['present', 'past'] as const) {
				const right = politeForm(verb, cls, tense);
				for (const m of mistakes(verb, cls, tense)) {
					expect(m, `${verb} ${tense}`).not.toBe(right);
					expect(STANDARD, `${verb} ${tense}`).not.toContain(m);
				}
			}
		}
	});
});
