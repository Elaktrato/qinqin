import { describe, expect, it } from 'vitest';
import { DEFAULT_VIDEO_PREFS, loadVideoPrefs, saveVideoPrefs } from './videoPrefs';

function memory(): {
	getItem(k: string): string | null;
	setItem(k: string, v: string): void;
	data: Map<string, string>;
} {
	const data = new Map<string, string>();
	return { data, getItem: (k) => data.get(k) ?? null, setItem: (k, v) => void data.set(k, v) };
}

describe('the study tools remembered on this device (#554)', () => {
	it('start at normal speed, no pause after lines, the second subtitle hidden', () => {
		expect(DEFAULT_VIDEO_PREFS).toEqual({ speed: 1, pauseAfter: false, showSecond: false });
		expect(loadVideoPrefs(memory())).toEqual(DEFAULT_VIDEO_PREFS);
		expect(loadVideoPrefs(null)).toEqual(DEFAULT_VIDEO_PREFS);
	});

	it('keep a change, member by member, and ignore what they do not know', () => {
		const s = memory();
		saveVideoPrefs(s, { speed: 0.75 });
		saveVideoPrefs(s, { pauseAfter: true });
		expect(loadVideoPrefs(s)).toEqual({ speed: 0.75, pauseAfter: true, showSecond: false });
		s.setItem('qinqin.video.prefs', JSON.stringify({ speed: 3, pauseAfter: 'yes', showSecond: true }));
		expect(loadVideoPrefs(s)).toEqual({ speed: 1, pauseAfter: false, showSecond: true });
		s.setItem('qinqin.video.prefs', '{');
		expect(loadVideoPrefs(s)).toEqual(DEFAULT_VIDEO_PREFS);
	});

	it('work where storage throws', () => {
		const broken = {
			getItem: () => {
				throw new Error('blocked');
			},
			setItem: () => {
				throw new Error('blocked');
			}
		};
		expect(loadVideoPrefs(broken)).toEqual(DEFAULT_VIDEO_PREFS);
		expect(() => saveVideoPrefs(broken, { speed: 0.5 })).not.toThrow();
	});
});
