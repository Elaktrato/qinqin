import { afterEach, describe, expect, it, vi } from 'vitest';
import { canPrint, printPage } from './print';

const win = window as unknown as { Capacitor?: unknown; print: () => void };
const realPrint = window.print;

afterEach(() => {
	delete win.Capacitor;
	win.print = realPrint;
});

describe('printPage in a browser', () => {
	it("opens the browser's print dialog", async () => {
		const print = vi.fn();
		win.print = print;
		expect(canPrint()).toBe(true);
		expect(await printPage('Word list')).toBe(true);
		expect(print).toHaveBeenCalledOnce();
	});
});

describe('printPage in the shell', () => {
	it("hands the page to Android's print service with the job's title", async () => {
		const print = vi.fn(async () => undefined);
		const browserPrint = vi.fn();
		win.print = browserPrint;
		win.Capacitor = {
			isNativePlatform: () => true,
			isPluginAvailable: (name: string) => name === 'QinqinPrint',
			Plugins: { QinqinPrint: { print } }
		};
		expect(canPrint()).toBe(true);
		expect(await printPage('Writing sheet')).toBe(true);
		expect(print).toHaveBeenCalledWith({ title: 'Writing sheet' });
		expect(browserPrint).not.toHaveBeenCalled();
	});

	it('a shell without the plugin cannot print (the WebView ignores window.print)', async () => {
		const browserPrint = vi.fn();
		win.print = browserPrint;
		win.Capacitor = { isNativePlatform: () => true, isPluginAvailable: () => false, Plugins: {} };
		expect(canPrint()).toBe(false);
		expect(await printPage('Word list')).toBe(false);
		expect(browserPrint).not.toHaveBeenCalled();
	});

	it('a failed print job is reported, not thrown', async () => {
		win.Capacitor = {
			isNativePlatform: () => true,
			Plugins: { QinqinPrint: { print: vi.fn().mockRejectedValue(new Error('no print service')) } }
		};
		expect(await printPage('Word list')).toBe(false);
	});
});
