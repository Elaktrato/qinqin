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

/** The XML outside its comments: each comment runs from "<!--" to the first "-->" after it. */
function withoutComments(xml: string): string {
	let out = '';
	let at = 0;
	for (let open = xml.indexOf('<!--'); open !== -1; open = xml.indexOf('<!--', at)) {
		out += xml.slice(at, open);
		const close = xml.indexOf('-->', open + 4);
		if (close === -1) return out;
		at = close + 3;
	}
	return out + xml.slice(at);
}

// Backups and device-to-device transfer (#581): from Android 12, android:allowBackup="false" only turns off cloud
// backup; device transfer still copies the app's data (saved server, widget counts, the WebView's session) unless the
// data extraction rules exclude it. Below Android 12 allowBackup="false" covers both.
describe('Android manifest backups', () => {
	const rules = withoutComments(
		readFileSync(new URL('../android/app/src/main/res/xml/data_extraction_rules.xml', import.meta.url), 'utf8')
	);
	const domains = [
		'root',
		'file',
		'database',
		'sharedpref',
		'external',
		'device_root',
		'device_file',
		'device_database',
		'device_sharedpref'
	];
	const section = (name: string) => new RegExp(`<${name}>([\\s\\S]*?)</${name}>`).exec(rules)?.[1] ?? '';

	it('keeps cloud backup off for older Android', () => {
		expect(xml).toMatch(/<application[^>]*android:allowBackup="false"/);
	});
	it('points at the data extraction rules', () => {
		expect(xml).toMatch(/<application[^>]*android:dataExtractionRules="@xml\/data_extraction_rules"/);
	});
	for (const name of ['cloud-backup', 'device-transfer']) {
		it(`excludes every domain from ${name} and includes nothing`, () => {
			const body = section(name);
			expect(body).not.toContain('<include');
			const excluded = [...body.matchAll(/<exclude domain="([a-z_]+)" path="\." \/>/g)].map((m) => m[1]);
			expect(excluded.sort()).toEqual([...domains].sort());
		});
	}
});
