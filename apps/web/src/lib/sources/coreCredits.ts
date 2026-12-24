// Third-party material built into the app itself (not a pack, not a
// feature's own credit), shown under "Built into the app" on the Sources page. Licence
// names and copyright lines are taken from each package's own
// package.json/LICENSE; the licence texts listed ship under
// apps/web/static, copied verbatim from the packages. The stroke data is not
// built in: it is a pack on the server, credited from GET /api/stroke-packs
// (the Sources page's Stroke data section). The text sources
// the reader fetches from (not bundled) are credited here too: the reader
// is part of the app.

import type { SourceCredit } from './credits';
import { t, type MessageKey } from '#lib/i18n/index.ts';

/**
 * A credit whose own words (the notice; the licence where it is prose) are read in the interface language when
 * shown: getters, never a spread (a spread would read the catalogue while the module loads).
 */
function credit(base: SourceCredit, words: { notice: MessageKey; license?: MessageKey }): SourceCredit {
	Object.defineProperty(base, 'notice', { enumerable: true, get: () => t(words.notice) });
	const license = words.license;
	if (license !== undefined) Object.defineProperty(base, 'license', { enumerable: true, get: () => t(license) });
	return base;
}

function licenceText(name: string, path: string): { readonly label: string; path: string } {
	return {
		path,
		get label() {
			return t('sources.licenseText', { name });
		}
	};
}

