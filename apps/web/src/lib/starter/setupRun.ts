// Setup's writes (#368): each SetupWrite done the way its Settings screen does it, so Setup and the starter flow
// leave the same rows behind. The dependencies are injected (setupRun.test.ts); setupDeps() wires the real ones.
import type { Scheme, Workspace } from '#lib/api/types.ts';
import { newUlid } from '#lib/events/ulid.ts';
import { PRIMARY_GOAL, planGoalsEdit } from '#lib/goals/goals.ts';
import { newMarks, nonEmptyLevels, rangeEntries, scopeLabel } from '#lib/placement/declare.ts';
import { declarableSchemes, loadSchemeLevels, type SchemeLevels } from '#lib/placement/levels.ts';
import { DEFAULT_TIME } from '#lib/reminders/settings.ts';
import type { KnownBatch } from '#lib/studycore/knownMarks.ts';
import type { OptInKind } from '#lib/studycore/types.ts';
import type { AppearanceChange } from '#lib/theme/appearance.ts';
import type { SetupWrite } from './setup';

export interface SetupDeps {
	createWorkspace(language: string): Promise<Workspace>;
	/** Whether a workspace holds nothing yet: no card, deck, review, known mark, course event or library book. */
	workspaceUnused(workspace: number): Promise<boolean>;
	/** Deletes a workspace (one of a language not picked, holding nothing). */
	deleteWorkspace(workspace: number): Promise<void>;
	/** Stores the account's interface language and reloads the app in it (false: it could not switch here). */
	setAppLanguage(language: string): Promise<boolean>;
	/** The declarable schemes of a language, the first one's levels. */
	levelsOf(language: string): Promise<{ scheme: Scheme; data: SchemeLevels } | null>;
	knownIds(workspace: number): Promise<ReadonlySet<number>>;
	setKnown(workspace: number, ids: readonly number[], batch: KnownBatch): Promise<void>;
	/** Notes on the workspace that Setup asked where it starts (the workspace-settings key START_ASKED_KEY). */
	markStartAsked(workspace: number): Promise<void>;
	saveGoal(workspace: number, row: NonNullable<ReturnType<typeof goalRow>>): Promise<void>;
	/** Turns the reminder on for this device (the Android shell's own notifications). */
	remind(time: string): Promise<void>;
	saveFeature(id: string, enabled: boolean): Promise<void>;
	today(): string;
	languageOf(workspace: number): string | null;
	/** Writes a workspace's dictionary order (the meaning language Setup asked for, dictionaryPrefs.ts). */
	setDictionaryOrder(workspace: number, order: readonly number[]): Promise<void>;
	/** Sets the card types of a workspace's General deck (a deck's settings, Decks → a deck). */
	saveCardTypes(workspace: number, kinds: readonly OptInKind[]): Promise<void>;
	/** Shows or hides a workspace's Practice drills (the workspace-settings key `practiceDrills`, by merge patch). */
	setDrills(workspace: number, shown: Readonly<Record<string, boolean>>): Promise<void>;
	/** Saves the appearance (Settings → Appearance's row). */
	saveAppearance(change: AppearanceChange): Promise<void>;
}

/** goalRow: a new workspace's goal row with the "study time" goal of `minutes`, from `today`. */
export function goalRow(minutes: number, today: string) {
	const planned = planGoalsEdit(
		null,
		{ set: { metric: 'flashcards:studyTime', target: minutes }, id: PRIMARY_GOAL },
		today
	);
	return 'row' in planned ? planned.row : null;
}

export interface RunResult {
	/** Workspaces made by this run (step 1). */
	created: Workspace[];
	/** True when the app is reloading in a new language: stop, the next step comes after the reload. */
	reloading: boolean;
}

/** runWrites does the writes in order and stops at the first failure (the step's Continue says so and can retry). */
export async function runWrites(writes: readonly SetupWrite[], deps: SetupDeps): Promise<RunResult> {
	const out: RunResult = { created: [], reloading: false };
	for (const w of writes) {
		switch (w.kind) {
			case 'workspace':
				out.created.push(await deps.createWorkspace(w.language));
				break;
			case 'appLanguage':
				out.reloading = await deps.setAppLanguage(w.language);
				break;
			case 'known': {
				const language = deps.languageOf(w.workspace);
				const found = language === null ? null : await deps.levelsOf(language);
				if (found === null) break;
				const levels = nonEmptyLevels(found.data.levels);
				const level = levels[w.upTo - 1];
				if (level === undefined) break;
				const ids = newMarks(rangeEntries(levels, w.upTo), await deps.knownIds(w.workspace));
				const batch: KnownBatch = {
					id: newUlid(),
					source: 'range',
					scope: scopeLabel(found.scheme.name, level.name)
				};
				if (ids.length > 0) await deps.setKnown(w.workspace, ids, batch);
				break;
			}
			case 'startAsked':
				await deps.markStartAsked(w.workspace);
				break;
			case 'goal': {
				const row = goalRow(w.minutes, deps.today());
				if (row !== null) await deps.saveGoal(w.workspace, row);
				break;
			}
			case 'reminder':
				await deps.remind(DEFAULT_TIME);
				break;
			case 'feature':
				await deps.saveFeature(w.id, w.enabled);
				break;
			case 'dictionaryOrder':
				await deps.setDictionaryOrder(w.workspace, w.order);
				break;
			case 'cardTypes':
				await deps.saveCardTypes(w.workspace, w.kinds);
				break;
			case 'drills':
				await deps.setDrills(w.workspace, w.shown);
				break;
			case 'appearance':
				await deps.saveAppearance(w.change);
				break;
		}
	}
	return out;
}

/** The first declarable scheme of a language and its levels (Settings → What you already know offers the same first). */
export async function firstSchemeLevels(
	language: string,
	load: (scheme: Scheme) => Promise<SchemeLevels>,
	schemes: () => Promise<Scheme[]>
): Promise<{ scheme: Scheme; data: SchemeLevels } | null> {
	const scheme = declarableSchemes(language, await schemes())[0];
	if (scheme === undefined) return null;
	return { scheme, data: await load(scheme) };
}

export { loadSchemeLevels };
