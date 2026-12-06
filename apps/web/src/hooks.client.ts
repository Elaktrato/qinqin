// Client hooks: the first app module that runs. The default Trusted Types policy (#326) must exist before any sink is
// used (lib/security/trustedTypes.ts).
import type { HandleClientError } from '@sveltejs/kit/hooks';
import { installDefaultPolicy } from '#lib/security/trustedTypes.ts';
import { retryFailedStart } from '#lib/pwa/bootRetry.ts';

installDefaultPolicy();

/**
 * Every error SvelteKit catches. A first import that failed before the app started (the root layout's interface
 * catalogue, a page module) goes to the boot retry (static/boot/retry.js, #444): SvelteKit would otherwise show its
 * error page for good, under app.html's lang="en" when the catalogue is what failed. The error itself keeps
 * SvelteKit's defaults.
 */
export const handleError: HandleClientError = ({ error }) => {
	retryFailedStart(error);
};
