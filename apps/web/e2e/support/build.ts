// Builds what the suite runs against: the real qinqin binary with the built
// SPA embedded (as the Dockerfile and scripts/smoke-embed.sh do), and a
// template data directory holding the fixture packs and the admin user.
// Workers copy the template, so no worker ever seeds.

import { execFileSync } from 'node:child_process';
import { randomBytes } from 'node:crypto';
import { cpSync, existsSync, mkdirSync, mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));

export const webRoot = resolve(here, '..', '..');
export const repoRoot = resolve(webRoot, '..', '..');
export const fixturePacks = resolve(here, '..', 'fixtures', 'packs');
/** A small images pack only the offline pictures spec installs (#274). */
export const fixtureImages = resolve(here, '..', 'fixtures', 'images');
/** A small pitch-accent pack (#281) only the pitch-accent spec installs. */
export const fixturePitch = resolve(here, '..', 'fixtures', 'pitch');
/** A small JMdict-format pack of verbs and adjectives only the conjugation spec installs (#178). */
export const fixtureConjugation = resolve(here, '..', 'fixtures', 'conjugation');
/** Small CC-CEDICT and JMdict packs of nouns only the measure-word and counter spec installs (#179). */
export const fixtureCounters = resolve(here, '..', 'fixtures', 'counters');
/** Two small Russian packs, one meaning language each (English, German): the Russian workspace spec (#709). */
export const fixtureRussian = resolve(here, '..', 'fixtures', 'russian');
/** Two keyed Russian words of the Starter set and a small images pack for them: the Russian Starter specs (#724). */
export const fixtureRussianStarter = resolve(here, '..', 'fixtures', 'russian-starter');
/** Two keyed Portuguese words of the Starter set and a small images pack for them: the Portuguese Starter specs (#748). */
export const fixturePortugueseStarter = resolve(here, '..', 'fixtures', 'portuguese-starter');
/** Two keyed Korean words of the Starter set and a small images pack for them: the Korean Starter spec (#209). */
export const fixtureKoreanStarter = resolve(here, '..', 'fixtures', 'korean-starter');
/** Two keyed Spanish words of the Starter set and a small images pack for them: the Spanish Starter spec (#207). */
export const fixtureSpanishStarter = resolve(here, '..', 'fixtures', 'spanish-starter');
/** Russian words and a form index (lemma-forms) only the Russian Reader spec installs (#716). */
export const fixtureRussianReader = resolve(here, '..', 'fixtures', 'russian-reader');
/** The words and levels the Russian course spec fills ru-course from (#725). */
export const fixtureRussianCourse = resolve(here, '..', 'fixtures', 'russian-course');

/** Keyed Russian words and a deck pack of two theme decks only the theme decks specs install (#726). */
export const fixtureRussianDecks = resolve(here, '..', 'fixtures', 'russian-decks');

/**
 * Russian words in the shape of ru-words (grammar and tables, no meanings), their English and German meanings as one
 * meaning pack each and an English example: the Russian word page and cards specs (#721).
 */
export const fixtureRussianWords = resolve(here, '..', 'fixtures', 'russian-words');
/**
 * Portuguese words in the shape of pt-words (grammar, variety, IPA and tables, no meanings), their English and German
 * meanings as one meaning pack each and an English example: the Portuguese word page and cards specs (#745).
 */
export const fixturePortugueseWords = resolve(here, '..', 'fixtures', 'portuguese-words');
/** Two small European Portuguese packs, one meaning language each (English, German): the Portuguese workspace spec (#735). */
export const fixturePortuguese = resolve(here, '..', 'fixtures', 'portuguese');
/** The words and levels the Portuguese path and course screenshot specs fill pt-course from (#753). */
export const fixturePortugueseCourse = resolve(here, '..', 'fixtures', 'portuguese-course');
/** Portuguese words and a form index (lemma-forms) only the Portuguese Reader spec installs (#741). */
export const fixturePortugueseReader = resolve(here, '..', 'fixtures', 'portuguese-reader');
/** Two small Spanish packs, one meaning language each (English, German): the Spanish workspace spec (#207). */
export const fixtureSpanish = resolve(here, '..', 'fixtures', 'spanish');
/**
 * Spanish words in the shape of es-words (grammar, variety, IPA and tables, no meanings), their English and German
 * meanings as one meaning pack each and an English example: the Spanish word page, cards and drills specs (#207).
 */
export const fixtureSpanishWords = resolve(here, '..', 'fixtures', 'spanish-words');
/** The words and levels the Spanish path and course screenshot specs fill es-course from (#207). */
export const fixtureSpanishCourse = resolve(here, '..', 'fixtures', 'spanish-course');
/** Spanish words, a meaning pack and a form index (lemma-forms) the Spanish Reader and path specs install (#207). */
export const fixtureSpanishReader = resolve(here, '..', 'fixtures', 'spanish-reader');
/** Malay words and a form index (lemma-forms) only the Malay Reader spec installs (#210). */
export const fixtureMalayReader = resolve(here, '..', 'fixtures', 'malay-reader');
/** Korean words and a small lemmatizer table (lemma-rules) only the Korean Reader spec installs (#209). */
export const fixtureKoreanReader = resolve(here, '..', 'fixtures', 'korean-reader');
/** The words and levels the Korean path and course screenshot specs fill ko-course from (#209). */
export const fixtureKoreanCourse = resolve(here, '..', 'fixtures', 'korean-course');
/** Lithuanian words with their accents and a form index (lemma-forms) only the Lithuanian Reader spec installs (#206). */
export const fixtureLithuanianReader = resolve(here, '..', 'fixtures', 'lithuanian-reader');
/** The repository's bundled packs (plugins/data): the Portuguese Reader spec installs the real clitic rules, pt-lemma. */
export const bundledPacks = resolve(here, '..', '..', '..', '..', 'plugins', 'data');
/** A one-word French pack: a language no drill applies to (the practice spec without a drill). */
export const fixtureNoDrill = resolve(here, '..', 'fixtures', 'no-drill');

