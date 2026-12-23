// The app-wide hanzi font (#97, design §8): `appearance.hanziFont` becomes one
// stack per script on :root; hanzi.css lets every element that carries a study
// `lang` pick its script's stack as --font-hanzi and sets study text in it.
// Russian study text (#713) is set in --font-cyrl, the Cyrillic sans: the hanzi
// font is a CJK choice, and OpenDyslexic, which has Cyrillic letters, does not
// place the stress mark, so the Latin reading font does not reach it either.
// IPA readings (#739) are set in --font-ipa, the IPA face, whatever the choices:
// neither the interface font nor the Latin reading fonts have every IPA letter.

import { cyrillicStack, hanziStack, ipaStack, type HanziFace, type InstalledFaces } from './hanzi';

export interface HanziVars {
	'--font-hanzi-hans': string;
	'--font-hanzi-hant': string;
	'--font-hanzi-jpan': string;
	'--font-cyrl': string;
	'--font-ipa': string;
}

/** hanziVars: the stacks of the chosen face for simplified, traditional and Japanese text, Russian text's and IPA's. */
export function hanziVars(face: HanziFace, installed: InstalledFaces): HanziVars {
	return {
		'--font-hanzi-hans': hanziStack(face, 'zh-Hans', installed),
		'--font-hanzi-hant': hanziStack(face, 'zh-Hant', installed),
		'--font-hanzi-jpan': hanziStack(face, 'ja', installed),
		'--font-cyrl': cyrillicStack('sans', installed),
		'--font-ipa': ipaStack(installed)
	};
}

/** Sets the hanzi font stacks on the root element. */
export function applyHanziVars(vars: HanziVars, root: HTMLElement): void {
	for (const [name, value] of Object.entries(vars)) root.style.setProperty(name, value);
}
