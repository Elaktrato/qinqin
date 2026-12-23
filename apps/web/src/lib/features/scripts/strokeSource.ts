// Where the Write mode's stroke data comes from (#62, Korean plan K10): the kana's from the server's Japanese stroke pack
// (KanjiVG), Hangul's from the trainer's own data (./hangulStrokes.ts), so its Write mode needs no pack.

import { hangulStrokeData } from './hangulStrokes';
import type { SystemId } from './types';

/** The bundled stroke data of a system's glyphs (raw, as the server serves it), or null when it comes from the server. */
export function bundledStrokes(system: SystemId): ((glyph: string) => unknown) | null {
	return system === 'hangul' ? hangulStrokeData : null;
}
