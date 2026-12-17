// The study modal's one opener (the study modal design, 4.6): every "Study"
// button of the session calls show(); the root layout renders the modal while
// `open`. Per session (record 0009), so a sign-out closes it.

import type { FocusSource } from '../session/focusPlan';

/** What the modal shows when it opens: its main view, or the focus view (#76) on a source. */
export type StudyModalView = { kind: 'main' } | { kind: 'focus'; source: FocusSource };

export interface ShowOptions {
	/** Open on the focus view (#76) with this source: the mastery map and the home widget. */
	focus?: FocusSource;
}

/** Whether the study modal is open and which view it shows; one per session. */
export class StudyModalState {
	#open = $state(false);
	#view = $state<StudyModalView>({ kind: 'main' });

	get open(): boolean {
		return this.#open;
	}

	/** The view asked for by the last show(); every plain show() is the main view. */
	get view(): StudyModalView {
		return this.#view;
	}

	show(options: ShowOptions = {}): void {
		this.#view = options.focus === undefined ? { kind: 'main' } : { kind: 'focus', source: options.focus };
		this.#open = true;
	}

	hide(): void {
		this.#open = false;
	}
}
