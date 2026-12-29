import { readFileSync, readdirSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

// The home-screen widget and the app shortcuts (#468): the resources and the manifest. The widget's behaviour (the
// counts after a study session) is checked in the emulator job (e2e/suites/core.mjs); its Java in the unit tests.
const MAIN = new URL('../android/app/src/main/', import.meta.url);
const read = (path: string) => readFileSync(new URL(path, MAIN), 'utf8').replace(/<!--[\s\S]*?-->/g, '');
const manifest = read('AndroidManifest.xml');
const shortcuts = read('res/xml/shortcuts.xml');
const provider = read('res/xml/widget_study.xml');
const actions = read('java/qinqin/shell/ShellActions.java');

interface Strings {
	strings: Map<string, string>;
	plurals: Map<string, Map<string, string>>;
}

function strings(folder: string): Strings {
	const xml = read(`res/${folder}/strings.xml`);
	const out: Strings = { strings: new Map(), plurals: new Map() };
	for (const m of xml.matchAll(/<string name="([^"]+)">([^<]*)<\/string>/g)) out.strings.set(m[1], m[2]);
	for (const m of xml.matchAll(/<plurals name="([^"]+)">([\s\S]*?)<\/plurals>/g)) {
		const q = new Map<string, string>();
		for (const i of m[2].matchAll(/<item quantity="([a-z]+)">([^<]*)<\/item>/g)) q.set(i[1], i[2]);
		out.plurals.set(m[1], q);
	}
	return out;
}

const en = strings('values');
const languages = {
	de: strings('values-de'),
	ja: strings('values-ja'),
	'zh-Hans': strings('values-b+zh+Hans'),
	'zh-Hant': strings('values-b+zh+Hant'),
	es: strings('values-es'),
	hr: strings('values-hr'),
	ko: strings('values-ko'),
	lt: strings('values-lt'),
	ms: strings('values-ms'),
	fr: strings('values-fr'),
	it: strings('values-it'),
	pt: strings('values-pt'),
	ru: strings('values-ru')
};
/** The format arguments of an Android string, in order of appearance. */
const args = (s: string) => [...s.matchAll(/%(\d+\$)?[sd]/g)].map((m) => m[0]).sort();
const widgetKeys = [...en.strings.keys()].filter((k) => /^(widget_|shortcut_)/.test(k));
const widgetPlurals = [...en.plurals.keys()].filter((k) => k.startsWith('widget_'));

describe('the widget in the manifest', () => {
	it('is a provider of APPWIDGET_UPDATE with its info, redrawn on clock and zone changes', () => {
		const receiver = /<receiver\s+android:name="\.StudyWidget"[\s\S]*?<\/receiver>/.exec(manifest)?.[0] ?? '';
		expect(receiver).toContain('android:exported="true"');
		expect(receiver).toContain('android.appwidget.action.APPWIDGET_UPDATE');
		expect(receiver).toContain('android.intent.action.TIME_SET');
		expect(receiver).toContain('android.intent.action.TIMEZONE_CHANGED');
		expect(receiver).toContain('android:resource="@xml/widget_study"');
	});
	it('needs no new permission: no exact alarms, nothing fetched', () => {
		expect(manifest).not.toContain('SCHEDULE_EXACT_ALARM');
		expect(manifest).not.toContain('USE_EXACT_ALARM');
	});
});

describe('the widget provider info', () => {
	it('is resizable both ways, with a picker description and preview', () => {
		expect(provider).toContain('android:resizeMode="horizontal|vertical"');
		expect(provider).toContain('android:description="@string/widget_description"');
		expect(provider).toContain('android:previewLayout="@layout/widget_study_preview"');
		expect(provider).toContain('android:initialLayout="@layout/widget_study"');
	});
});

describe('the widget layouts', () => {
	const layouts = readdirSync(new URL('res/layout/', MAIN)).filter((f) => f.startsWith('widget_'));
	// RemoteViews inflates only these classes; anything else shows "Can't load widget".
	const allowed = new Set(['LinearLayout', 'FrameLayout', 'TextView', 'ImageView', 'Button', 'ImageButton']);
	it.each(layouts)('%s uses only views RemoteViews can show', (file) => {
		const tags = [...read(`res/layout/${file}`).matchAll(/<([A-Za-z.]+)[\s>]/g)].map((m) => m[1]);
		expect(tags.filter((t) => t !== 'xml' && !allowed.has(t))).toEqual([]);
	});
	it('the two live layouts have every view the code fills, the full one the two actions', () => {
		const ids = (file: string) =>
			new Set([...read(`res/layout/${file}`).matchAll(/android:id="@\+id\/([a-z_]+)"/g)].map((m) => m[1]));
		const common = ['widget_title', 'widget_counts', 'widget_due', 'widget_new', 'widget_streak'];
		const filled = [...common, 'widget_streak_label', 'widget_stale', 'widget_updated'];
		for (const file of ['widget_study.xml', 'widget_study_compact.xml']) {
			for (const id of filled) expect(ids(file), `${file} ${id}`).toContain(id);
		}
		expect(ids('widget_study.xml')).toContain('widget_look_up');
		expect(ids('widget_study.xml')).toContain('widget_add_word');
		expect(ids('widget_study_compact.xml')).not.toContain('widget_look_up');
	});
	it('draws no bitmap (Android 17 limits a widget’s bitmap memory)', () => {
		const drawables = readdirSync(new URL('res/drawable/', MAIN)).filter((f) => f.startsWith('widget_'));
		for (const f of drawables) expect(f.endsWith('.xml'), f).toBe(true);
	});
	it('has Day and Night colours', () => {
		const day = read('res/values/colors.xml');
		const night = read('res/values-night/colors.xml');
		for (const c of ['widget_background', 'widget_text', 'widget_muted', 'widget_accent']) {
			expect(day).toContain(`name="${c}"`);
			expect(night).toContain(`name="${c}"`);
		}
	});
});

