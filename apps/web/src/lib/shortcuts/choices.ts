// Numbered answer choices (#306, scope `choice`): the keys choice.1–choice.5 pick the first five choices of
// a cloze card or a grammar question, with the learner's own keys.

import type { KeyEventLike } from './keys';
import { keyLabel } from './labels';

/** Choices beyond the fifth have no key. */
export const KEYED_CHOICES = 5;

interface Matcher {
	matches(id: string, e: KeyEventLike): boolean;
	keysOf(id: string): readonly string[];
}

/** choiceOfKey: the index of the choice a key press picks among `count`, or null. */
export function choiceOfKey(store: Matcher, e: KeyEventLike, count: number): number | null {
	for (let i = 0; i < Math.min(count, KEYED_CHOICES); i++) if (store.matches(`choice.${i + 1}`, e)) return i;
	return null;
}

/** choiceKey: the key of choice `index` (written form and label), or null. */
export function choiceKey(store: Matcher, index: number): { key: string; text: string } | null {
	if (index >= KEYED_CHOICES) return null;
	const key = store.keysOf(`choice.${index + 1}`)[0];
	return key === undefined ? null : { key, text: keyLabel(key).text };
}
