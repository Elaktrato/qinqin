// Client hooks: the first app module that runs. The default Trusted Types policy (#326) must exist before any sink is
// used (lib/security/trustedTypes.ts).
import type { HandleClientError } from '@sveltejs/kit/hooks';
import { version } from '$app/env';
import { installDefaultPolicy } from '#lib/security/trustedTypes.ts';
import { retryFailedStart } from '#lib/pwa/bootRetry.ts';
import { appReporter } from '#lib/errors/report.ts';
import { isShell } from '#lib/native/shell.ts';
import { bundledServer } from '#lib/native/bundled.ts';
import { setApiOrigin } from '#lib/api/origin.ts';

installDefaultPolicy();

/**
 * Before the app starts: the web app bundled in the Android app (#456) learns its server's origin from the shell, so
 * the first request already goes there (lib/api/origin.ts). Everywhere else this answers null at once.
 */
export const init = async (): Promise<void> => {
	setApiOrigin(await bundledServer());
};

const report = appReporter(version, () => (isShell() ? 'android' : 'web'));

/**
 * Every error SvelteKit catches. A first import that failed before the app started (the root layout's interface
 * catalogue, a page module) goes to the boot retry (static/boot/retry.js, #444): SvelteKit would otherwise show its
 * error page for good, under app.html's lang="en" when the catalogue is what failed. Any other error our code threw
 * (kind `unknown`; not SvelteKit's own, such as a 404) is reported to the server log (#490, lib/errors/report.ts), and
 * the app's error page (routes/+error.svelte) shows. The error itself keeps SvelteKit's defaults.
 */
export const handleError: HandleClientError = ({ kind, error, event }) => {
	if (retryFailedStart(error)) return;
	if (kind !== 'unknown') return;
	report(error, event.route?.id ?? null);
};
