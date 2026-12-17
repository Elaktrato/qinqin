// The saved sentences a dictation asks (GET /api/dictation/sentences, docs/contracts/dictation/README.md).

import { api } from '#lib/api/client.ts';
import type { SentenceSource } from '#lib/api/types.ts';

/** One saved sentence: its lowest id (the item), the entries it was saved for, its text and translation. */
export interface DictationSentence {
	id: number;
	entryIds: number[];
	text: string;
	translation: string;
	source?: SentenceSource;
}

/** listDictationSentences: the caller's saved sentences of the workspace's language, newest first. */
export async function listDictationSentences(workspaceId: number): Promise<DictationSentence[]> {
	const { sentences } = await api<{ sentences: DictationSentence[] }, 'GET /api/dictation/sentences'>(
		`/api/dictation/sentences?workspace=${workspaceId}`
	);
	return sentences;
}
