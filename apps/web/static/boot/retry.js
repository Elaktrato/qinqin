// Loaded by app.html as a classic, blocking script in <head>: the content security policy allows no inline
// script (docs/contracts/headers/README.md).
// Boot retry (#352, lib/pwa/bootRetry.dom.test.ts): SvelteKit's first imports (its entry, the root layout) can
// fail on a busy phone while the service worker answers ("Failed to fetch dynamically imported module"); the
// page then stays blank for good. Before the app has started (the root layout marks <html data-app-started>),
// such a failure reloads the page, at most twice a minute (counted in sessionStorage; no count, no reload).
(function () {
	window.addEventListener('unhandledrejection', function (event) {
		var r = event.reason;
		var msg = String((r && r.message) || '');
		if (!/dynamically imported module|Importing a module script failed/i.test(msg)) return;
		if (document.documentElement.hasAttribute('data-app-started')) return;
		try {
			var now = Date.now();
			var last = JSON.parse(sessionStorage.getItem('qinqin.bootRetry') || 'null');
			var n = last && typeof last.at === 'number' && now - last.at < 60000 ? last.n : 0;
			if (n >= 2) return;
			sessionStorage.setItem('qinqin.bootRetry', JSON.stringify({ at: now, n: n + 1 }));
		} catch (e) {
			return;
		}
		location.reload();
	});
})();
