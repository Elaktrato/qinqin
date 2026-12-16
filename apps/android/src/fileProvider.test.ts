import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

// The FileProvider shares only the camera capture's folder (getExternalFilesDir(Pictures)), never the whole shared
// storage root or the cache, as the Capacitor template's paths did.
// Comments are dropped until none is left, so a comment cut in two by the first pass cannot leave a tag behind.
function withoutComments(text: string): string {
	let out = text;
	for (let before = ''; before !== out;) {
		before = out;
		out = out.replace(/<!--[\s\S]*?-->/g, '');
	}
	return out;
}
const xml = withoutComments(
	readFileSync(new URL('../android/app/src/main/res/xml/file_paths.xml', import.meta.url), 'utf8')
);

describe('FileProvider paths', () => {
	it('list only the camera capture folder', () => {
		const paths = [...xml.matchAll(/<([a-z-]+-path)\b([^>]*)>/g)].map(
			(m) => `${m[1]} ${/\bpath="([^"]*)"/.exec(m[2])?.[1] ?? ''}`
		);
		expect(paths).toEqual(['external-files-path Pictures/']);
	});
});
