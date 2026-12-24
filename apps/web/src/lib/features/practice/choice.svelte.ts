// The pick of a choose question (the grammar drills' one-of-four questions). The question component stays mounted
// across items, so a pick counts only for the item it was made on, and only once.
import type { DrillQuestionProps } from './types';

/** What a choose question shows and does: the item's pick, whether the item is done, and the pick itself. */
export interface ItemChoice {
	/** The choice picked on the current item, or null. */
	readonly picked: string | null;
	/** The item is answered, here or before (`answered`). */
	readonly done: boolean;
	/** pick answers the item with `choice`: Good (3) when it is right, else Again (1); `extra.given` is the choice. */
	pick(choice: string): void;
}

/** itemChoice keeps a choose question's pick; `props` reads the component's current props. */
export function itemChoice(
	props: () => Pick<DrillQuestionProps, 'item' | 'answered' | 'onAnswer'>,
	isRight: (choice: string) => boolean
): ItemChoice {
	let chosen = $state<{ key: string; choice: string } | null>(null);
	const picked = $derived(chosen !== null && chosen.key === props().item.key ? chosen.choice : null);
	const done = $derived(props().answered || picked !== null);
	return {
		get picked() {
			return picked;
		},
		get done() {
			return done;
		},
		pick(choice: string): void {
			const { item, answered, onAnswer } = props();
			if (answered || picked !== null) return;
			chosen = { key: item.key, choice };
			onAnswer({ mode: 'choose', grade: isRight(choice) ? 3 : 1, extra: { given: choice } });
		}
	};
}
