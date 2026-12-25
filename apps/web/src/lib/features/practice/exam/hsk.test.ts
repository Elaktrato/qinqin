import { describe, expect, it } from 'vitest';
import { examPayload, parseExamEvent, type ExamRecord } from './exam';
import { rubyAware, scriptedExam, scriptedItems } from './examScript';
import { choiceMark, instructionOf, levelLabel, speaksPackLanguage } from './labels';
import { isRightAnswer, parseItem, parsePackInfo, type ExamItem } from './pack';
import { scoreExam, wholeExam } from './report';
import { parseRunning } from './running';
import { tutorFacts } from './tutor';

// The HSK side of the practice exams (docs/contracts/exam-packs/README.md): bank items, typed characters, three
// choices, sections out of 100 and a pass at 60%, and the learner's script.

const bankItem = parseItem({
	id: 'hsk3-word-bank-0001',
	section: 'reading',
	type: 'word-bank',
	bank: ['健康', '突然', '习惯'],
	questions: [
		{ id: 'hsk3-word-bank-0001-1', stem: '身体很（　　）。', answer: 0, explanation: { en: 'Healthy.' } },
		{ id: 'hsk3-word-bank-0001-2', stem: '（　　）下雨了。', answer: 1, explanation: { en: 'Suddenly.' } }
	]
})!;
const typedItem = parseItem({
	id: 'hsk3-write-character-0001',
	section: 'writing',
	type: 'write-character',
	stem: '请把门（guān）上。',
	accept: ['关'],
	explanation: { en: 'Close.' }
})!;
const threeChoices = parseItem({
	id: 'hsk3-short-text-0001',
	section: 'reading',
	type: 'short-text',
	passage: { texts: [{ text: '今天下雨。' }] },
	questions: [
		{
			id: 'hsk3-short-text-0001-1',
			stem: '今天：',
			choices: ['下雨', '晴天', '下雪'],
			answer: 0,
			explanation: { en: 'Rain.' }
		}
	]
})!;

const sentencesItem = parseItem({
	id: 'hsk4-passage-sentences-0001',
	section: 'reading',
	type: 'passage-sentences',
	passage: { texts: [{ text: '山不高，[1]。空气新鲜，[2]。' }] },
	bank: ['一个小时就能到山顶', '能看到整个城市', '在山下吃饭'],
	questions: [
		{ id: 'hsk4-passage-sentences-0001-1', answer: 0, explanation: { en: 'An hour.' } },
		{ id: 'hsk4-passage-sentences-0001-2', stem: '', answer: 1, explanation: { en: 'The view.' } }
	]
})!;

const orderItem = parseItem({
	id: 'hsk5-paragraph-order-0001',
	section: 'reading',
	type: 'paragraph-order',
	bank: ['后来，他每天都去跑步。', '小区旁边新开了一个公园。', '半年以后，他瘦了十公斤。'],
	questions: [
		{ id: 'hsk5-paragraph-order-0001-1', answer: 1, explanation: { en: 'Opening.' } },
		{ id: 'hsk5-paragraph-order-0001-2', stem: '', answer: 0, explanation: { en: '后来.' } },
		{ id: 'hsk5-paragraph-order-0001-3', answer: 2, explanation: { en: '半年以后.' } }
	]
})!;

function rec(items: ExamItem[], answers: ExamRecord['answers'], mode: ExamRecord['mode'] = 'full'): ExamRecord {
	return {
		id: 'R',
		ts: '2026-12-23T09:00:00Z',
		pack: 'zh-exam-hsk3',
		version: '0.1',
		level: 'hsk3',
		scoring: 'hsk',
		mode,
		minutes: 40,
		seconds: 600,
		items,
		answers
	};
}

