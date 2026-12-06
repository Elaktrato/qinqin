// One part of a PartsTree (#361): a glyph, its meaning and where it links, with its own parts (two levels drawn).
export interface TreePart {
	glyph: string;
	meaning?: string | null;
	href?: string;
	parts?: TreePart[];
}
