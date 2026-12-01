// The reading ruler (#234): a band one line tall (horizontal text) or one line
// wide (vertical text, #150) behind the line being read in the reading column.
// DOM-free geometry; ReadingRuler.svelte measures and draws.

export interface Box {
	left: number;
	top: number;
	right: number;
	bottom: number;
}

export interface Band {
	left: number;
	top: number;
	width: number;
	height: number;
}

/** isVertical: a computed `writing-mode` that sets lines top to bottom. */
export function isVertical(writingMode: string): boolean {
	return writingMode.startsWith('vertical') || writingMode.startsWith('sideways');
}

/**
 * rulerBand: the band of the line whose glyphs are `glyphs`, in the
 * coordinates of `host` (the band's positioned parent), all boxes in viewport
 * coordinates. It spans the reading `column` along the line and is
 * `lineHeight` across it (at least the glyphs' own extent), centred on the
 * glyphs. Whole pixels.
 */
export function rulerBand(glyphs: Box, column: Box, host: Box, lineHeight: number, vertical: boolean): Band {
	if (vertical) {
		const size = Math.max(lineHeight, glyphs.right - glyphs.left);
		const centre = (glyphs.left + glyphs.right) / 2;
		return {
			left: Math.round(centre - size / 2 - host.left),
			top: Math.round(column.top - host.top),
			width: Math.round(size),
			height: Math.round(column.bottom - column.top)
		};
	}
	const size = Math.max(lineHeight, glyphs.bottom - glyphs.top);
	const centre = (glyphs.top + glyphs.bottom) / 2;
	return {
		left: Math.round(column.left - host.left),
		top: Math.round(centre - size / 2 - host.top),
		width: Math.round(column.right - column.left),
		height: Math.round(size)
	};
}
