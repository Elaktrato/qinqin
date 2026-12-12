// The Android home-screen widget (#468): the web app hands the shell what the widget shows (QinqinShell.setWidget),
// the shell stores it on the device and draws the widget from it. The widget never asks the server anything: no
// request, no cookie outside the WebView, so it works offline and over http. Signing out clears it (clearWidget).
// Everything here does nothing in a browser.
import { shellPlugin } from './shell';

/** What the widget shows of one workspace (validated again by the shell, WidgetCounts.java). */
export interface WidgetCounts {
	/** Reviews due now, within today's limits. */
	due: number;
	/** New cards left today. */
	fresh: number;
	/** The streak in learner days. */
	streak: number;
	/** The workspace's name as the header shows it ('' for none). */
	workspace: string;
	/** When the counts were taken (epoch ms). */
	takenAt: number;
	/** The start of the learner's next day (epoch ms): from then the widget says "Open to update". */
	staleAt: number;
}

/** homeWidgetAvailable: only the shell has a home-screen widget. */
export function homeWidgetAvailable(): boolean {
	return shellPlugin() !== null;
}

/** setHomeWidget hands the counts to the shell; false outside the shell or when the shell refused them. */
export async function setHomeWidget(counts: WidgetCounts): Promise<boolean> {
	const shell = shellPlugin();
	if (shell === null) return false;
	try {
		await shell.setWidget(counts);
		return true;
	} catch {
		return false;
	}
}

/** clearHomeWidget forgets the counts on the device (signing out); the widget says "Open to update". */
export async function clearHomeWidget(): Promise<void> {
	try {
		await shellPlugin()?.clearWidget();
	} catch {
		// an older shell has no widget: nothing to clear
	}
}

/**
 * showKeyboard asks the shell to raise the keyboard for the focused field (the widget's Look up and Add a word open
 * Search with it up). A page cannot raise Android's keyboard by focusing a field without a tap.
 */
export async function showKeyboard(): Promise<void> {
	try {
		await shellPlugin()?.showKeyboard();
	} catch {
		// an older shell: the field is focused, a tap raises the keyboard
	}
}
