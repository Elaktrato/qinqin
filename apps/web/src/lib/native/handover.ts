// The Android app runs a plain-http server's own web app or the one built into the APK (#456, BundleMode.java in
// apps/android). The two keep their data in different origins, so the shell changes between them only once the running
// one says nothing waits in its outbox: this page tells it, at start and whenever the count of waiting items changes.
// A browser has no shell: nothing happens.

import { webIndexedDB, webStorage } from '#lib/context/deps.ts';
import { deviceOutboxSize } from '#lib/studycore/outboxStore.ts';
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

/**
 * reportDeviceOutbox counts what waits on this device (deviceOutboxSize: the review outbox, script answers, an unsaved
 * study setup) and tells the shell. For the waiting lists outside the review outbox, after each change of them.
 */
export async function reportDeviceOutbox(): Promise<void> {
	if (!isShell()) return;
	try {
		await reportOutbox(
			await deviceOutboxSize({ indexedDB: webIndexedDB(), local: () => webStorage('localStorage') })
		);
	} catch {
		// Nothing counted: the shell keeps the last count, which keeps the mode.
	}
}
