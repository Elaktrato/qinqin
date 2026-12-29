// When the shell paints first (routes/+layout.svelte): once what it draws is known, the workspace list (or its
// failure) and the feature switches. Drawn before, the bar showed two sections and the header no workspace, and both
// changed a moment later; after a language reload (a whole new start) that read as the page flickering. The saved
// copies of the service worker (#485) bring both in a few milliseconds; a start without them waits at most
// SETTLE_WAIT_MS and then draws what it has.

/** The longest the first paint waits for the workspace list and the feature switches. */
export const SETTLE_WAIT_MS = 1500;

export interface ShellState {
	signedIn: boolean;
	restricted: boolean;
	workspacesLoaded: boolean;
	/** The failed workspace list's message, '' when none. */
	workspaceError: string;
	/** The session's feature switches' status; null without a session. */
	featuresStatus: 'idle' | 'loading' | 'ready' | 'error' | null;
}

/** Whether the shell knows what it draws: signed out and restricted sessions draw no sections or workspace. */
export function shellKnown(s: ShellState): boolean {
	if (!s.signedIn || s.restricted) return true;
	const workspaces = s.workspacesLoaded || s.workspaceError !== '';
	const features = s.featuresStatus === 'ready' || s.featuresStatus === 'error';
	return workspaces && features;
}
