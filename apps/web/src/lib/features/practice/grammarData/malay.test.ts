import { describe, expect, it } from 'vitest';
import { loadMalayDrills, parseMalayDrills } from './malay';
import ms from './ms.json';

const frame = (answer: string, wrong = ['x1', 'x2', 'x3']) => ({
	sentence: 'Ali ___ surat.',
	answer,
	wrong,
	english: 'e'
});
const file = (over: Record<string, unknown> = {}) => ({
	version: 1,
	license: 'CC-BY-SA-4.0',
	attribution: 'a',
	humanReviewed: false,
	language: 'ms',
	affixes: [{ root: 'baca', gloss: 'to read', frames: [frame('membaca'), frame('dibaca')] }],
	classifiers: ['orang', 'ekor', 'buah', 'biji'].map((word) => ({ word, counts: word })),
	counted: [{ noun: 'kucing', gloss: 'cat', classifiers: ['ekor'] }],
	...over
});

describe('parseMalayDrills', () => {
	it('reads the committed file', () => {
		const data = parseMalayDrills(ms);
		expect(data).not.toBeNull();
		expect(new Set(data!.roots.values()).size).toBe(100);
		expect(data!.counted.size).toBeGreaterThan(100);
		expect(data!.counted.get('kucing')?.classifiers[0]).toBe('ekor');
		expect(data!.roots.get('baca')?.root).toBe('baca');
	});

	it('finds a root by its prefixed forms, unless the form is a root of its own', () => {
		const data = parseMalayDrills(file())!;
		expect(data.roots.get('membaca')?.root).toBe('baca');
		expect(data.roots.get('dibaca')?.root).toBe('baca');
	});

	it('keeps a form that is a root of its own on that root, and drops a form two roots share', () => {
		const data = parseMalayDrills(
			file({
				affixes: [
					{ root: 'jalan', gloss: 'to walk', frames: [frame('berjalan')] },
					{ root: 'berjalan', gloss: 'walking', frames: [frame('xberjalan')] },
					{ root: 'ajar', gloss: 'to teach', frames: [frame('mengajar')] },
					{ root: 'kajar', gloss: 'k', frames: [frame('mengajar')] }
				]
			})
		)!;
		expect(data.roots.get('berjalan')?.root).toBe('berjalan');
		expect(data.roots.get('mengajar')).toBeUndefined();
		expect(data.roots.get('ajar')?.root).toBe('ajar');
	});

	it('refuses a file with a problem', () => {
		const bad = [
			file({ humanReviewed: true }),
			file({ language: 'id' }),
			file({ affixes: [{ root: 'baca', gloss: 'g', frames: [{ ...frame('membaca'), sentence: 'no gap' }] }] }),
			file({ affixes: [{ root: 'baca', gloss: 'g', frames: [frame('membaca', ['dibaca', 'dibaca', 'x'])] }] }),
			file({ affixes: [{ root: 'baca', gloss: 'g', frames: [frame('membaca', ['dibaca'])] }] }),
			file({ counted: [{ noun: 'kucing', gloss: 'cat', classifiers: ['helai'] }] }),
			file({ classifiers: [{ word: 'orang', counts: 'people' }] }),
			file({ counted: [{ noun: 'kucing', gloss: 'cat', classifiers: ['Ekor'] }] })
		];
		for (const b of bad) expect(parseMalayDrills(b)).toBeNull();
	});

	it('loads only for Malay', async () => {
		expect(await loadMalayDrills('ru')).toBeNull();
		expect(await loadMalayDrills('ms-MY')).not.toBeNull();
	});
});
