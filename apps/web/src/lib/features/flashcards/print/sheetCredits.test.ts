import { describe, expect, it } from 'vitest';
import type { Dictionary, StrokePack } from '#lib/api/types.ts';
import { dictionaryCredits, noticeText, strokeCredits } from './sheetCredits';

const dict = (over: Partial<Dictionary>): Dictionary => ({
	id: 1,
	name: 'CC-CEDICT',
	version: '1',
	license: 'CC BY-SA 4.0',
	attribution: 'MDBG',
	packId: 'cedict',
	language: 'zh',
	...over
});

const pack = (over: Partial<StrokePack>): StrokePack => ({
	packId: 'p',
	name: 'Hanzi Writer data',
	version: '1',
	languages: ['zh', 'ja'],
	license: 'Arphic Public License',
	attribution: 'Make Me a Hanzi',
	notice: '',
	...over
});

describe('dictionaryCredits', () => {
	it("names the language's server dictionaries with licence, attribution and notice, each once", () => {
		const list = [
			dict({}),
			dict({ id: 2, name: 'JMdict', language: 'ja', attribution: 'EDRDG' }),
			dict({
				id: 3,
				name: 'Extra',
				license: 'CC BY 4.0',
				attribution: '',
				notice: 'Changed: [see](https://x.org/a)'
			}),
			dict({ id: 4, name: 'CC-CEDICT' })
		];
		expect(dictionaryCredits(list, 'zh-TW')).toEqual({
			sources: ['CC-CEDICT (CC BY-SA 4.0; MDBG)', 'Extra (CC BY 4.0; Changed: see (https://x.org/a))'],
			local: false
		});
	});

	it('names a dictionary with no language (from before pack management) too', () => {
		expect(dictionaryCredits([dict({ name: 'Old', language: '', attribution: '' })], 'ja').sources).toEqual([
			'Old (CC BY-SA 4.0)'
		]);
	});

	it("never names a user's own dictionary, but says one may have given meanings", () => {
		expect(dictionaryCredits([dict({ local: true, name: 'My Yomitan' })], 'zh')).toEqual({
			sources: [],
			local: true
		});
	});
});

describe('strokeCredits', () => {
	it("names every pack, the language's own (or every language's) first, with their notice", () => {
		const list = [
			pack({}),
			pack({
				packId: 'k',
				name: 'KanjiVG strokes',
				languages: ['ja'],
				license: 'CC BY-SA 3.0',
				attribution: '© Ulrich Apel',
				notice: 'Adapted: centre lines widened.'
			}),
			pack({ packId: 'any', name: 'Any', languages: [], license: '', attribution: '' })
		];
		expect(strokeCredits(list, 'zh').sources).toEqual([
			'Hanzi Writer data (Arphic Public License; Make Me a Hanzi)',
			'Any',
			'KanjiVG strokes (CC BY-SA 3.0; © Ulrich Apel; Adapted: centre lines widened.)'
		]);
		expect(strokeCredits(list, 'ja').sources).toEqual([
			'Hanzi Writer data (Arphic Public License; Make Me a Hanzi)',
			'KanjiVG strokes (CC BY-SA 3.0; © Ulrich Apel; Adapted: centre lines widened.)',
			'Any'
		]);
	});
});

describe('noticeText', () => {
	it('is one line, paragraphs joined, links with their address', () => {
		expect(noticeText('One.\n\nTwo [here](https://a.org).')).toBe('One. Two here (https://a.org/).');
		expect(noticeText(undefined)).toBe('');
	});
});
