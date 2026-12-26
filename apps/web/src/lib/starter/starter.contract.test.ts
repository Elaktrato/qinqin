import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/starter/stages.json';
import {
	MIN_GAP_MINUTES,
	STARTER_THRESHOLDS,
	finalStage,
	replayStarter,
	stageSpec,
	starterFront,
	type StarterProfile,
	type StarterReview,
	withArticle,
	withFrenchArticle,
	withGermanArticle,
	withItalianArticle
} from './starter';
import type { ReviewGrade } from '#lib/studycore/types.ts';

const toReviews = (list: { at: string; grade: number }[]): StarterReview[] =>
	list.map((r) => ({ at: r.at, grade: r.grade as ReviewGrade }));

describe('starter contract: the rule constants', () => {
	it('matches the fixture', () => {
		expect(MIN_GAP_MINUTES).toBe(fixture.minGapMinutes);
		expect(STARTER_THRESHOLDS).toEqual(fixture.thresholds);
	});

	it('has the pinned final stages', () => {
		expect(finalStage('ja', { usuallyKana: false })).toBe(fixture.finalStage.ja.normal);
		expect(finalStage('ja', { usuallyKana: true })).toBe(fixture.finalStage.ja.usuallyKana);
		expect(finalStage('zh', { usuallyKana: false })).toBe(fixture.finalStage.zh.normal);
		// usually-kana is a Japanese notion
		expect(finalStage('zh', { usuallyKana: true })).toBe(fixture.finalStage.zh.normal);
		expect(finalStage('ru', { usuallyKana: false })).toBe(fixture.finalStage.ru.normal);
		expect(finalStage('ru', { usuallyKana: true })).toBe(fixture.finalStage.ru.normal);
		expect(finalStage('pt', { usuallyKana: false })).toBe(fixture.finalStage.pt.normal);
		expect(finalStage('ko', { usuallyKana: false })).toBe(fixture.finalStage.ko.normal);
		expect(finalStage('es', { usuallyKana: false })).toBe(fixture.finalStage.es.normal);
		expect(finalStage('ms', { usuallyKana: false })).toBe(fixture.finalStage.ms.normal);
		expect(finalStage('lt', { usuallyKana: false })).toBe(fixture.finalStage.lt.normal);
		expect(finalStage('de', { usuallyKana: false })).toBe(fixture.finalStage.de.normal);
		expect(finalStage('en', { usuallyKana: false })).toBe(fixture.finalStage.en.normal);
	});
});

describe('starter contract: what each stage shows', () => {
	for (const profile of ['ja', 'zh', 'ru', 'pt', 'ms', 'ko', 'es', 'lt', 'de', 'en'] as StarterProfile[]) {
		for (const row of fixture.stages[profile]) {
			it(`${profile} stage ${row.stage}`, () => {
				const spec = stageSpec(profile, row.stage, { usuallyKana: false });
				expect(spec).toEqual(row);
			});
		}
	}

	it('a usually-kana word shows its kana as its normal card at stage 4', () => {
		expect(stageSpec('ja', 4, { usuallyKana: true })).toEqual(fixture.usuallyKanaLastStage);
	});
});

describe('starter contract: histories', () => {
	for (const h of fixture.histories) {
		it(h.name, () => {
			const got = replayStarter(
				h.profile as StarterProfile,
				{ usuallyKana: 'usuallyKana' in h && h.usuallyKana === true },
				toReviews(h.reviews)
			);
			expect(got).toEqual(h.expect);
		});
	}
});

describe('starter contract: a Portuguese noun with its article (#748)', () => {
	for (const row of fixture.ptArticles) {
		it(row.name, () => {
			const attrs = 'grammar' in row && row.grammar !== undefined ? { grammar: row.grammar } : undefined;
			expect(withArticle({ language: 'pt', written: row.written, readings: [], attrs })).toBe(row.reading);
		});
	}
});

describe('starter contract: a German noun with its article', () => {
	for (const row of fixture.deArticles) {
		it(row.name, () => {
			const readings =
				'article' in row && row.article !== undefined ? [{ type: 'article', value: row.article }] : [];
			expect(withGermanArticle({ language: 'de', written: row.written, readings })).toBe(row.reading);
		});
	}
});

describe('starter contract: a Spanish noun with its article (#207)', () => {
	for (const row of fixture.esArticles) {
		it(row.name, () => {
			const attrs = 'grammar' in row && row.grammar !== undefined ? { grammar: row.grammar } : undefined;
			const readings = 'ipa' in row && row.ipa !== undefined ? [{ type: 'ipa', value: row.ipa }] : [];
			expect(withArticle({ language: 'es', written: row.written, readings, attrs })).toBe(row.reading);
		});
	}
});

describe('starter contract: an Italian noun with its article (Italian plan I7)', () => {
	for (const row of fixture.itArticles) {
		it(row.name, () => {
			const attrs = { grammar: row.grammar };
			expect(withItalianArticle({ language: 'it', written: row.written, readings: [], attrs })).toBe(row.reading);
		});
	}
});

describe('starter contract: a French noun with its article', () => {
	for (const row of fixture.frArticles) {
		it(row.name, () => {
			const attrs = { grammar: row.grammar };
			expect(withFrenchArticle({ language: 'fr', written: row.written, readings: [], attrs })).toBe(row.reading);
		});
	}
});

describe('starter contract: a Korean word with its pronunciation (#209)', () => {
	for (const row of fixture.koFronts) {
		it(row.name, () => {
			const readings = 'pron' in row && row.pron !== undefined ? [{ type: 'pron', value: row.pron }] : [];
			const front = starterFront(
				'ko',
				1,
				{ usuallyKana: false },
				{ language: 'ko', written: row.written, readings }
			);
			expect({ main: front?.main, annotation: front?.annotation, placement: front?.placement }).toEqual({
				main: row.main,
				annotation: row.annotation,
				placement: row.placement
			});
		});
	}
});
