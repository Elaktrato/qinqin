import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { parseWatchOut, watchOutPath } from './watchOut';

const fixture = JSON.parse(
	readFileSync(resolve(__dirname, '../../../../../../docs/contracts/journal/watch-out.json'), 'utf8')
) as { reads: { name: string; raw: unknown; want: unknown }[] };

// docs/contracts/journal/watch-out.json (#375): how a client reads the watch-out answer.
describe('the watch-out answer', () => {
	for (const c of fixture.reads) {
		it(c.name, () => {
			expect(parseWatchOut(c.raw)).toEqual(c.want);
		});
	}

	it('asks for the point in the workspace', () => {
		expect(watchOutPath(7, 'ja-grammar', 'n4-you-ni')).toBe(
			'/api/journal/watch-out/ja-grammar/n4-you-ni?workspace=7'
		);
		expect(watchOutPath(7, 'a/b', 'c d')).toBe('/api/journal/watch-out/a%2Fb/c%20d?workspace=7');
	});
});
