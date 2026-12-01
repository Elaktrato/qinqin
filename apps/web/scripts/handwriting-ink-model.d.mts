// Types for handwriting-ink-model.mjs (a plain script shared by the fixture generator and tests).
export type Pt = { x: number; y: number };
export type Rnd = () => number;
export interface HandCharOptions {
	amp?: number;
	reverse?: number;
	shuffle?: boolean;
	join?: boolean;
	drop?: boolean;
}
export function mulberry32(seed: number): Rnd;
export function unitMedians(data: { medians: number[][][] }): Pt[][];
export function handChar(medians: readonly (readonly Pt[])[], rnd: Rnd, options?: HandCharOptions): Pt[][];
