// A fake speech pack for the natural voice's end-to-end specs (plan 2026-12-09-kokoro-speech-pack.md, task F3): the
// shape of a real kokoro-ja pack (docs/contracts/speech/manifest.json: one model, a female and a male voice, a
// tokenizer, the nine naist-jdic files and the licence texts), written at test time from a few lines of text. Nothing
// in it is a model: the fake engine (server/cmd/qinqin-speech-fake) only checks that the files exist, and the server
// reads only the tokenizer, whose vocab is the hand-picked Japanese subset of docs/contracts/speech/kokoro.json (the
// real ids). Installed with `qinqin seed --packs`, the offline install path of Admin-data-packs.md, so no production
// route or recipe changes for the tests and nothing is downloaded. Node built-ins only.

import { createHash } from 'node:crypto';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..', '..', '..', '..');

/** The id of the real recipe, so Available to install lists it as installed. */
export const FAKE_SPEECH_PACK_ID = 'kokoro-ja';
export const FAKE_SPEECH_ATTRIBUTION = 'qinqin end-to-end tests (fake engine, no model)';
export const FAKE_SPEECH_LICENCE = 'CC0-1.0';

/** The naist-jdic files a Japanese pack has (manifest.json dictFiles). */
const DICT_FILES = [
	'metadata.json',
	'char_def.bin',
	'matrix.mtx',
	'dict.trie',
	'dict.vals',
	'dict.valsidx',
	'unk.bin',
	'dict.wordsidx',
	'dict.words'
];

interface PackFile {
	name: string;
	role: 'model' | 'voice' | 'tokenizer' | 'g2p-dict' | 'licence';
	voice?: 'female' | 'male';
	body: string;
}

/** The Japanese vocab of docs/contracts/speech/kokoro.json, as a tokenizer.json the server parses (model.vocab). */
function tokenizer(): string {
	const contract = JSON.parse(readFileSync(join(repoRoot, 'docs', 'contracts', 'speech', 'kokoro.json'), 'utf8')) as {
		jaVocab: Record<string, number>;
	};
	return `${JSON.stringify({ version: '1.0', model: { vocab: contract.jaVocab } })}\n`;
}

/**
 * writeFakeSpeechPack writes the pack into `root`/kokoro-ja (a directory `qinqin seed --packs root` installs) and
 * returns that directory. Every file is a short text; the manifest states each one's size and SHA-256.
 */
export function writeFakeSpeechPack(root: string): string {
	const dir = join(root, FAKE_SPEECH_PACK_ID);
	const placeholder = (what: string) =>
		`Placeholder ${what} of the qinqin end-to-end tests. Not a model; the fake speech engine only checks it exists.\n`;
	const files: PackFile[] = [
		{ name: 'model.onnx.txt', role: 'model', body: placeholder('model') },
		{ name: 'female.bin.txt', role: 'voice', voice: 'female', body: placeholder('female voice') },
		{ name: 'male.bin.txt', role: 'voice', voice: 'male', body: placeholder('male voice') },
		{ name: 'tokenizer.json', role: 'tokenizer', body: tokenizer() },
		...DICT_FILES.map((f): PackFile => ({
			name: `naist-jdic/${f}`,
			role: 'g2p-dict',
			body: placeholder(`dictionary file ${f}`)
		})),
		{
			name: 'LICENSE',
			role: 'licence',
			body: 'CC0-1.0: the placeholder files of this test pack are in the public domain.\n'
		}
	];
	mkdirSync(join(dir, 'naist-jdic'), { recursive: true });
	const listed = files.map((f) => {
		const bytes = Buffer.from(f.body, 'utf8');
		writeFileSync(join(dir, f.name), bytes);
		return {
			name: f.name,
			role: f.role,
			...(f.voice ? { voice: f.voice } : {}),
			bytes: bytes.length,
			sha256: createHash('sha256').update(bytes).digest('hex')
		};
	});
	const manifest = {
		id: FAKE_SPEECH_PACK_ID,
		name: 'Kokoro Japanese voice (test pack)',
		version: 'e2e-fake',
		type: 'speech',
		language: 'ja',
		license: FAKE_SPEECH_LICENCE,
		attribution: FAKE_SPEECH_ATTRIBUTION,
		notice: '',
		format: 'kokoro-onnx-1',
		files: listed
	};
	writeFileSync(join(dir, 'manifest.json'), `${JSON.stringify(manifest, null, 1)}\n`);
	return dir;
}