export const coreCredits: SourceCredit[] = [
	credit(
		{
			name: 'hanzi-writer',
			url: 'https://github.com/chanind/hanzi-writer',
			license: 'MIT',
			attribution: 'Copyright (c) 2014 David Chanin'
		},
		{ notice: 'sources.core.hanziWriter' }
	),
	credit(
		{
			name: 'ts-fsrs',
			url: 'https://github.com/open-spaced-repetition/ts-fsrs',
			license: 'MIT',
			attribution: 'Copyright (c) 2026 Open Spaced Repetition'
		},
		{ notice: 'sources.core.tsFsrs' }
	),
	// The interface font (#97), bundled unmodified; its licence text ships
	// at static/FIGTREE-OFL.TXT (upstream OFL.txt, byte for byte).
	credit(
		{
			name: 'Figtree',
			url: 'https://github.com/erikdkennedy/figtree',
			license: 'OFL-1.1',
			attribution: 'Copyright 2022 The Figtree Project Authors',
			licenseTexts: [licenceText('OFL-1.1', '/FIGTREE-OFL.TXT')]
		},
		{ notice: 'sources.core.figtree' }
	),
	// The line icons (#98): Lucide shapes vendored as data
	// (lib/ui/icons/lucide.ts); the package LICENSE ships at
	// static/LUCIDE-LICENSE.TXT byte for byte (lib/ui/icons/lucide.test.ts).
	credit(
		{
			name: 'Lucide',
			url: 'https://lucide.dev',
			license: 'ISC AND MIT',
			attribution:
				'Copyright (c) 2026 Lucide Icons and Contributors; Copyright (c) 2013-present Cole Bemis (Feather)',
			licenseTexts: [licenceText('ISC AND MIT', '/LUCIDE-LICENSE.TXT')]
		},
		{ notice: 'sources.core.lucide' }
	),
	// The compiled-in fallback palette (#108): qinqin Day and Night paint
	// before the server's theme list arrives (lib/theme/fallback.ts). Its
	// licence text ships at static/QINQIN-LICENSE.TXT, the house theme
	// pack's LICENSE byte for byte (lib/theme/fallback.test.ts).
	credit(
		{
			name: 'qinqin themes',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 4.0',
			attribution: 'qinqin contributors, CC BY-SA 4.0',
			licenseTexts: [licenceText('CC BY-SA 4.0', '/QINQIN-LICENSE.TXT')]
		},
		{ notice: 'sources.core.qinqinThemes' }
	),
	// The Starter words (#214, #275): built into the server (server/internal/starter/sets), written for the project
	// under CC BY-SA 4.0 (the licence text is the themes' one above); reviewed by agents acting as teachers, not yet by a person.
	credit(
		{
			name: 'qinqin Starter words',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 4.0',
			attribution: 'qinqin contributors, CC BY-SA 4.0'
		},
		{ notice: 'sources.core.starterWords' }
	),
	// The graded readers (#231): built into the server (server/internal/library/sources/graded/texts), written for
	// the project under CC BY-SA 4.0; reviewed by agents acting as teachers, not yet by a person.
	credit(
		{
			name: 'qinqin graded readers',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 4.0',
			attribution: 'qinqin contributors, CC BY-SA 4.0'
		},
		{ notice: 'sources.core.gradedReaders' }
	),
	// The topic labels of words (#220): built into the server (server/internal/topics/labels), written for the
	// project and shared under CC BY-SA 4.0 (adapted from OpenMoji's groups, keyed to CC-CEDICT, JMdict and, for
	// Russian (#723), OpenRussian, for Portuguese (#747), English Wiktionary); the licence name links to the legal code.
	credit(
		{
			name: 'qinqin topic labels',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 4.0',
			attribution:
				'qinqin contributors, CC BY-SA 4.0; from CC-CEDICT, JMdict (EDRDG), OpenRussian, English Wiktionary and OpenMoji, each CC BY-SA 4.0'
		},
		{ notice: 'sources.core.topicLabels' }
	),
	// The Korean topic labels (#209, server/internal/topics/labels/ko.json): adapted from the Basic Korean Dictionary's
	// semantic categories, so under its licence, CC BY-SA 2.0 KR, and credited apart; suggested labels, checked in samples by agents acting as Korean teachers, not by a person.
	credit(
		{
			name: 'qinqin Korean topic labels',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 2.0 KR',
			attribution:
				'qinqin contributors, CC BY-SA 2.0 KR; adapted from the Basic Korean Dictionary (한국어기초사전, National Institute of Korean Language), CC BY-SA 2.0 KR'
		},
		{ notice: 'sources.core.topicLabelsKo' }
	),
	credit(
		{
			name: 'uqr',
			url: 'https://github.com/unjs/uqr',
			license: 'MIT',
			attribution: 'Copyright (c) Project Nayuki; Copyright (c) 2023 Anthony Fu',
			licenseTexts: [licenceText('MIT', '/UQR-LICENSE.TXT')]
		},
		{ notice: 'sources.core.uqr' }
	),
	// The reader (a core feature since v0.4.0; these were its plugin credits,
	// unchanged).
	credit(
		{ name: 'Aozora Bunko', url: 'https://www.aozora.gr.jp/', lang: 'ja' },
		{ notice: 'sources.core.aozora', license: 'sources.core.aozoraLicense' }
	),
	credit(
		{ name: 'Project Gutenberg', url: 'https://www.gutenberg.org/' },
		{ notice: 'sources.core.gutenberg', license: 'sources.core.gutenbergLicense' }
	),
	credit(
		{
			name: 'opencc-js',
			url: 'https://github.com/nk2028/opencc-js',
			license: 'MIT AND Apache-2.0',
			licenseTexts: [
				licenceText('MIT', '/OPENCC-JS-LICENSE.TXT'),
				licenceText('Apache-2.0', '/OPENCC-APACHE-2.0.TXT')
			]
		},
		{ notice: 'sources.core.opencc' }
	),
	// PDFs in the Reader (#469): pdf.js and the parts of its package the app ships (scripts/pdfjs.mjs), each licence
	// text copied verbatim from pdfjs-dist (tests/repo/thirdPartyLicenses.test.ts).
	credit(
		{
			name: 'pdf.js',
			url: 'https://github.com/mozilla/pdf.js',
			license: 'Apache-2.0 AND BSD-3-Clause AND BSD-2-Clause',
			attribution:
				'Copyright 2026 Mozilla Foundation; Copyright 1990-2009 Adobe Systems Incorporated; Copyright 2014 The PDFium Authors; Copyright (c) 2002-2014, Universite catholique de Louvain (UCL), Belgium',
			licenseTexts: [
				licenceText('Apache-2.0 (pdf.js)', '/PDFJS-LICENSE.TXT'),
				licenceText('BSD-3-Clause (CMaps)', '/PDFJS-CMAPS-LICENSE.TXT'),
				licenceText('BSD-3-Clause (JBIG2)', '/PDFIUM-JBIG2-LICENSE.TXT'),
				licenceText('BSD-2-Clause (OpenJPEG)', '/OPENJPEG-LICENSE.TXT'),
				licenceText('BSD-2-Clause (pdf.js OpenJPEG)', '/PDFJS-OPENJPEG-LICENSE.TXT')
			]
		},
		{ notice: 'sources.core.pdfjs' }
	)
];

