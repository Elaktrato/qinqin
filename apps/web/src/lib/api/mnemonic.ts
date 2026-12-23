// Leech rescue's memory hook (docs/contracts/study/README.md, "Leech rescue"): POST /api/entries/{id}/mnemonic has
// the learner's AI provider write a short mnemonic for a dictionary entry. Nothing is stored; the learner may keep it
// as their note on the entry (lib/notes).

import { api } from './client';

export interface MemoryHook {
	provider: string;
	model: string;
	text: string;
}

/** writeMemoryHook: a memory hook for entry `entryId`, written in `explanationLanguage` (English for 'en'). */
export function writeMemoryHook(entryId: number, explanationLanguage: string): Promise<MemoryHook> {
	return api<MemoryHook, 'POST /api/entries/{id}/mnemonic'>(`/api/entries/${entryId}/mnemonic`, {
		method: 'POST',
		body: explanationLanguage === 'en' ? {} : { explanationLanguage }
	});
}
