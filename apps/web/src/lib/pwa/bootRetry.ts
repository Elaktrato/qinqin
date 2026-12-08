// The app's side of the boot retry (static/boot/retry.js, #352, #444). The script, loaded by app.html before any
// module, keeps the count of failed starts; it puts two functions on window for the app:
// - qqBootRetry(reason): a failed first import SvelteKit caught (the root layout's interface catalogue, a page
//   module), which no unhandled rejection reports. The client hook handleError hands every caught error here.
// - qqBootStarted(): the root layout mounted; the count of failed starts in a row ends.
// Without the script (a unit test, a page that does not load app.html) nothing reloads.

interface BootRetryWindow {
	qqBootRetry?: (reason: unknown) => boolean;
	qqBootStarted?: () => void;
}

function bootWindow(): BootRetryWindow | undefined {
	return typeof window === 'undefined' ? undefined : (window as unknown as BootRetryWindow);
}

/** A caught error during the start: reloads when it is a failed first import (see retry.js); returns whether. */
export function retryFailedStart(reason: unknown, win: BootRetryWindow | undefined = bootWindow()): boolean {
	try {
		return win?.qqBootRetry?.(reason) === true;
	} catch {
		return false;
	}
}

/** The root layout mounted: marks <html data-app-started> and ends the count of failed starts. */
export function markAppStarted(
	win: BootRetryWindow | undefined = bootWindow(),
	root: { setAttribute(name: string, value: string): void } = document.documentElement
): void {
	// Always marked, also without the script, and before the count is cleared.
	root.setAttribute('data-app-started', '');
	try {
		win?.qqBootStarted?.();
	} catch {
		// The count stays: at worst a later failed start in this tab is not retried, as before #444.
	}
}
