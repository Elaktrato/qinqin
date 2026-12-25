import { profileOf } from '#lib/languages/profiles.ts';

/**
 * Default upload language: the workspace language when the reader reads its words (the profile's `wordCounts`:
 * Chinese, Japanese and the alphabetic languages with whole-word reading, Korean, German, Russian, Portuguese, Lithuanian, Malay, English, Italian and French), else detect from the
 * file.
 */
export function initialUploadLanguage(workspaceLanguage: string | null): string {
	const profile = profileOf(workspaceLanguage ?? '');
	return profile.wordCounts ? profile.code : '';
}
