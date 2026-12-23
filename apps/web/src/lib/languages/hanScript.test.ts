import { describe, expect, it } from 'vitest';
import { hanScriptPatch, hasHanScript, inHanScript, readHanScript, storedWritten } from './hanScript';

describe('hanScript', () => {
	it('reads traditional only when so set; anything else is simplified', () => {
		expect(readHanScript({ script: 'traditional' })).toBe('traditional');
		expect(readHanScript({ script: 'simplified' })).toBe('simplified');
		expect(readHanScript({ script: 'hant' })).toBe('simplified');
		expect(readHanScript({})).toBe('simplified');
		expect(readHanScript(null)).toBe('simplified');
	});

	it('is a Chinese choice', () => {
		expect(hasHanScript('zh')).toBe(true);
		expect(hasHanScript('zh-TW')).toBe(true);
		expect(hasHanScript('ja')).toBe(false);
	});

	it('patches one key', () => {
		expect(hanScriptPatch('traditional')).toEqual({ script: 'traditional' });
	});

	it('shows an entry in its traditional form where the dictionary has one, keeping the simplified one as a form', () => {
		const entry = { written: '飞机', forms: [{ text: '飛機', flags: ['trad'] }] };
		expect(inHanScript(entry, 'simplified')).toBe(entry);
		expect(inHanScript(entry, 'traditional')).toEqual({
			written: '飛機',
			storedWritten: '飞机',
			forms: [{ text: '飞机', flags: [] }]
		});
		expect(storedWritten(inHanScript(entry, 'traditional'))).toBe('飞机');
		expect(storedWritten(entry)).toBe('飞机');
		const same = { written: '我', forms: [] };
		expect(inHanScript(same, 'traditional')).toBe(same);
	});
});
