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
	it('declares Android 17’s local network permission and targets Android 17 (#459)', () => {
		// The first-run screen asks for it for a server on a private address (src/firstrun/localNetwork.ts).
		expect(permissions).toContain('ACCESS_LOCAL_NETWORK');
		const gradle = readFileSync(new URL('../android/variables.gradle', import.meta.url), 'utf8');
		expect(/targetSdkVersion = (\d+)/.exec(gradle)?.[1]).toBe('37');
	});
	it('the shell plugin asks for exactly that permission', () => {
		const java = (name: string) =>
			readFileSync(new URL(`../android/app/src/main/java/qinqin/shell/${name}.java`, import.meta.url), 'utf8');
		expect(java('LocalNetwork')).toContain('PERMISSION = "android.permission.ACCESS_LOCAL_NETWORK"');
		expect(java('ShellPlugin')).toContain('@Permission(strings = {LocalNetwork.PERMISSION}');
	});
	it('declares no camera and no storage permission', () => {
		expect(permissions).not.toContain('CAMERA');
		expect(permissions.filter((p) => /STORAGE|MEDIA_/.test(p))).toEqual([]);
	});
});