/**
 * The natural voice's models and the code that runs them (docs/sources.md "Speech packs (natural voice)", LICENSING.md),
 * shown in the Sources page's Natural voice section, not under "Built into the app": the speech front ends are part of
 * the server, the engine part of its Docker image, and the models are packs an administrator installs. Copyright lines
 * are quoted from the licence texts committed in server/internal/speech/frontend/, server/internal/fetchpack/licences/,
 * speech-engine/licences/ and speech-engine/THIRD-PARTY.md.
 */
export const speechCredits: SourceCredit[] = [
	credit(
		{
			name: 'Kokoro-82M',
			url: 'https://huggingface.co/hexgrad/Kokoro-82M',
			license: 'Apache-2.0',
			attribution: 'hexgrad; ONNX conversion by onnx-community'
		},
		{ notice: 'sources.speech.credit.kokoro' }
	),
	credit(
		{
			name: 'misaki',
			url: 'https://github.com/hexgrad/misaki',
			license: 'Apache-2.0',
			attribution: 'Copyright hexgrad'
		},
		{ notice: 'sources.speech.credit.misaki' }
	),
	credit(
		{
			name: 'PaddleSpeech',
			url: 'https://github.com/PaddlePaddle/PaddleSpeech',
			license: 'Apache-2.0',
			attribution: 'Copyright (c) 2021 PaddlePaddle Authors'
		},
		{ notice: 'sources.speech.credit.paddleSpeech' }
	),
	credit(
		{
			name: 'cutlet',
			url: 'https://github.com/polm/cutlet',
			license: 'MIT',
			attribution: "Copyright (c) 2020 Paul O'Leary McCann"
		},
		{ notice: 'sources.speech.credit.cutlet' }
	),
	credit(
		{
			name: 'jpreprocess',
			url: 'https://github.com/jpreprocess/jpreprocess',
			license: 'BSD-3-Clause',
			attribution: 'Copyright (c) 2022 by JPreprocess Team'
		},
		{ notice: 'sources.speech.credit.jpreprocess' }
	),
	credit(
		{
			name: 'naist-jdic',
			license: 'BSD-3-Clause',
			attribution: 'Copyright (c) 2009, Nara Institute of Science and Technology, Japan'
		},
		{ notice: 'sources.speech.credit.naistJdic' }
	),
	credit(
		{
			name: 'espeak-ng',
			url: 'https://github.com/espeak-ng/espeak-ng',
			license: 'GPL-3.0-or-later',
			attribution: 'Copyright (C) 2005 to 2013 by Jonathan Duddington; Copyright (C) 2013-2017 Reece H. Dunn'
		},
		{ notice: 'sources.speech.credit.espeakNg' }
	),
	credit(
		{
			name: 'ONNX Runtime',
			url: 'https://github.com/microsoft/onnxruntime',
			license: 'MIT',
			attribution: 'Copyright (c) Microsoft Corporation'
		},
		{ notice: 'sources.speech.credit.onnxRuntime' }
	),
	credit(
		{
			name: 'ort',
			url: 'https://github.com/pykeio/ort',
			license: 'MIT OR Apache-2.0',
			attribution: 'Copyright (c) 2023-2026 pyke.io'
		},
		{ notice: 'sources.speech.credit.ort' }
	)
];
