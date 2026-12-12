import { afterEach, describe, expect, it, vi } from 'vitest';
import { clearHomeWidget, homeWidgetAvailable, setHomeWidget, showKeyboard, type WidgetCounts } from './widget';

const win = window as unknown as { Capacitor?: unknown };
const COUNTS: WidgetCounts = { due: 3, fresh: 5, streak: 2, workspace: 'Japanese', takenAt: 1000, staleAt: 2000 };

afterEach(() => {
	delete win.Capacitor;
});

function shell(plugin: Record<string, unknown>): void {
	win.Capacitor = { isNativePlatform: () => true, Plugins: { QinqinShell: plugin } };
}

describe('the home-screen widget in a browser', () => {
	it('is unavailable and every call does nothing', async () => {
		expect(homeWidgetAvailable()).toBe(false);
		expect(await setHomeWidget(COUNTS)).toBe(false);
		await expect(clearHomeWidget()).resolves.toBeUndefined();
		await expect(showKeyboard()).resolves.toBeUndefined();
	});
});

describe('the home-screen widget in the shell', () => {
	it('hands the counts to QinqinShell.setWidget as they are', async () => {
		const setWidget = vi.fn(async () => undefined);
		shell({ setWidget });
		expect(homeWidgetAvailable()).toBe(true);
		expect(await setHomeWidget(COUNTS)).toBe(true);
		expect(setWidget).toHaveBeenCalledWith(COUNTS);
	});

	it('reports a refusal of the shell as false', async () => {
		shell({ setWidget: vi.fn().mockRejectedValue(new Error('bad counts')) });
		expect(await setHomeWidget(COUNTS)).toBe(false);
	});

	it('clears it, and an older shell without the method is harmless', async () => {
		const clearWidget = vi.fn(async () => undefined);
		shell({ clearWidget });
		await clearHomeWidget();
		expect(clearWidget).toHaveBeenCalledTimes(1);
		shell({});
		await expect(clearHomeWidget()).resolves.toBeUndefined();
		await expect(showKeyboard()).resolves.toBeUndefined();
	});

	it('asks the shell for the keyboard', async () => {
		const showKeyboardPlugin = vi.fn(async () => undefined);
		shell({ showKeyboard: showKeyboardPlugin });
		await showKeyboard();
		expect(showKeyboardPlugin).toHaveBeenCalledTimes(1);
	});
});