/** The admin of every e2e instance; the password exists only in the throw-away data directory. */
export const ADMIN = { username: 'e2e-admin', password: 'e2e-admin-Passw0rd!' } as const;

/**
 * The SPA build the binary embeds: apps/web/build, built afresh so the suite
 * never tests a stale build. QINQIN_E2E_REUSE_BUILD=1 reuses the existing one
 * (CI, which has just built it).
 */
function webBuild(): string {
	const build = join(webRoot, 'build');
	if (process.env.QINQIN_E2E_REUSE_BUILD === '1') {
		if (!existsSync(join(build, 'index.html')))
			throw new Error('QINQIN_E2E_REUSE_BUILD=1 but apps/web/build has no index.html');
		return build;
	}
	execFileSync('npm', ['run', 'build'], { cwd: webRoot, stdio: 'inherit' });
	return build;
}

/**
 * buildBinary copies server/ to a scratch directory, puts the SPA build where
 * go:embed expects it (internal/webdist/dist) and builds the binary there:
 * the worktree is not modified.
 */
export function buildBinary(work: string): string {
	const build = webBuild();
	const src = join(work, 'src');
	const bin = join(work, 'qinqin');
	try {
		// Skipped: a local data directory and a stale embed copy.
		const skip = new Set([
			join(repoRoot, 'server', 'data'),
			join(repoRoot, 'server', 'internal', 'webdist', 'dist')
		]);
		cpSync(join(repoRoot, 'server'), src, { recursive: true, filter: (path) => !skip.has(path) });
		rmSync(join(src, 'internal', 'webdist', 'dist'), { recursive: true, force: true });
		cpSync(build, join(src, 'internal', 'webdist', 'dist'), { recursive: true });
		execFileSync('go', ['build', '-trimpath', '-o', bin, './cmd/qinqin'], {
			cwd: src,
			stdio: 'inherit',
			env: { ...process.env, CGO_ENABLED: '0', GOFLAGS: '-buildvcs=false' }
		});
	} finally {
		rmSync(src, { recursive: true, force: true });
	}
	return bin;
}

/**
 * buildSpeechFake builds the test-only speech engine (server/cmd/qinqin-speech-fake, plan
 * 2026-12-09-kokoro-speech-pack.md task F3): it speaks the sidecar's protocol and answers every synth with a 0.5 s
 * sine, so the natural voice's specs run without a model. Nothing is embedded, so it builds from server/ in place.
 */
export function buildSpeechFake(work: string): string {
	const bin = join(work, 'qinqin-speech-fake');
	execFileSync('go', ['build', '-trimpath', '-o', bin, './cmd/qinqin-speech-fake'], {
		cwd: join(repoRoot, 'server'),
		stdio: 'inherit',
		env: { ...process.env, CGO_ENABLED: '0', GOFLAGS: '-buildvcs=false' }
	});
	return bin;
}

/**
 * A throw-away secret per test process: it seals the fake AI keys the
 * conversation spec stores, on a server that is deleted with the run.
 */
const AI_SECRET = randomBytes(32).toString('base64');

/** The environment every qinqin process of the suite gets: no network services, no proxy, no seed, the fake AI. */
export function serverEnv(packs: string): NodeJS.ProcessEnv {
	const env: NodeJS.ProcessEnv = {};
	for (const key of ['PATH', 'HOME', 'TMPDIR', 'GOCOVERDIR']) {
		if (process.env[key] !== undefined) env[key] = process.env[key];
	}
	return {
		...env,
		// No first-start seed: the template already holds the fixture packs.
		QINQIN_AUTO_SEED: '0',
		// An empty pack root: no bundled strokes or lemma packs are installed at start.
		QINQIN_PACKS: packs,
		// The fixture logs in through X-Forwarded-For (one address per test), so the
		// per-address sign-in limit never trips across tests.
		QINQIN_TRUSTED_PROXIES: '127.0.0.1',
		// The deterministic fake AI provider (server/internal/ai/fake.go): it never
		// touches the network. A learner without a stored key still sees "no key".
		QINQIN_AI_PROVIDER: 'fake',
		QINQIN_SECRET: AI_SECRET
	};
}

/**
 * makeTemplate seeds the fixture packs into a fresh data directory and adds
 * the admin. Takes well under a second (the full first-start seed takes minutes).
 * `packs` are other pack roots to seed instead, in order (the README gallery's bundled packs, e2e/readme).
 */
export function makeTemplate(bin: string, work: string, packs: string[] = [fixturePacks]): string {
	const data = join(work, 'template');
	const noPacks = join(work, 'no-packs');
	mkdirSync(noPacks, { recursive: true });
	const env = serverEnv(noPacks);
	for (const root of packs) execFileSync(bin, ['seed', '--data', data, '--packs', root], { env, stdio: 'pipe' });
	execFileSync(bin, ['adduser', '--data', data, '--username', ADMIN.username, '--admin'], {
		env: { ...env, QINQIN_PASSWORD: ADMIN.password },
		stdio: 'pipe'
	});
	return data;
}

export function scratchDir(prefix: string): string {
	return mkdtempSync(join(tmpdir(), prefix));
}