describe('reading HSK items', () => {
	it('gives a bank item’s questions the bank as their choices', () => {
		expect(bankItem.bank).toEqual(['健康', '突然', '习惯']);
		expect(bankItem.questions.map((q) => q.choices)).toEqual([bankItem.bank, bankItem.bank]);
	});

	it('keeps a passage-sentences item’s text and bank, its questions without stems', () => {
		expect(sentencesItem.texts.map((t) => t.text)).toEqual(['山不高，[1]。空气新鲜，[2]。']);
		expect(sentencesItem.questions.map((q) => [q.stem, q.choices.length, q.answer])).toEqual([
			['', 3, 0],
			['', 3, 1]
		]);
		const p = examPayload({
			...rec([sentencesItem], { 'hsk4-passage-sentences-0001-2': 1 }),
			id: undefined,
			ts: undefined
		} as never);
		const back = parseExamEvent({ id: 'R', ts: '2026-12-23T09:00:00Z', type: 'exam', payload: p })!;
		expect(back.items[0]).toEqual(sentencesItem);
	});

	it('keeps a paragraph-order item’s parts as each place’s choices, its questions without stems', () => {
		expect(orderItem.texts).toEqual([]);
		expect(orderItem.questions.map((q) => [q.stem, q.choices, q.answer])).toEqual([
			['', orderItem.bank, 1],
			['', orderItem.bank, 0],
			['', orderItem.bank, 2]
		]);
		const p = examPayload({
			...rec([orderItem], { 'hsk5-paragraph-order-0001-1': 1 }),
			id: undefined,
			ts: undefined
		} as never);
		const back = parseExamEvent({ id: 'R', ts: '2026-12-23T09:00:00Z', type: 'exam', payload: p })!;
		expect(back.items[0]).toEqual(orderItem);
	});

	it('reads a typed question with its accepted answers and no choices', () => {
		expect(typedItem.questions[0]).toMatchObject({ choices: [], answer: -1, accept: ['关'] });
	});

	it('reads three choices, and the paper’s scoring', () => {
		expect(threeChoices.questions[0].choices).toHaveLength(3);
		expect(
			parsePackInfo({ packId: 'p', minutes: 40, scoring: 'hsk', types: [{ type: 'x', section: 'reading' }] })
				?.scoring
		).toBe('hsk');
		expect(parsePackInfo({ packId: 'p', minutes: 40, types: [{ type: 'x', section: 'reading' }] })?.scoring).toBe(
			'jlpt'
		);
	});

	it('grades a typed answer against the accepted ones, spaces around it ignored', () => {
		const q = typedItem.questions[0];
		expect(isRightAnswer(q, ' 关 ')).toBe(true);
		expect(isRightAnswer(q, '开')).toBe(false);
		expect(isRightAnswer(q, 0)).toBe(false);
		expect(isRightAnswer(bankItem.questions[0], 0)).toBe(true);
	});
});

describe('the HSK exam event', () => {
	it('keeps the bank once, a typed question’s accepted answers, and reads back', () => {
		const r = rec([bankItem, typedItem], { 'hsk3-word-bank-0001-1': 0, 'hsk3-write-character-0001': '关' });
		const { id: _id, ts: _ts, ...rest } = r;
		const p = examPayload(rest);
		expect(Object.keys(p).slice(0, 4)).toEqual(['pack', 'version', 'level', 'scoring']);
		const items = p.items as Record<string, unknown>[];
		expect(items[0].bank).toEqual(['健康', '突然', '习惯']);
		expect((items[0].questions as Record<string, unknown>[])[0]).not.toHaveProperty('choices');
		expect((items[1].questions as Record<string, unknown>[])[0]).toMatchObject({ accept: ['关'] });
		expect((items[1].questions as Record<string, unknown>[])[0]).not.toHaveProperty('answer');
		const back = parseExamEvent({ id: 'R', ts: r.ts, type: 'exam', payload: p })!;
		expect(back.scoring).toBe('hsk');
		expect(back.answers).toEqual(r.answers);
		expect(back.items[0].questions[1].choices).toEqual(['健康', '突然', '习惯']);
	});

	it('drops answers a question cannot take', () => {
		const p = examPayload({
			...rec([bankItem, typedItem], {}),
			answers: { 'hsk3-word-bank-0001-1': 0 }
		});
		const answers = { 'hsk3-word-bank-0001-1': '健康', 'hsk3-word-bank-0001-2': 7, 'hsk3-write-character-0001': 2 };
		const back = parseExamEvent({ id: 'R', ts: '2026-12-23T09:00:00Z', type: 'exam', payload: { ...p, answers } });
		expect(back?.answers).toEqual({});
	});

	it('keeps typed answers in the running exam', () => {
		const kept = parseRunning(
			JSON.stringify({
				pack: 'zh-exam-hsk3',
				scoring: 'hsk',
				minutes: 40,
				startedAt: 0,
				items: [typedItem, bankItem],
				answers: { 'hsk3-write-character-0001': '关', 'hsk3-word-bank-0001-1': 2 }
			}),
			1000
		);
		expect(kept?.scoring).toBe('hsk');
		expect(kept?.answers).toEqual({ 'hsk3-write-character-0001': '关', 'hsk3-word-bank-0001-1': 2 });
	});
});

