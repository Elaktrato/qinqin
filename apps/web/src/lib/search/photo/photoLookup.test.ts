import { describe, expect, it } from 'vitest';
import type { AiStatus } from '#lib/api/ai.ts';
import { ApiError } from '#lib/api/client.ts';
import { t } from '#lib/i18n/index.ts';
import type { ReadingCapabilities } from '#lib/recognize/recognize.ts';
import {
	PHOTO_LANGUAGES,
	defaultEngine,
	photoLookupLanguage,
	readError,
	readNote,
	readerTitle,
	readSource,
	verticalChoice
} from './photoLookup';

const ai = (over: Partial<AiStatus> = {}): AiStatus =>
	({
		available: true,
		active: { provider: 'anthropic', name: 'Anthropic', model: 'm-1', vision: true, structured: 'json_schema' },
		...over
	}) as AiStatus;
const caps = (ocr: Partial<ReadingCapabilities['ocr']> = {}, a: AiStatus = ai()): ReadingCapabilities => ({
	ai: a,
	ocr: { available: true, languageReady: true, verticalReady: true, language: 'ja', ...ocr }
});

describe('the photo lookup page', () => {
	it('is offered for Chinese and Japanese', () => {
		expect(PHOTO_LANGUAGES).toEqual(['zh', 'ja']);
		expect(photoLookupLanguage('zh')).toBe(true);
		expect(photoLookupLanguage('ja')).toBe(true);
		expect(photoLookupLanguage('ko')).toBe(false);
		expect(photoLookupLanguage(null)).toBe(false);
	});

	it('reads on the server by default, with the AI only when the server cannot', () => {
		expect(defaultEngine(caps())).toBe('offline');
		expect(defaultEngine(caps({ available: false }))).toBe('ai');
		expect(defaultEngine(caps({ languageReady: false }))).toBe('ai');
		expect(defaultEngine(null)).toBe('offline');
	});

	it('says under the read button what happens, or why it cannot read', () => {
		expect(readNote(null, 'offline', 'Japanese')).toEqual({ ok: false, text: t('search.photo.checking') });
		expect(readNote(caps(), 'offline', 'Japanese')).toEqual({ ok: true, text: t('search.photo.offlineNote') });
		expect(readNote(caps({ available: false }), 'offline', 'Japanese')).toEqual({
			ok: false,
			text: t('search.photo.ocrMissing')
		});
		expect(readNote(caps({ languageReady: false }), 'offline', 'Japanese').text).toBe(
			t('search.photo.ocrNoLanguage', { language: 'Japanese' })
		);
		expect(readNote(caps(), 'ai', 'Japanese')).toEqual({ ok: true, text: t('search.photo.aiNote') });
		expect(readNote(caps({}, ai({ available: false })), 'ai', 'Japanese')).toEqual({
			ok: false,
			text: t('search.photo.aiMissing')
		});
		const blind = ai({
			active: { provider: 'groq', name: 'Groq', model: 'g-1', vision: false, structured: 'json_schema' }
		});
		expect(readNote(caps({}, blind), 'ai', 'Japanese')).toEqual({
			ok: false,
			text: t('search.photo.noVision', { model: 'g-1' })
		});
	});

	it('offers vertical Japanese for an offline read in Japanese, unavailable without the model', () => {
		expect(verticalChoice('ja', 'offline', caps())).toEqual({
			shown: true,
			disabled: false,
			note: t('search.photo.verticalNote')
		});
		expect(verticalChoice('ja', 'offline', caps({ verticalReady: false }))).toEqual({
			shown: true,
			disabled: true,
			note: t('search.photo.verticalMissing')
		});
		expect(verticalChoice('ja', 'ai', caps()).shown).toBe(false);
		expect(verticalChoice('zh', 'offline', caps()).shown).toBe(false);
		expect(verticalChoice('ja', 'offline', caps({ available: false })).shown).toBe(false);
	});

	it('names what read the text and that it can misread', () => {
		expect(readSource({ engine: 'offline', model: '' })).toBe(t('search.photo.readByServer'));
		expect(readSource({ engine: 'ai', model: 'm-1' })).toBe(t('search.photo.readByAi', { model: 'm-1' }));
	});

	it('says that reading needs the server when it cannot be reached, else the server’s error', () => {
		expect(readError(new TypeError('Failed to fetch'))).toEqual({
			offline: true,
			text: t('search.photo.offlineText')
		});
		expect(readError(new ApiError(503, '{"error":"busy","message":"x"}'))).toEqual({
			offline: false,
			text: t('apiError.busy')
		});
		expect(readError(new ApiError(502, 'bad gateway'))).toEqual({
			offline: true,
			text: t('search.photo.offlineText')
		});
		expect(readError(new ApiError(409, '{"error":"ocr_unavailable","message":"x"}'))).toEqual({
			offline: false,
			text: t('apiError.ocrUnavailable')
		});
	});

	it('titles a Reader text by its first line, cut to 30 characters', () => {
		expect(readerTitle('東京駅\n出口はこちら')).toBe('東京駅');
		expect(readerTitle('一二三四五六七八九十一二三四五六七八九十一二三四五六七八九十一二')).toBe(
			'一二三四五六七八九十一二三四五六七八九十一二三四五六七八九十…'
		);
	});
});
