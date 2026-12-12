import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

// The shell's permissions (#136): the speaking cards record in the WebView, which needs the microphone permission
// (asked at run time by Capacitor's BridgeWebChromeClient when the page first asks); the camera stays undeclared
// (the system camera app takes photos, see the manifest's comment).
const xml = readFileSync(new URL('../android/app/src/main/AndroidManifest.xml', import.meta.url), 'utf8').replace(
	/<!--[\s\S]*?-->/g,
	''
);
const permissions = [...xml.matchAll(/<uses-permission android:name="android\.permission\.([A-Z_]+)"/g)].map(
	(m) => m[1]
);

describe('Android manifest permissions', () => {
	it('declares the microphone for speaking practice', () => {
		expect(permissions).toContain('RECORD_AUDIO');
		expect(permissions).toContain('MODIFY_AUDIO_SETTINGS');
	});
	it('declares no camera and no storage permission', () => {
		expect(permissions).not.toContain('CAMERA');
		expect(permissions.filter((p) => /STORAGE|MEDIA_/.test(p))).toEqual([]);
	});
});