describe('HSK scores', () => {
	it('scores reading and writing out of 100 each and passes at 60% of the sections taken', () => {
		const s = scoreExam(
			rec([bankItem, threeChoices, typedItem], {
				'hsk3-word-bank-0001-1': 0,
				'hsk3-word-bank-0001-2': 2,
				'hsk3-short-text-0001-1': 0,
				'hsk3-write-character-0001': '关'
			})
		);
		expect(s.hskParts).toEqual([
			{ section: 'reading', right: 2, total: 3, scaled: 67 },
			{ section: 'writing', right: 1, total: 1, scaled: 100 }
		]);
		expect([s.total, s.max, s.passMark, s.passed]).toEqual([167, 200, 120, true]);
	});

	it('takes one section alone out of 100, pass at 60', () => {
		const s = scoreExam(rec([bankItem], { 'hsk3-word-bank-0001-1': 0 }, 'part'));
		expect([s.total, s.max, s.passMark, s.passed]).toEqual([50, 100, 60, false]);
		expect(s.partOnly).toBe(true);
		expect(wholeExam(rec([bankItem], {}, 'part'), s)).toBe(false);
		const short = rec([bankItem], {}, 'short');
		expect(wholeExam(short, scoreExam(short))).toBe(true);
	});

	it('tells the tutor the HSK sections and what was written', () => {
		const facts = tutorFacts(rec([bankItem, typedItem], { 'hsk3-write-character-0001': '开' }));
		expect(facts[0]).toBe(
			'Scores: reading 0 of 2 right; writing (characters from pinyin) 0 of 1 right; 3 questions in all.'
		);
		expect(facts.at(-1)).toContain('wrote "开", right "关"');
	});

	it('tells the tutor a pinyin paper’s words without their pinyin', () => {
		const item = parseItem({
			id: 'hsk1-word-bank-0001',
			section: 'reading',
			type: 'word-bank',
			bank: ['{叫|jiào}', '{喝|hē}', '{本|běn}'],
			questions: [
				{
					id: 'hsk1-word-bank-0001-1',
					stem: '{你|nǐ}（　　）{什么|shénme}{名字|míngzi}？',
					answer: 0,
					explanation: { en: 'Called.' }
				}
			]
		})!;
		const facts = tutorFacts(rec([item], { 'hsk1-word-bank-0001-1': 1 }));
		expect(facts.at(-1)).toContain('你（ ）什么名字？');
		expect(facts.at(-1)).toContain('chose "喝", right "叫"');
	});
});

describe('pinyin papers in traditional', () => {
	it('converts across the groups, so a phrase reads right, and keeps the pinyin', () => {
		const to = (t: string) => t.replace(/一只/g, '一隻').replace(/学/g, '學');
		const conv = rubyAware(to);
		expect(conv('{一|yì}{只|zhī}{狗|gǒu}')).toBe('{一|yì}{隻|zhī}{狗|gǒu}');
		expect(conv('{学校|xuéxiào}。')).toBe('{學校|xuéxiào}。');
		expect(conv('学校')).toBe('學校');
	});
});

describe('HSK labels', () => {
	it('names the level and marks choices with letters', () => {
		expect(levelLabel('hsk3')).toBe('HSK 3');
		expect(levelLabel('n1')).toBe('N1');
		expect([choiceMark(0, 'letters'), choiceMark(2, 'letters'), choiceMark(2, 'digits')]).toEqual(['A', 'C', '3']);
	});
});

describe('instructions for a Chinese interface', () => {
	it('shows a zh pack’s own instructions to a zh-Hans interface, translated ones to others', () => {
		const ins = { zh: '根据拼音写汉字。', en: 'Write the character.' };
		expect(speaksPackLanguage('zh-Hans', 'zh')).toBe(true);
		expect(instructionOf(ins, 'zh', 'zh-Hans', true)).toEqual({ text: ins.zh, lang: 'zh' });
		expect(instructionOf(ins, 'zh', 'de', true)).toEqual({ text: ins.en, lang: 'en' });
	});
});

describe('the learner’s script', () => {
	it('converts a traditional learner’s exam and accepts both forms of a typed answer', async () => {
		const [bank, typed] = await scriptedItems([bankItem, typedItem], 'zh', 'traditional');
		expect(bank.bank).toEqual(['健康', '突然', '習慣']);
		expect(bank.questions[0].stem).toBe('身體很（　　）。');
		expect(typed.questions[0].stem).toBe('請把門（guān）上。');
		expect(typed.questions[0].accept).toEqual(['關', '关']);
	});

	it('keeps a simplified learner’s exam as written, typed answers in either form', async () => {
		const [bank, typed] = await scriptedItems([bankItem, typedItem], 'zh', 'simplified');
		expect(bank).toEqual(bankItem);
		expect(typed.questions[0].accept).toEqual(['关', '關']);
	});

	it('converts the explanations and the paper’s instructions for a traditional learner', async () => {
		const typed = {
			...typedItem,
			questions: [{ ...typedItem.questions[0], explanation: { en: '关 "to close"' } }]
		};
		const out = await scriptedExam(
			{ items: [typed], instructions: { 'write-character': { zh: '根据拼音写汉字。', en: 'Write it.' } } },
			'zh',
			'traditional'
		);
		expect(out.items[0].questions[0].explanation.en).toBe('關 "to close"');
		expect(out.instructions['write-character']).toEqual({ zh: '根據拼音寫漢字。', en: 'Write it.' });
		const simplified = await scriptedExam(
			{ items: [typed], instructions: { 'write-character': { zh: '根据拼音写汉字。' } } },
			'zh',
			'simplified'
		);
		expect(simplified.instructions['write-character'].zh).toBe('根据拼音写汉字。');
	});

	it('leaves other languages alone', async () => {
		const items = [bankItem];
		expect(await scriptedItems(items, 'ja', 'traditional')).toBe(items);
	});
});
