import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

// The FileProvider shares only the camera capture's folder (getExternalFilesDir(Pictures)), never the whole shared
// storage root or the cache, as the Capacitor template's paths did.
const xml = readFileSync(new URL('../android/app/src/main/res/xml/file_paths.xml', import.meta.url), 'utf8').replace(
	/<!--[\s\S]*?-->/g,
	''
);

describe('FileProvider paths', () => {
	it('list only the camera capture folder', () => {
		const paths = [...xml.matchAll(/<([a-z-]+-path)\b([^>]*)>/g)].map(
			(m) => `${m[1]} ${/\bpath="([^"]*)"/.exec(m[2])?.[1] ?? ''}`
		);
		expect(paths).toEqual(['external-files-path Pictures/']);
	});
});
