// The lock-screen and headset controls of hands-free listening (the Media Session API, where the browser has it):
// the current word as the track's title, play and pause, next and previous word. A browser shows them only while
// its audio element plays (a recording, the AI or the natural voice); the device voice alone shows none.

/** What the controls drive. */
export interface MediaTarget {
	play(): void;
	pause(): void;
	next(): void;
	previous(): void;
}

type Action = 'play' | 'pause' | 'nexttrack' | 'previoustrack' | 'stop';
const ACTIONS: readonly Action[] = ['play', 'pause', 'nexttrack', 'previoustrack', 'stop'];

interface MediaSessionLike {
	metadata: unknown;
	playbackState?: string;
	setActionHandler(action: Action, handler: (() => void) | null): void;
}

function mediaSession(nav: Navigator | undefined): MediaSessionLike | null {
	return ((nav as unknown as { mediaSession?: MediaSessionLike } | undefined)?.mediaSession ??
		null) as MediaSessionLike | null;
}

/** The controls bound to one page; `release` takes them away again. */
export interface MediaControls {
	/** Names the word playing (title) and the session (album), and whether it plays. */
	show(title: string, album: string, playing: boolean): void;
	release(): void;
}

/** bindMediaControls: the lock-screen controls for `target`; a no-op where the browser has none. */
export function bindMediaControls(
	target: MediaTarget,
	nav: Navigator | undefined = typeof navigator === 'undefined' ? undefined : navigator
): MediaControls {
	const session = mediaSession(nav);
	if (session === null) return { show: () => {}, release: () => {} };
	const handlers: Record<Action, () => void> = {
		play: () => target.play(),
		pause: () => target.pause(),
		stop: () => target.pause(),
		nexttrack: () => target.next(),
		previoustrack: () => target.previous()
	};
	for (const action of ACTIONS) {
		try {
			session.setActionHandler(action, handlers[action]);
		} catch {
			// an action this browser does not know
		}
	}
	const Metadata = (globalThis as { MediaMetadata?: new (init: { title: string; album: string }) => unknown })
		.MediaMetadata;
	return {
		show(title, album, playing) {
			if (Metadata !== undefined) session.metadata = new Metadata({ title, album });
			session.playbackState = playing ? 'playing' : 'paused';
		},
		release() {
			for (const action of ACTIONS) {
				try {
					session.setActionHandler(action, null);
				} catch {
					// as above
				}
			}
			session.metadata = null;
			session.playbackState = 'none';
		}
	};
}
