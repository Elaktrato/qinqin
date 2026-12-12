import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/addon/messages.json';
import { MESSAGE_LIMITS, frameMessage, pageMessage, parseFrameMessage, parsePageMessage } from './protocol';

// docs/contracts/addon/messages.json: what crosses between the page and the add-on's frame.
describe('addon/messages.json', () => {
	it('names the limits the code uses', () => {
		expect(MESSAGE_LIMITS).toEqual(fixture.limits);
	});
	describe('to the frame', () => {
		it.each(fixture.toFrame.valid)('$name', (c) => {
			expect(parseFrameMessage(c.message)).toEqual(c.parsed);
		});
		it.each(fixture.toFrame.invalid)('refuses $name', (c) => {
			expect(parseFrameMessage(c.message)).toBeNull();
		});
	});
	describe('to the page', () => {
		it.each(fixture.toPage.valid)('$name', (c) => {
			expect(parsePageMessage(c.message)).toEqual(c.parsed);
		});
		it.each(fixture.toPage.invalid)('refuses $name', (c) => {
			expect(parsePageMessage(c.message)).toBeNull();
		});
	});
	it('the builders write what the parsers read back', () => {
		const point = frameMessage({
			type: 'point',
			sentence: '猫です。',
			offset: 0,
			anchor: { x: 1, y: 2, w: 3, h: 4 }
		});
		expect(point.qinqin).toBe(1);
		expect(parseFrameMessage(point)).toEqual({
			type: 'point',
			sentence: '猫です。',
			offset: 0,
			anchor: { x: 1, y: 2, w: 3, h: 4 }
		});
		expect(parsePageMessage(pageMessage({ type: 'shown', start: 0, end: 1 }))).toEqual({
			type: 'shown',
			start: 0,
			end: 1
		});
	});
});
