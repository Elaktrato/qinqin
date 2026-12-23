// Chinese text in a drill as the learner chose to read it (the workspace's `script` setting, lib/languages/hanScript.ts):
// the drill words are stored simplified and converted for display with the course's converter. Until the converter
// has loaded (or when it cannot load), the text shows as stored. Made by a component, so its effect lives with it.
import { scriptConverter } from '#lib/features/courses/courseScript.ts';
import { readHanScript } from '#lib/languages/hanScript.ts';

/** The workspace a drill shows its words for: its language and settings. */
export interface ScriptSource {
	language: string;
	settings?: Record<string, unknown> | null;
}

/** HanDisplay converts a drill's Chinese words for display; create it during component setup. */
export class HanDisplay {
	#convert = $state.raw<(text: string) => string>((text) => text);

	constructor(source: () => ScriptSource | null | undefined) {
		$effect(() => {
			const ws = source();
			const script = readHanScript(ws?.settings);
			const language = ws?.language ?? '';
			let live = true;
			void scriptConverter(language, script).then((convert) => {
				if (live) this.#convert = convert;
			});
			return () => {
				live = false;
			};
		});
	}

	/** The text in the learner's script. */
	text = (text: string): string => this.#convert(text);
}
