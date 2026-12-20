import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

// The app's updater (#731) lives in its own source folder (android/app/src/updater/), which Gradle adds only while the
// updater is on: a build made with -PqinqinUpdater=off (a Play Store or F-Droid build) has no updater code, no
// REQUEST_INSTALL_PACKAGES permission and no install receiver. The emulator job builds the store variant and checks
// its merged manifest; this guards the wiring that makes that possible.
const read = (path: string) => readFileSync(new URL(`../android/app/${path}`, import.meta.url), 'utf8');
const noComments = (xml: string) => xml.replace(/<!--[\s\S]*?-->/g, '');

describe('the updater is a part a build can leave out', () => {
	it('the main manifest has neither the permission nor the receiver', () => {
		const main = noComments(read('src/main/AndroidManifest.xml'));
		expect(main).not.toContain('REQUEST_INSTALL_PACKAGES');
		expect(main).not.toContain('InstallReceiver');
	});

	it('the updater’s manifest has both, the receiver not exported', () => {
		const updater = noComments(read('src/updater/AndroidManifest.xml'));
		expect(updater).toContain('<uses-permission android:name="android.permission.REQUEST_INSTALL_PACKAGES" />');
		expect(updater).toMatch(
			/<receiver android:name="qinqin\.shell\.update\.InstallReceiver" android:exported="false" \/>/
		);
	});

	it('Gradle adds the folder, its tests and its manifest only while the updater is on', () => {
		const gradle = read('build.gradle');
		expect(gradle).toContain("def updaterOn = (findProperty('qinqinUpdater') ?: 'on').toString() != 'off'");
		const block = gradle.slice(gradle.indexOf('if (updaterOn) {'));
		for (const line of [
			"main.java.srcDirs += 'src/updater/java'",
			"test.java.srcDirs += 'src/testUpdater/java'",
			"debug.manifest.srcFile 'src/updater/AndroidManifest.xml'",
			"release.manifest.srcFile 'src/updater/AndroidManifest.xml'",
			"minified.manifest.srcFile 'src/updater/AndroidManifest.xml'"
		])
			expect(block).toContain(line);
		expect(gradle.split("'src/updater/java'").length).toBe(2);
	});

	it('a release build never names a test feed', () => {
		const gradle = read('build.gradle');
		const release = gradle.slice(gradle.indexOf('        release {'), gradle.indexOf('        minified {'));
		expect(release).toContain(`buildConfigField "String", "UPDATE_TEST_FEED", '""'`);
	});

	it('MainActivity reaches the plugin only by name, so the shell compiles without it', () => {
		const activity = read('src/main/java/qinqin/shell/MainActivity.java');
		expect(activity).toContain('Class.forName("qinqin.shell.update.UpdatePlugin")');
		expect(activity).not.toMatch(/import qinqin\.shell\.update/);
		const plugin = read('src/updater/java/qinqin/shell/update/UpdatePlugin.java');
		expect(plugin).toContain('@CapacitorPlugin(name = "QinqinUpdate")');
	});

	it('the pinned release certificate is the one in release-fingerprint.txt', () => {
		const pin = readFileSync(new URL('../release-fingerprint.txt', import.meta.url), 'utf8')
			.split('\n')
			.map((l) => l.trim())
			.filter((l) => l && !l.startsWith('#'));
		expect(pin).toHaveLength(1);
		expect(pin[0]).toMatch(/^[0-9a-f]{64}$/);
		expect(read('build.gradle')).toContain("file('../../release-fingerprint.txt')");
	});
});
