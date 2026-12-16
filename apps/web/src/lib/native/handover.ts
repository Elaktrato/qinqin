// The Android app runs a plain-http server's own web app or the one built into the APK (#456, BundleMode.java in
// apps/android). The two keep their data in different origins, so the shell changes between them only once the running
// one says nothing waits in its outbox: this page tells it, at start and whenever the count of waiting items changes.
// A browser has no shell: nothing happens.

import { isShell, shellPlugin } from './shell';

/** reportOutbox tells the shell how many items wait in this origin's outbox (any user's). */
export async function reportOutbox(count: number): Promise<void> {
	if (!isShell() || !Number.isInteger(count) || count < 0) return;
	try {
		await shellPlugin()?.reportOutbox({ count });
	} catch {
		// A shell before #456 has no such method; it never changes the web app it runs.
	}
}
