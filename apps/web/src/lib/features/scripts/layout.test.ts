import { describe, expect, it } from 'vitest';
import { readLayout, writeLayout } from './layout';

function memory(): Storage {
	const m = new Map<string, string>();
	return {
		get length() {
			return m.size;
		},
		clear: () => m.clear(),
		getItem: (k) => m.get(k) ?? null,
		key: (n) => [...m.keys()][n] ?? null,
		removeItem: (k) => void m.delete(k),
		setItem: (k, v) => void m.set(k, v)
	};
}

describe('the Type mode keyboard layout (#711)', () => {
	it('is standard until the phonetic one is chosen, per workspace', () => {
		const s = memory();
		expect(readLayout(s, 7)).toBe('standard');
		writeLayout(s, 7, 'phonetic');
		expect(readLayout(s, 7)).toBe('phonetic');
		expect(readLayout(s, 8)).toBe('standard');
		writeLayout(s, 7, 'standard');
		expect(s.length).toBe(0);
	});

	it('works without storage', () => {
		expect(readLayout(null, 7)).toBe('standard');
		expect(() => writeLayout(null, 7, 'phonetic')).not.toThrow();
		const broken = memory();
		broken.getItem = () => {
			throw new Error('blocked');
		};
		expect(readLayout(broken, 7)).toBe('standard');
	});
});
