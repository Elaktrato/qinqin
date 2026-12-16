import { describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../docs/contracts/maintenance/maintenance.json';
import enApp from '../i18n/messages/en/app.json';
import { fakeApi, fakeDocument, fakeWindow, manualTimers } from '#lib/testing/context.ts';
import {
	MAINTENANCE_POLL_OFF_MS,
	MAINTENANCE_POLL_ON_MS,
	MaintenanceState,
	maintenanceEndText,
	maintenanceMessageText,
	UPDATE_HELD,
	parseMaintenance
} from './state.svelte';

const on = { active: true, message: 'Updating to v0.10.0.', until: '2026-12-02T12:00:00Z' };
const off = { active: false, message: '', until: null };

function setup(answers: unknown[]) {
	const timers = manualTimers();
	let i = 0;
	const api = fakeApi({ 'GET /api/maintenance': () => answers[Math.min(i++, answers.length - 1)] });
	const onEnd = vi.fn();
	const state = new MaintenanceState({ api, timers, onEnd });
	return { state, timers, api, onEnd };
}

describe('parseMaintenance (docs/contracts/maintenance/maintenance.json)', () => {
	it('reads the public status and the 503 body of the fixture', () => {
		expect(parseMaintenance(fixture.status.on)).toEqual(fixture.status.on);
		expect(parseMaintenance(fixture.status.off)).toEqual(fixture.status.off);
		expect(parseMaintenance(fixture.refused.body.maintenance)).toEqual(fixture.refused.body.maintenance);
	});
	it('refuses what is not a status', () => {
		for (const bad of [
			null,
			'on',
			[],
			{ active: 'yes' },
			{ active: true, message: 3 },
			{ active: true, message: '', until: 5 }
		]) {
			expect(parseMaintenance(bad)).toBeNull();
		}
	});
});

describe('MaintenanceState', () => {
	it('follows a refusal and ends with the poll, then asks the outbox to flush', async () => {
		const { state, timers, onEnd } = setup([on, off]);
		const stop = state.watch(null, null);
		state.report(on);
		expect(state.active).toBe(true);
		expect(state.message).toBe('Updating to v0.10.0.');
		expect(state.until).toBe('2026-12-02T12:00:00Z');
		// While on it asks every minute.
		timers.advance(MAINTENANCE_POLL_ON_MS);
		await vi.waitFor(() => expect(timers.pending()).toBe(1));
		expect(onEnd).not.toHaveBeenCalled();
		timers.advance(MAINTENANCE_POLL_ON_MS);
		await vi.waitFor(() => expect(state.active).toBe(false));
		expect(onEnd).toHaveBeenCalledTimes(1);
		stop();
		expect(timers.pending()).toBe(0);
	});

	it('loads at start, then polls slowly while off', async () => {
		const { state, timers, api } = setup([off, off, on]);
		const stop = state.watch(null, null);
		timers.advance(0);
		await vi.waitFor(() => expect(timers.pending()).toBe(1));
		expect(api).toHaveBeenCalledTimes(1);
		timers.advance(MAINTENANCE_POLL_ON_MS);
		expect(api).toHaveBeenCalledTimes(1);
		timers.advance(MAINTENANCE_POLL_OFF_MS);
		await vi.waitFor(() => expect(api).toHaveBeenCalledTimes(2));
		stop();
	});

	it('asks again when the tab comes back or the browser goes online', async () => {
		const { state, api } = setup([off]);
		const win = fakeWindow();
		const doc = fakeDocument();
		const stop = state.watch(win, doc);
		win.dispatch(new Event('online'));
		await vi.waitFor(() => expect(api).toHaveBeenCalledTimes(1));
		doc.dispatch(new Event('visibilitychange'));
		await vi.waitFor(() => expect(api).toHaveBeenCalledTimes(2));
		stop();
		win.dispatch(new Event('online'));
		expect(api).toHaveBeenCalledTimes(2);
	});

	it('keeps what it knew when the status cannot be read', async () => {
		const timers = manualTimers();
		const api = fakeApi({});
		const state = new MaintenanceState({ api, timers });
		state.report(on);
		await state.refresh();
		expect(state.active).toBe(true);
	});

	it('ignores a refusal body that is not a status (still on: the server said maintenance)', () => {
		const { state } = setup([off]);
		state.report(undefined);
		expect(state.active).toBe(true);
		expect(state.message).toBe('');
	});
});

describe('maintenanceEndText', () => {
	it('names the expected end in the reader’s time, or nothing', () => {
		expect(maintenanceEndText(null)).toBeNull();
		expect(maintenanceEndText('not a time')).toBeNull();
		expect(maintenanceEndText('2026-12-02T12:00:00Z')).toMatch(/\d/);
	});
});

describe('maintenanceMessageText', () => {
	it("shows an update's own messages in the interface's language, and the administrator's as written", async () => {
		const { readFileSync } = await import('node:fs');
		const go = readFileSync(
			new URL('../../../../../server/internal/update/maintenance.go', import.meta.url),
			'utf8'
		);
		// The Go strings this file recognises (#380).
		expect(go).toContain('"Updating to version %s. Changes are paused for a few minutes."');
		const held = /const HeldMessage = "([^"]+)"/.exec(go)?.[1] ?? '';
		expect(maintenanceMessageText(held)).toBe(
			'An update did not finish. Changes stay paused until an administrator has checked the server and ends maintenance.'
		);
		expect(held).not.toBe('');
		expect(UPDATE_HELD).toBe(held);
		expect(UPDATE_HELD).toBe(enApp['app.maintenance.updateHeld']);
		expect(maintenanceMessageText('Updating to version 0.13.0. Changes are paused for a few minutes.')).toBe(
			'Updating to version 0.13.0. Changes are paused for a few minutes.'
		);
		expect(maintenanceMessageText('Back at noon')).toBe('Back at noon');
	});
});
