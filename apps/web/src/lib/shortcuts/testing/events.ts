// Key events of docs/contracts/shortcuts/shortcuts.json as the matcher reads them (tests only).

export interface FixtureEvent {
	key: string;
	code: string;
	alt?: boolean;
	ctrl?: boolean;
	meta?: boolean;
	shift?: boolean;
	repeat?: boolean;
	composing?: boolean;
	defaultPrevented?: boolean;
}

/** A key event of the shortcuts fixture as the matcher reads it (tests only). */
export function eventOf(e: FixtureEvent, inField = false) {
	return {
		key: e.key,
		code: e.code,
		altKey: e.alt ?? false,
		ctrlKey: e.ctrl ?? false,
		metaKey: e.meta ?? false,
		shiftKey: e.shift ?? false,
		repeat: e.repeat ?? false,
		isComposing: e.composing ?? false,
		defaultPrevented: e.defaultPrevented ?? false,
		target: inField ? { tagName: 'INPUT', type: 'text', isContentEditable: false } : null
	};
}
