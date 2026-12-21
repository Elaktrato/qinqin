// Loaded by app.html as a classic, blocking script in <head>: the content security policy allows no inline
// script (docs/contracts/headers/README.md).
// Boot retry (#352, lib/pwa/bootRetry.dom.test.ts): SvelteKit's first imports (its entry, the root layout, the
// interface catalogue the root layout loads) can fail on a busy phone while the service worker answers ("Failed to
// fetch dynamically imported module"); the page then stays blank, or shows SvelteKit's error page under app.html's
// lang="en", for good. Before the app has started (<html data-app-started>), such a failure reloads the page, at most
// twice a minute in a row (counted in sessionStorage; no count, no reload), and once per page load.
// - An unhandled rejection reaches it directly (SvelteKit's start imports the root layout outside its own error
//   handling, so a failed root layout is one); a failure SvelteKit catches (a load or a page module) reaches it
//   through the client hook handleError (src/hooks.client.ts → window.qqBootRetry). A rejection it reloads for is
//   marked handled.
// - The count is of failed starts in a row, not of the tab's life (#444): a start that worked (the root layout's
//   onMount → window.qqBootStarted) clears it, so pages that recovered earlier never use up a later page's retry.
(function () {
	var KEY = 'qinqin.bootRetry';
	var reloading = false;

	/** Reloads for a failed first import; returns whether this page load reloads. */
	function retry(reason) {
		var msg = String((reason && reason.message) || '');
		if (!/dynamically imported module|Importing a module script failed/i.test(msg)) return false;
		if (document.documentElement.hasAttribute('data-app-started')) return false;
		// The same failed start seen twice (SvelteKit's handleError, then its rejection): one reload, counted once.
		if (reloading) return true;
		try {
			var now = Date.now();
			var last = JSON.parse(sessionStorage.getItem(KEY) || 'null');
			var n = last && typeof last.at === 'number' && now - last.at < 60000 ? last.n : 0;
			if (n >= 2) return false;
			sessionStorage.setItem(KEY, JSON.stringify({ at: now, n: n + 1 }));
		} catch {
			return false;
		}
		reloading = true;
		location.reload();
		return true;
	}

	/** The app has started: later failing imports are the router's, and the count of failed starts ends. */
	function started() {
		document.documentElement.setAttribute('data-app-started', '');
		try {
			sessionStorage.removeItem(KEY);
		} catch {
			// Storage blocked: nothing was counted either (retry() does not reload without a count).
		}
	}

	window.qqBootRetry = retry;
	window.qqBootStarted = started;
	// A rejection answered with the reload is handled: the page is replaced by a fresh start, so it is marked handled
	// (preventDefault) and the browser does not report it as an uncaught error (Chromium's "Uncaught (in promise)",
	// DevTools' Runtime.exceptionThrown; #786: PR #779's emulator run failed its uncaught-errors check on one the page had
	// recovered from). One it does not reload for (another error, a started app, a spent or blocked count) stays
	// unhandled and is reported as before.
	window.addEventListener('unhandledrejection', function (event) {
		if (retry(event.reason)) event.preventDefault();
	});
})();
