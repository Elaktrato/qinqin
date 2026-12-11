// Runs once per `playwright test`: the binary (built, or QINQIN_E2E_BINARY),
// the fake speech engine (built, or QINQIN_E2E_SPEECH_ENGINE) and the template
// data directory. Workers read them from the environment.

import { rmSync } from 'node:fs';
import { buildBinary, buildSpeechFake, makeTemplate, scratchDir } from './build';

export default async function globalSetup(): Promise<() => void> {
	const work = scratchDir('qinqin-e2e-');
	const cleanup = () => rmSync(work, { recursive: true, force: true });
	try {
		const bin = process.env.QINQIN_E2E_BINARY || buildBinary(work);
		process.env.QINQIN_E2E_BIN = bin;
		// Only the natural voice's servers get it (support/speech.ts); every other server has no speech engine.
		process.env.QINQIN_E2E_SPEECH_FAKE = process.env.QINQIN_E2E_SPEECH_ENGINE || buildSpeechFake(work);
		process.env.QINQIN_E2E_TEMPLATE = makeTemplate(bin, work);
		process.env.QINQIN_E2E_WORK = work;
	} catch (err) {
		cleanup();
		throw err;
	}
	return cleanup;
}
