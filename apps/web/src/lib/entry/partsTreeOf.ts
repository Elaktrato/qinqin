// The Character board's parts tree (#361): the parts a character is built from and, under each, that part's own
// parts — two levels, from the installed components packs (#71) and the character universe (anatomyOf, #212). A part
// the dictionary has links to its entry; any other opens find by parts with it picked (there is no part page).

import { anatomyOf, meaningIndex } from '#lib/aids/anatomy.ts';
import { partsHref } from '#lib/radicals/url.ts';
import type { TreePart } from '#lib/ui/partsTree.ts';

/** partsTreeOf: the tree under `char` (empty when the packs do not split it). */
export function partsTreeOf(
	char: string,
	components: Readonly<Record<string, readonly string[]>>,
	universe: readonly { i: number; c: string; m?: string }[],
	radical?: string
): TreePart[] {
	const meanings = meaningIndex(universe);
	const ids = new Map(universe.map((row) => [row.c, row.i]));
	const href = (glyph: string): string => {
		const id = ids.get(glyph);
		return id === undefined ? partsHref({ p: [glyph] }) : `/entry/${id}`;
	};
	return anatomyOf(char, components, meanings, radical).map((part) => ({
		glyph: part.glyph,
		meaning: part.meaning,
		href: href(part.glyph),
		parts: anatomyOf(part.glyph, components, meanings).map((sub) => ({
			glyph: sub.glyph,
			meaning: sub.meaning,
			href: href(sub.glyph)
		}))
	}));
}
