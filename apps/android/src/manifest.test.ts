import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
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

// Google Play services' fonts provider (#770): AndroidX emoji2, which appcompat pulls in, registers
// EmojiCompatInitializer with androidx.startup's InitializationProvider. At start it loads the emoji font from Play
// services' fonts provider, and Android kills every app bound to that provider when Play services restarts (seen on
// the emulator: "depends on provider com.google.android.gms/.fonts.provider.FontsProvider in dying proc"). The shell
// draws no text with EmojiCompat (the WebView draws its own emoji), so the manifest removes the initializer and keeps
// the provider's other initializers. android-unit.yml checks the merged release manifest.
describe('Android manifest: no fonts provider at start', () => {
	const source = withoutComments(
		readFileSync(new URL('../android/app/src/main/AndroidManifest.xml', import.meta.url), 'utf8')
	);
	const provider =
		/<provider\s[^>]*android:name="androidx\.startup\.InitializationProvider"[^>]*>([\s\S]*?)<\/provider>/.exec(
			source
		);

	it('declares the tools namespace', () => {
		expect(source).toMatch(/<manifest[^>]*xmlns:tools="http:\/\/schemas\.android\.com\/tools"/);
	});
	it('merges into the startup provider instead of replacing it', () => {
		expect(provider?.[0]).toMatch(/<provider\s[^>]*tools:node="merge"/);
		expect(provider?.[0]).toMatch(/android:authorities="\$\{applicationId\}\.androidx-startup"/);
	});
	it('removes the emoji initializer', () => {
		expect(provider?.[1]).toMatch(
			/<meta-data\s+android:name="androidx\.emoji2\.text\.EmojiCompatInitializer"\s+tools:node="remove"\s*\/>/
		);
	});
	it('asks no font provider for a downloadable font', () => {
		const res = new URL('../android/app/src/main/', import.meta.url);
		const files = readdirSync(res, { recursive: true, withFileTypes: true })
			.filter((f) => f.isFile() && /\.(xml|java)$/.test(f.name))
			.map((f) => join(f.parentPath, f.name));
		const asking = files.filter((f) =>
			/fontProviderAuthority|FontRequest|FontsContract|EmojiCompat\b/.test(readFileSync(f, 'utf8'))
		);
		expect(asking).toEqual([]);
	});
});
