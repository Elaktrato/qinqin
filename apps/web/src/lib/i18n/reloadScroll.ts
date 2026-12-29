// Where a language reload left the page: the reload shows the same page in the new language, so it opens at the same
// height instead of at its top (Settings → Account → Language sits far down on a phone). The place is kept in
// sessionStorage for the one start the reload causes, and only for the same address.

export const RELOAD_SCROLL_KEY = 'qq.interfaceLanguage.scroll';

/** How long the start waits for the page to grow tall enough to scroll back (its data arrives behind the shell). */
export const RESTORE_WAIT_MS = 1500;

interface Place {
	path: string;
	y: number;
}

/** Keeps the address and the scroll height before a reload; best effort (storage blocked: the reload opens at the top). */
export function keepReloadScroll(session: Storage | null, loc: Pick<Location, 'pathname' | 'search'>, y: number): void {
	if (y <= 0) return;
	try {
		session?.setItem(RELOAD_SCROLL_KEY, JSON.stringify({ path: loc.pathname + loc.search, y: Math.round(y) }));
	} catch {
		// Storage blocked: nothing kept.
	}
}

/** Reads and removes the kept height: the number when it was kept for this address, else null. */
export function takeReloadScroll(session: Storage | null, loc: Pick<Location, 'pathname' | 'search'>): number | null {
	let raw: string | null;
	try {
		raw = session?.getItem(RELOAD_SCROLL_KEY) ?? null;
		if (raw !== null) session?.removeItem(RELOAD_SCROLL_KEY);
	} catch {
		return null;
	}
	if (raw === null) return null;
	try {
		const place = JSON.parse(raw) as Partial<Place>;
		if (place.path !== loc.pathname + loc.search || typeof place.y !== 'number' || !(place.y > 0)) return null;
		return place.y;
	} catch {
		return null;
	}
}

/**
 * Scrolls back to `y` at once: until the page has grown that tall (its data arrives behind the shell), the root holds
 * a minimum height, so the page is never drawn at its top first. The hold ends when the page is tall enough, after
 * RESTORE_WAIT_MS at most, or when the person scrolls, touches or presses a key. Returns what ends it.
 */
export function restoreReloadScroll(y: number, win: Window = window): () => void {
	const root = win.document.documentElement;
	const started = win.performance.now();
	const held = root.style.minHeight;
	root.style.minHeight = `${y + win.innerHeight}px`;
	win.scrollTo(0, y);
	let frame = 0;
	let done = false;
	const stop = () => {
		if (done) return;
		done = true;
		win.cancelAnimationFrame(frame);
		root.style.minHeight = held;
		for (const type of ['wheel', 'touchstart', 'keydown'] as const) win.removeEventListener(type, stop);
	};
	for (const type of ['wheel', 'touchstart', 'keydown'] as const) win.addEventListener(type, stop, { passive: true });
	const step = () => {
		const body = win.document.body;
		// The page's own height, without the hold.
		const own = body === null ? 0 : body.scrollHeight;
		if (own - win.innerHeight >= y || win.performance.now() - started >= RESTORE_WAIT_MS) {
			stop();
			return;
		}
		frame = win.requestAnimationFrame(step);
	};
	frame = win.requestAnimationFrame(step);
	return stop;
}
