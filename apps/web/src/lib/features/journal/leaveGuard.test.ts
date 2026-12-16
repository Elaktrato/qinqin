import { describe, expect, it, vi, type Mock } from 'vitest';
import { LeaveGuard, type LeaveGuardDeps, type LeavingNavigation } from './leaveGuard';

const to = new URL('http://localhost/grammar');

function nav(type = 'link'): LeavingNavigation & { cancel: Mock<() => void> } {
	return { type, to: { url: to }, cancel: vi.fn<() => void>() };
}

function setup(over: Partial<LeaveGuardDeps> = {}) {
	const deps = {
		flush: vi.fn(async () => true),
		confirm: vi.fn(() => false),
		goto: vi.fn(async () => {}),
		...over
	};
	return { guard: new LeaveGuard(deps), deps };
}

describe('LeaveGuard', () => {
	it('a saved entry lets the navigation go and still flushes', () => {
		const { guard, deps } = setup();
		const n = nav();
		guard.before(n, 'saved', false);
		expect(n.cancel).not.toHaveBeenCalled();
		expect(deps.flush).toHaveBeenCalled();
	});

	it('closing the tab and the editor moving itself are never held', () => {
		const { guard, deps } = setup();
		const leave = nav('leave');
		guard.before(leave, 'dirty', false);
		expect(leave.cancel).not.toHaveBeenCalled();
		expect(deps.flush).toHaveBeenCalledTimes(1);
		const own = nav();
		guard.before(own, 'dirty', true);
		expect(own.cancel).not.toHaveBeenCalled();
		expect(deps.flush).toHaveBeenCalledTimes(2);
		expect(deps.goto).not.toHaveBeenCalled();
	});

	it('an unsaved entry is saved first, then the app moves on', async () => {
		const { guard, deps } = setup();
		const n = nav();
		guard.before(n, 'dirty', false);
		expect(n.cancel).toHaveBeenCalled();
		await vi.waitFor(() => expect(deps.goto).toHaveBeenCalledWith(to));
		expect(deps.confirm).not.toHaveBeenCalled();
	});

	it('a failed save asks, and stays when the learner says no', async () => {
		const { guard, deps } = setup({ flush: vi.fn(async () => false) });
		guard.before(nav(), 'error', false);
		await vi.waitFor(() => expect(deps.confirm).toHaveBeenCalled());
		expect(deps.goto).not.toHaveBeenCalled();
	});

	it('a failed save the learner leaves anyway moves on', async () => {
		const { guard, deps } = setup({ flush: vi.fn(async () => false), confirm: vi.fn(() => true) });
		guard.before(nav(), 'error', false);
		await vi.waitFor(() => expect(deps.goto).toHaveBeenCalledWith(to));
	});

	it('its own goto after the save is let through', async () => {
		let finish: (ok: boolean) => void = () => {};
		const { guard } = setup({ flush: vi.fn(() => new Promise<boolean>((r) => (finish = r))) });
		guard.before(nav(), 'dirty', false);
		const again = nav();
		guard.before(again, 'dirty', false);
		expect(again.cancel).not.toHaveBeenCalled();
		finish(true);
	});
});
