import { describe, expect, it } from 'vitest';
import { pitchLine, pitchName } from './lines';
import { pattern } from './pitch';

// #281: the line a client draws over the kana from contract 128's pattern (docs/contracts/aids/README.md,
// "Pitch-accent lines").
const line = (morae: string[], downstep: number) => pitchLine(morae, pattern(morae.length, downstep)!.pattern);
const highs = (d: ReturnType<typeof pitchLine>) => d!.morae.map((m) => (m.high ? 'H' : 'L')).join('');
const drops = (d: ReturnType<typeof pitchLine>) => d!.morae.flatMap((m, i) => (m.drop ? [i + 1] : []));

describe('pitchLine (#281)', () => {
	it('heiban: low first mora, the line runs on to the particle, no drop', () => {
		const d = line(['さ', 'く', 'ら'], 0);
		expect(highs(d)).toBe('LHH');
		expect(drops(d)).toEqual([]);
		expect(d!.particleHigh).toBe(true);
	});

	it('atamadaka: the first mora high and the drop after it', () => {
		const d = line(['あ', 'め'], 1);
		expect(highs(d)).toBe('HL');
		expect(drops(d)).toEqual([1]);
		expect(d!.particleHigh).toBe(false);
	});

	it('nakadaka: the drop inside the word', () => {
		const d = line(['こ', 'こ', 'ろ'], 2);
		expect(highs(d)).toBe('LHL');
		expect(drops(d)).toEqual([2]);
		expect(d!.particleHigh).toBe(false);
	});

	it('odaka: the drop on the last mora, the particle low — the only difference from heiban', () => {
		const odaka = line(['は', 'し'], 2);
		const heiban = line(['は', 'し'], 0);
		expect(highs(odaka)).toBe(highs(heiban));
		expect(drops(odaka)).toEqual([2]);
		expect(drops(heiban)).toEqual([]);
		expect(odaka!.particleHigh).toBe(false);
		expect(heiban!.particleHigh).toBe(true);
	});

	it('keeps the morae as served (joined small kana)', () => {
		expect(line(['きょ', 'う'], 1)!.morae.map((m) => m.text)).toEqual(['きょ', 'う']);
	});

	it('draws nothing for a pattern that does not fit the morae', () => {
		expect(pitchLine(['は', 'し'], 'LH')).toBeNull();
		expect(pitchLine(['は', 'し'], 'LXL')).toBeNull();
		expect(pitchLine([], 'L')).toBeNull();
	});
});

describe('pitchName (#281)', () => {
	it('says the reading in kana, the kind and the drop', () => {
		expect(pitchName('はし', { downstep: 2, kind: 'odaka' })).toBe('Pitch of はし: odaka, drops after mora 2');
		expect(pitchName('さくら', { downstep: 0, kind: 'heiban' })).toBe('Pitch of さくら: heiban, no drop');
	});

	it('names the source tag when there is one', () => {
		expect(pitchName('いっぱい', { downstep: 1, kind: 'atamadaka', tag: '副' })).toBe(
			'Pitch of いっぱい (副): atamadaka, drops after mora 1'
		);
	});
});
