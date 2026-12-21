// The shell's verdict on a launch's first page (#771): the shell retries a first page that failed once, a second
// later, with the WebView hidden (ShellWebViewClient, LoadFailure). The driver waits for that verdict instead of
// failing on the hidden error page the retry is about to replace.
import { describe, expect, it } from 'vitest';
import { firstPage } from './firstPage.mjs';

const APP = {
	where: { href: 'http://localhost:8085/', protocol: 'http:' },
	text: 'Skip to content Home Study Current streak 0 days'
};
const ERROR = {
	where: { href: 'chrome-error://chromewebdata/', protocol: 'chrome-error:' },
	text: 'Webpage not available The webpage at http://localhost:8085/ could not be loaded because: net::ERR_SOCKET_NOT_CONNECTED'
};
const BLANK = { where: { href: 'http://localhost:8085/', protocol: 'http:' }, text: '' };

/**
 * A page whose reads follow `script`, a list of [document number, page] (the last one repeats), and a shell whose retry
 * line shows from the `retryAt`th look at the log on. mark() marks the document of the last read.
 */
function fake(script, { retryAt = Infinity } = {}) {
	let reads = 0;
	let looks = 0;
	let doc = null;
	const marks = new Set();
	return {
		read: async () => {
			const [d, page] = script[Math.min(reads++, script.length - 1)];
			doc = d;
			return { ...page, marked: marks.has(d) };
		},
		retried: () => ++looks >= retryAt,
		mark: async () => {
			marks.add(doc);
		},
		get reads() {
			return reads;
		}
	};
}

const opts = { what: 'the app to render', minText: 40, timeout: 2000, interval: 1, retryWait: 200 };

describe('firstPage', () => {
	it('answers at once for the app', async () => {
		await expect(firstPage(fake([[1, APP]]), opts)).resolves.toEqual({ retried: false });
	});

	it('waits out the shell’s retry of a failed first page and answers with the failure it replaced', async () => {
		// The runs of 2026-12-20 (#759, and the cold-start loop of #771): Chromium answered the first navigation of the new
		// process from the network, the shell retried a second later and the worker served the retry; the driver had
		// failed on the hidden error page in between.
		const page = fake(
			[
				[1, ERROR],
				[1, ERROR],
				[1, ERROR],
				[2, APP]
			],
			{ retryAt: 2 }
		);
		await expect(firstPage(page, opts)).resolves.toEqual({ retried: true, error: 'net::ERR_SOCKET_NOT_CONNECTED' });
	});

	it('fails on the error page when the shell does not retry it', async () => {
		await expect(firstPage(fake([[1, ERROR]]), opts)).rejects.toThrow(
			/Chromium's error page instead of the app \(chrome-error:\/\/chromewebdata\/\).*net::ERR_SOCKET_NOT_CONNECTED.*the shell did not retry it/
		);
	});

	it('fails when the shell’s retry ends on an error page too', async () => {
		const page = fake(
			[
				[1, ERROR],
				[1, ERROR],
				[2, ERROR]
			],
			{ retryAt: 1 }
		);
		await expect(firstPage(page, opts)).rejects.toThrow(/the shell's retry failed too/);
	});

	it('waits for the page to have text before judging it', async () => {
		const page = fake([
			[1, BLANK],
			[1, BLANK],
			[1, APP]
		]);
		await expect(firstPage(page, opts)).resolves.toEqual({ retried: false });
		expect(page.reads).toBe(3);
	});
});
