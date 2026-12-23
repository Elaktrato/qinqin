// Progress → Overview, "Time this week": shown as a bar or as a pie, remembered per browser in localStorage when it
// is available. Storage is a convenience: every access is guarded and the bar is the default.

export type WeekShape = 'bar' | 'pie';
export const WEEK_SHAPES: readonly WeekShape[] = ['bar', 'pie'];

const KEY = 'qinqin.stats.weekShape';

/** The part of Storage this needs (tests pass a Map-backed stand-in). */
export interface ShapeStorage {
	getItem(key: string): string | null;
	setItem(key: string, value: string): void;
}

/** shapeStorage returns localStorage, or null where touching it throws. */
export function shapeStorage(): ShapeStorage | null {
	try {
		return typeof localStorage === 'undefined' ? null : localStorage;
	} catch {
		return null;
	}
}

/** loadWeekShape: the week chart shape kept on this device; bars when none is kept or storage refuses. */
export function loadWeekShape(storage: ShapeStorage | null): WeekShape {
	try {
		const raw = storage?.getItem(KEY);
		return WEEK_SHAPES.includes(raw as WeekShape) ? (raw as WeekShape) : 'bar';
	} catch {
		return 'bar';
	}
}

/** saveWeekShape: keeps the chosen week chart shape on this device (a refusal keeps it for this visit only). */
export function saveWeekShape(storage: ShapeStorage | null, shape: WeekShape): void {
	try {
		storage?.setItem(KEY, shape);
	} catch {
		// The choice still holds for this visit.
	}
}
