// Stroke order from the kept stroke files (#455): the player asks the server first (lib/writing/strokeData.ts) and
// reads the device's copy when that fails for a network reason. The stroke file of a language holds the object
// `GET /hanzi/U<HEX>.json?lang=<language>` serves, byte for byte (docs/contracts/offline/README.md, line `k`).
import { primaryLanguage } from '#lib/languages/primary.ts';
import type { OfflineDB } from './db';

/**
 * offlineStroke: a character's stroke data from the kept stroke file of `lang` (its primary subtag: zh for zh-TW);
 * without a language, or when that file lacks it, from the only kept file. Null when none has it.
 */
export async function offlineStroke(db: OfflineDB, char: string, lang?: string): Promise<unknown> {
	const primary = primaryLanguage(lang ?? '');
	if (primary !== '') {
		const data = await db.stroke(primary, char);
		if (data !== undefined) return data;
	}
	const files = (await db.strokeFiles()).filter((f) => f.active !== null);
	if (files.length !== 1 || files[0].language === primary) return null;
	return (await db.stroke(files[0].language, char)) ?? null;
}
