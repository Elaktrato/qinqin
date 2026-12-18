/**
 * Default upload language: the workspace language when the reader supports it (Chinese, Japanese and the alphabetic
 * languages with whole-word reading: German), else detect from the file.
 */
export function initialUploadLanguage(workspaceLanguage: string | null): string {
	const primary = (workspaceLanguage ?? '').split(/[-_]/)[0].toLowerCase();
	return primary === 'zh' || primary === 'ja' || primary === 'de' ? primary : '';
}
