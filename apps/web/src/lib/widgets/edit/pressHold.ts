// The long press that starts a drag in Home's edit mode (#493): a phone card, or a hidden widget of the side panel
// touched outside its handle. A finger held still for LONG_PRESS_MS begins the drag; moving first (more than
// LONG_PRESS_SLOP px) is a scroll, so the press is dropped. Plain, so it is tested with manual timers.
import type { Timers } from '#lib/context/deps.ts';
import { LONG_PRESS_MS, LONG_PRESS_SLOP } from '#lib/ui/longPress.ts';

/** The long press that starts a drag in Home's edit mode; moving first drops it. */
export class PressHold {
	#timers: Pick<Timers, 'set' | 'clear'>;
	#press: { pointer: number; x: number; y: number; handle: unknown } | null = null;

	constructor(timers: Pick<Timers, 'set' | 'clear'>) {
		this.#timers = timers;
	}

	/** A press is held and has not begun its drag yet. */
	get pending(): boolean {
		return this.#press !== null;
	}

	/** Starts a press of `pointer` at (x, y): `begin` runs once it was held long enough (any earlier press is dropped). */
	hold(pointer: number, x: number, y: number, begin: () => void): void {
		this.clear();
		const handle = this.#timers.set(() => {
			const held = this.#press;
			this.#press = null;
			if (held) begin();
		}, LONG_PRESS_MS);
		this.#press = { pointer, x, y, handle };
	}

	/** A pointer moved: true when it is the press's own pointer (a move that is not a drag), which moved too far drops it. */
	move(pointer: number, x: number, y: number): boolean {
		const press = this.#press;
		if (!press || pointer !== press.pointer) return false;
		if (Math.hypot(x - press.x, y - press.y) > LONG_PRESS_SLOP) this.clear();
		return true;
	}

	/** A pointer went up: the press's own pointer drops it before it began. */
	release(pointer: number): void {
		if (this.#press && pointer === this.#press.pointer) this.clear();
	}

	clear(): void {
		if (this.#press) this.#timers.clear(this.#press.handle);
		this.#press = null;
	}
}
