import { describe, expect, it } from 'vitest';
import { HomeEditRequest, homeEditHref, parseHomeEdit } from './editRequest.svelte.ts';

// Opening Home's edit mode from elsewhere (#493).
describe('the edit address', () => {
	it('/?edit opens the widgets, /?edit=bar the bottom bar', () => {
		expect(homeEditHref()).toBe('/?edit');
		expect(homeEditHref('bar')).toBe('/?edit=bar');
		expect(parseHomeEdit('?edit')).toBe('widgets');
		expect(parseHomeEdit('?edit=bar')).toBe('bar');
		expect(parseHomeEdit('?x=1&edit=widgets')).toBe('widgets');
		expect(parseHomeEdit('?edit=anything')).toBe('widgets');
		expect(parseHomeEdit('')).toBeNull();
		expect(parseHomeEdit('?tab=layout')).toBeNull();
	});
});

describe('HomeEditRequest', () => {
	it('is held until Home takes it, once', () => {
		const request = new HomeEditRequest();
		expect(request.take()).toBeNull();
		request.ask('bar');
		expect(request.pending).toBe('bar');
		expect(request.take()).toBe('bar');
		expect(request.pending).toBeNull();
		expect(request.take()).toBeNull();
		request.ask();
		expect(request.take()).toBe('widgets');
	});
});
