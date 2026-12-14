import { describe, expect, it } from 'vitest';
import { hanScriptPatch, hasHanScript, readHanScript } from './hanScript';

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
});
