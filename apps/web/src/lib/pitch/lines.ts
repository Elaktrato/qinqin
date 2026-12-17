// The pitch-accent line over the kana (#281, docs/contracts/aids/README.md "Pitch-accent lines"): from contract 128's
// served pattern (lib/pitch/answer.ts), which morae carry the line, where it drops, whether the particle after the word
// is high, and the text name a screen reader hears. Pure; the drawing is lib/aids/PitchAccentLine.svelte.
import { t } from '#lib/i18n/index.ts';
import type { PitchKind } from './pitch';

/** One mora of the line: its kana, whether the line runs over it, and whether the pitch drops after it. */
export interface PitchSlot {
	text: string;
	high: boolean;
	drop: boolean;
}

/** The line of one accent: its morae and the particle slot after the word. */
export interface PitchDrawing {
	morae: PitchSlot[];
	/** A following particle is high (heiban only): the line runs on past the word. */
	particleHigh: boolean;
}

/**
 * pitchLine reads the H/L letters of a pattern (one per mora and one for the particle) into the line; null when the
 * pattern does not fit the morae (a client draws nothing rather than a wrong line).
 */
export function pitchLine(morae: readonly string[], pattern: string): PitchDrawing | null {
	if (morae.length === 0 || pattern.length !== morae.length + 1 || !/^[HL]+$/.test(pattern)) return null;
	return {
		morae: morae.map((text, i) => ({
			text,
			high: pattern[i] === 'H',
			drop: pattern[i] === 'H' && pattern[i + 1] === 'L'
		})),
		particleHigh: pattern[morae.length] === 'H'
	};
}

const KIND_KEYS = {
	heiban: 'study.aids.pitch.kind.heiban',
	atamadaka: 'study.aids.pitch.kind.atamadaka',
	nakadaka: 'study.aids.pitch.kind.nakadaka',
	odaka: 'study.aids.pitch.kind.odaka'
} as const satisfies Record<PitchKind, string>;

/** pitchKindName is the name of a kind (heiban, ...), in the interface language. */
export function pitchKindName(kind: PitchKind): string {
	return t(KIND_KEYS[kind]);
}

/** pitchName is the text name of one accent of a reading: the reading in kana, the kind and the drop (and the tag). */
export function pitchName(reading: string, accent: { downstep: number; kind: PitchKind; tag?: string }): string {
	const args = {
		reading,
		kind: t(KIND_KEYS[accent.kind]),
		drop:
			accent.downstep === 0
				? t('study.aids.pitch.noDrop')
				: t('study.aids.pitch.dropAfter', { n: accent.downstep })
	};
	return accent.tag ? t('study.aids.pitch.nameTag', { ...args, tag: accent.tag }) : t('study.aids.pitch.name', args);
}
