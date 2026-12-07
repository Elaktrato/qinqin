// The messages of the Android shell's first-run screen (#405; apps/android/src/firstrun). That screen ships inside
// the APK and opens before any server is known, so it cannot load this catalogue at run time: the shell's build
// (apps/android/scripts/build-first-run.mjs) picks exactly these keys from en.json, de.json and ja.json and inlines
// them into its page. Listing them here keeps them in the web catalogue's checks (parity, arguments, review).
export const FIRST_RUN_KEYS = [
	'app.firstRun.title',
	'app.firstRun.intro',
	'app.firstRun.address',
	'app.firstRun.placeholder',
	'app.firstRun.connect',
	'app.firstRun.checking',
	'app.firstRun.open',
	'app.firstRun.found',
	'app.firstRun.secure',
	'app.firstRun.whatServer',
	'app.firstRun.whatServerText',
	'app.firstRun.cleartext',
	'app.firstRun.httpOffline',
	'app.firstRun.droppedPath',
	'app.firstRun.useAddress',
	'app.firstRun.errorTitle',
	'app.firstRun.retry',
	'app.firstRun.changeServer',
	'app.firstRun.problem.empty',
	'app.firstRun.problem.invalid',
	'app.firstRun.problem.scheme',
	'app.firstRun.problem.credentials',
	'app.firstRun.problem.insecurePublic',
	'app.firstRun.failure.unreachable',
	'app.firstRun.failure.timeout',
	'app.firstRun.failure.tls',
	'app.firstRun.failure.notQinqin',
	'app.firstRun.failure.redirect',
	'app.firstRun.saved.unreachable',
	'app.firstRun.saved.timeout',
	'app.firstRun.saved.tls',
	'app.firstRun.saved.notQinqin',
	'app.firstRun.saved.webview',
	'app.firstRun.compat.shellOutdated',
	'app.firstRun.compat.serverOutdated',
	'app.firstRun.compat.missing'
] as const;

export type FirstRunKey = (typeof FIRST_RUN_KEYS)[number];
