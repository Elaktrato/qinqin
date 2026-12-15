import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/addon/messages.json';
import { parsePageSettingsMessage, parseWorkerMessage, workerMessage, type WorkerRequest } from './workerProtocol';

// The runtime messages to and from the add-on's background (#58): what a page of the add-on sends is what the
// background decodes, and the shared fixture holds both sides to the contract.

const KEY = '0123456789abcdef0123456789abcdef';

describe('workerMessage', () => {
	it.each<WorkerRequest>([
		{ type: 'registerFrame', key: KEY },
		{ type: 'claimFrame', key: KEY },
		{ type: 'pageSettings' }
	])('$type is sent as the background decodes it', (request) => {
		const sent = workerMessage(request);
		expect(sent).toEqual({ qinqin: 1, ...request });
		expect(parseWorkerMessage(sent)).toEqual(sent);
	});
});

describe('addon/messages.json toBackground and pageSettings', () => {
	it.each(fixture.toBackground.valid.map((c) => [c.name, c] as const))('%s decodes', (_n, c) => {
		expect(parseWorkerMessage(c.message)).toEqual(c.parsed);
	});
	it.each(fixture.toBackground.invalid.map((c) => [c.name, c] as const))('%s is ignored', (_n, c) => {
		expect(parseWorkerMessage(c.message)).toBeNull();
	});
	it.each(fixture.pageSettings.valid.map((c) => [c.name, c] as const))('%s decodes', (_n, c) => {
		expect(parsePageSettingsMessage(c.message)).toEqual(c.parsed);
	});
	it.each(fixture.pageSettings.invalid.map((c) => [c.name, c] as const))('%s is ignored', (_n, c) => {
		expect(parsePageSettingsMessage(c.message)).toBeNull();
	});
});