describe('the app shortcuts', () => {
	const constant = (name: string) => new RegExp(`${name} = "([^"]+)"`).exec(actions)?.[1];
	it('Study, Look up and Add a word use ShellActions’ actions, then Change server', () => {
		const ids = [...shortcuts.matchAll(/android:shortcutId="([a-z_]+)"/g)].map((m) => m[1]);
		expect(ids).toEqual(['study', 'look_up', 'add_word', 'change_server']);
		const used = [...shortcuts.matchAll(/android:action="([^"]+)"/g)].map((m) => m[1]);
		expect(used).toEqual([
			constant('STUDY'),
			constant('LOOK_UP'),
			constant('ADD_WORD'),
			'qinqin.shell.CHANGE_SERVER'
		]);
	});
	it('Change server goes through an activity no other app can start (#424 review)', () => {
		const target = /android:shortcutId="change_server"[\s\S]*?android:targetClass="([^"]+)"/.exec(shortcuts)?.[1];
		expect(target).toBe('qinqin.shell.ChangeServerActivity');
		const decl = /<activity\s[^>]*android:name="\.ChangeServerActivity"[^>]*>/.exec(manifest)?.[0] ?? '';
		expect(decl).toContain('android:exported="false"');
		// MainActivity is exported: it must not act on the shortcut's action itself.
		expect(read('java/qinqin/shell/MainActivity.java')).not.toContain('CHANGE_SERVER');
	});
	it('every shortcut has an icon but Change server, and every label exists', () => {
		expect([...shortcuts.matchAll(/android:icon="@drawable\/(ic_shortcut_[a-z_]+)"/g)].map((m) => m[1])).toEqual([
			'ic_shortcut_study',
			'ic_shortcut_look_up',
			'ic_shortcut_add_word'
		]);
		for (const m of shortcuts.matchAll(/android:shortcutShortLabel="@string\/([a-z_]+)"/g))
			expect(en.strings.has(m[1]), m[1]).toBe(true);
	});
});

describe('the widget’s strings', () => {
	// The name in the widget picker (owner, 2026-12-13): "Today's study", not "Cards due". Android strings escape the
	// apostrophe (an unescaped one fails the build).
	it('names the widget Today’s study in each language', () => {
		const unescape = (s?: string) => s?.replace(/\\'/g, "'");
		expect(unescape(en.strings.get('widget_label'))).toBe("Today's study");
		expect(unescape(languages.de.strings.get('widget_label'))).toBe('Heute lernen');
		expect(unescape(languages.ja.strings.get('widget_label'))).toBe('今日の学習');
	});
	it.each(Object.entries(languages))('%s has every widget and shortcut string with the same arguments', (_, l) => {
		for (const k of widgetKeys) {
			expect(l.strings.has(k), k).toBe(true);
			expect(args(l.strings.get(k) ?? ''), k).toEqual(args(en.strings.get(k) ?? ''));
		}
	});
	it('German has one and other, Spanish one, many and other, Croatian one, few and other, Lithuanian and Russian one, few, many and other, French, Italian and Portuguese one, many and other, Japanese, Korean, Malay and Chinese other only, each with the count', () => {
		for (const k of widgetPlurals) {
			expect([...(languages.de.plurals.get(k)?.keys() ?? [])], k).toEqual(['one', 'other']);
			expect([...(languages.es.plurals.get(k)?.keys() ?? [])], k).toEqual(['one', 'many', 'other']);
			expect([...(languages.hr.plurals.get(k)?.keys() ?? [])], k).toEqual(['one', 'few', 'other']);
			expect([...(languages.ja.plurals.get(k)?.keys() ?? [])], k).toEqual(['other']);
			expect([...(languages.ko.plurals.get(k)?.keys() ?? [])], k).toEqual(['other']);
			expect([...(languages.lt.plurals.get(k)?.keys() ?? [])], k).toEqual(['one', 'few', 'many', 'other']);
			expect([...(languages.ms.plurals.get(k)?.keys() ?? [])], k).toEqual(['other']);
			for (const l of [languages.fr, languages.it, languages.pt])
				expect([...(l.plurals.get(k)?.keys() ?? [])], k).toEqual(['one', 'many', 'other']);
			expect([...(languages.ru.plurals.get(k)?.keys() ?? [])], k).toEqual(['one', 'few', 'many', 'other']);
			expect([...(languages['zh-Hans'].plurals.get(k)?.keys() ?? [])], k).toEqual(['other']);
			expect([...(languages['zh-Hant'].plurals.get(k)?.keys() ?? [])], k).toEqual(['other']);
			const counted = [...(en.plurals.get(k)?.values() ?? [])].some((v) => v.includes('%d'));
			for (const l of [
				languages.de,
				languages.es,
				languages.hr,
				languages.ja,
				languages.ko,
				languages.lt,
				languages.ms,
				languages.fr,
				languages.it,
				languages.pt,
				languages.ru,
				languages['zh-Hans'],
				languages['zh-Hant']
			])
				for (const v of l.plurals.get(k)?.values() ?? []) expect(v.includes('%d'), `${k}: ${v}`).toBe(counted);
		}
	});
});
