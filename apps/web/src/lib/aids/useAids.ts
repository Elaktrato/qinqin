// The visual aids a component sees: the signed-in workspace's switches and the tone colours of the painted
// theme. Outside an app context or signed out (a test, the sources page) every aid is off, so a component
// that draws an aid never needs a session. Call it while the component is initialised (it reads the context).

import { existingApp } from '#lib/context/context.ts';
import { fallbackTheme } from '#lib/theme/fallback.ts';
import { roleStyle } from './diagrams';
import { toneColors } from './tones';
import { NO_AIDS, readVisualAids, type VisualAids } from './visualAids';
import type { PictureCache } from './pictures';
import type { PitchCache } from '#lib/pitch/cache.ts';

export interface VisualAidsView {
	/** The switches (reactive: reads the current workspace's settings). */
	readonly aids: VisualAids;
	/** `--tone-1: #...; ...` for the painted theme, to put on the element that holds tone-coloured text. */
	readonly toneStyle: string;
	/** `--role-subject-bg: #...; ...` for the painted theme, for a grammar diagram (#276). */
	readonly roleStyle: string;
	/** The session's picture cache, or null without a session. */
	readonly pictures: PictureCache | null;
	/** The session's pitch-accent cache (#281), or null without a session. */
	readonly pitch: PitchCache | null;
}

/** The visual aids a component sees; all off outside a session. Call it during component init. */
export function useVisualAids(): VisualAidsView {
	const app = existingApp();
	return {
		get aids(): VisualAids {
			const session = app?.session;
			return session ? readVisualAids(session.workspaces.current?.settings) : NO_AIDS;
		},
		get toneStyle(): string {
			if (!app) return '';
			const current = app.theme.current;
			const theme = app.theme.themeOf(current.theme) ?? fallbackTheme(current.slot);
			return toneColors(theme.colors)
				.map((color, i) => `--tone-${i + 1}:${color}`)
				.join(';');
		},
		get roleStyle(): string {
			if (!app) return '';
			const current = app.theme.current;
			return roleStyle((app.theme.themeOf(current.theme) ?? fallbackTheme(current.slot)).colors);
		},
		get pictures(): PictureCache | null {
			return app?.session?.caches.pictures ?? null;
		},
		get pitch(): PitchCache | null {
			return app?.session?.caches.pitch ?? null;
		}
	};
}
