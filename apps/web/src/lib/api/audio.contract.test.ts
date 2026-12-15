import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/audio/api.json';
import { AudioCache } from '#lib/context/caches.ts';
import { answerWith, keys, members, requestOf, type Wire } from '#lib/testing/contract.ts';
import { getEntryAudio, resolveAudio, type AudioClip, type AudioResolution } from './audio';

// docs/contracts/audio/api.json (compared with a live server by contract_dictionary_test.go).
function checkResolution(r: Wire<AudioResolution>) {
	expect(keys(r)).toEqual(members<AudioResolution>({ terms: true, syllables: true }));
	const clips = [...r.terms, ...(r.syllables ?? []).flatMap((s) => s ?? [])];
	for (const c of clips)
		expect(keys(c)).toEqual(
			members<AudioClip>({ url: true, packId: true, license: true, attribution: true, source: true })
		);
}

describe('audio api.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('getEntryAudio() and resolveAudio() read unchanged', async () => {
		const entry: Wire<AudioResolution> = fx.entry.answer;
		const resolved: Wire<Record<string, AudioResolution>> = fx.resolve.answer;
		const fetchMock = answerWith(entry, resolved);
		expect(await getEntryAudio(new AudioCache(), 2)).toEqual(entry);
		expect(await resolveAudio(new AudioCache(), [1, 2])).toEqual(resolved);
		expect(requestOf(fetchMock, 0).url.pathname).toBe('/api/audio/entries/2');
		expect(requestOf(fetchMock, 1)).toMatchObject({ method: 'POST', body: { entryIds: [1, 2] } });
		checkResolution(entry);
		for (const r of Object.values(fx.resolve.answer)) checkResolution(r);
		// Each shape is shown: a term clip, a syllable slot with clips and one without.
		expect(fx.resolve.answer['1'].terms).toHaveLength(1);
		expect(fx.entry.answer.syllables).toEqual([expect.any(Array), null]);
	});
});
