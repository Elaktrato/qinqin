// The shell's verdict on the first page of a launch (#771). Pure: the page and the shell's log are passed in, so
// firstPage.test.mjs runs it without an emulator.
//
// On a cold start Chromium now and then answers the first navigation of the new process from the network instead of
// handing it to the service worker (offline: Chromium's error page, net::ERR_SOCKET_NOT_CONNECTED or
// net::ERR_EMPTY_RESPONSE through the stopped server's `adb reverse` port), although the worker is installed, active
// and controls the next navigation. The shell answers that: it hides the WebView and retries the first page once, a
// second later (ShellWebViewClient, LoadFailure.RETRY_DELAY_MS), logging "offline retry" (tag qinqin-shell); if the
// retry fails too, it shows the first-run screen with the error. The person never sees Chromium's error page. Seen in
// the emulator runs of 2026-12-20: every failed "not served by the service worker" cold start (#759, #755) came with
// exactly one shell retry, none of the passing runs had one, and a loop of cold starts caught two with the worker's
// answer to the retry; the driver had attached to the hidden error page and failed in the second before the retry.
//
// So the driver judges the page the shell settles on: an error page is a failure unless the shell retries it, and
// the retried page must be the app (a second error page is a failure, and the first-run screen the steps check).
import { errorPage } from './diagnose.mjs';
import { waitFor } from './waits.mjs';

/**
 * SHELL_RETRY_SIGNAL_MS: how long a first page that failed waits for the shell's retry line in logcat. The shell retries
 * after one second; the rest is the delay of logcat and of a busy emulator.
 */
export const SHELL_RETRY_SIGNAL_MS = 10_000;

/** MARK_FAILED_LOAD: marks the document shown now (an error page), so that an error page after the retry is told apart. */
export const MARK_FAILED_LOAD = '(window.__e2eFailedLoad = true)';

/**
 * PAGE_READ: an expression for Runtime.evaluate: where the page is (diagnose.mjs WHERE), its text, and whether it is the
 * document MARK_FAILED_LOAD marked.
 */
export const pageRead = (where) =>
	`({ where: ${where}, text: document.body ? document.body.innerText : '', marked: window.__e2eFailedLoad === true })`;

/** The net error Chromium's error page names ("… could not be loaded because: net::ERR_…"), or null. */
const netError = (text) => /net::[A-Z_]+/.exec(String(text ?? ''))?.[0] ?? null;

/**
 * firstPage: waits until the attached page of a new launch has more than `minText` characters, and answers
 * `{ retried: false }` for the app, `{ retried: true, error }` when the shell's retry replaced a failed first load
 * (`error`: the net error of that load). Throws Chromium's error page (diagnose.mjs errorPage) when the shell does not
 * retry it within `retryWait`, and when the retry ends on an error page too.
 *
 * `read()` answers `{ where, text, marked }` (pageRead), `retried()` whether the shell logged its retry of the first
 * page since the launch, `mark()` evaluates MARK_FAILED_LOAD.
 */
export async function firstPage(
	{ read, retried, mark },
	{ what, minText, timeout, interval = 500, retryWait = SHELL_RETRY_SIGNAL_MS }
) {
	const shown = (r) => String(r.text ?? '').trim().length > minText;
	const page = await waitFor(
		what,
		async () => {
			const r = await read();
			return shown(r) ? r : null;
		},
		{ timeout, interval }
	);
	const error = errorPage(page.where);
	if (!error) return { retried: false };
	const failure = netError(page.text);
	await mark();
	const signalled = await waitFor("the shell's retry of the first page", async () => retried(), {
		timeout: retryWait,
		interval: Math.min(interval, 200)
	}).then(
		() => true,
		() => false
	);
	if (!signalled) throw new Error(`${error} (${failure ?? 'no net error named'}); the shell did not retry it`);
	const after = await waitFor(
		`${what} after the shell's retry`,
		async () => {
			const r = await read();
			if (errorPage(r.where)) return r.marked ? null : { second: r };
			return shown(r) ? { app: r } : null;
		},
		{ timeout, interval }
	);
	if (after.second)
		throw new Error(
			`${error} (${failure ?? 'no net error named'}): the shell's retry failed too (${netError(after.second.text) ?? 'no net error named'})`
		);
	return { retried: true, error: failure };
}
