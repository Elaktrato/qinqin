// The translation routes (docs/contracts/translation/README.md, server: handlers_translation.go). Every answer is
// read leniently (exercise.ts). An exercise's AI call is retried after `in_flight` and, when its answer was lost on
// the way (the server finishes a paid call anyway), found again by polling for its id.

import { ApiError, api } from '#lib/api/client.ts';
import { aiErrorView } from '#lib/features/journal/aiErrors.ts';
import { pollUntil, sendRetryingInFlight, type PollOptions } from '#lib/features/journal/reviewPoll.ts';
import { parseCandidate, parseDraft, parseExercise, type Draft, type Exercise, type Prompt } from './exercise';

const q = (workspaceId: number): string => `?workspace=${workspaceId}`;

function list<T>(value: unknown, parse: (v: unknown) => T | null): T[] {
	return Array.isArray(value) ? value.map(parse).filter((v): v is T => v !== null) : [];
}

function exerciseOf(value: unknown): Exercise {
	const ex = parseExercise(value);
	if (ex === null) throw new Error('translation: the answer is not an exercise');
	return ex;
}

/** At most ten prompts of a source the workspace has not exercised. */
export async function listPrompts(workspaceId: number, source: 'tatoeba' | 'course'): Promise<Prompt[]> {
	const v = await api<{ prompts?: unknown }, 'GET /api/translation/prompts'>(
		`/api/translation/prompts${q(workspaceId)}&source=${source}`
	);
	return list(v?.prompts, parseCandidate);
}

/** GET /api/translation/prompts/ai: the stored AI-made translation prompt drafts. */
export async function listDrafts(workspaceId: number): Promise<Draft[]> {
	const v = await api<{ drafts?: unknown }, 'GET /api/translation/prompts/ai'>(
		`/api/translation/prompts/ai${q(workspaceId)}`
	);
	return list(v?.drafts, parseDraft);
}

/** One AI call: new prompts at a level, replacing the workspace's drafts. */
export async function generateDrafts(workspaceId: number, level: string, signal?: AbortSignal): Promise<Draft[]> {
	const v = await api<{ drafts?: unknown }, 'POST /api/translation/prompts/ai'>(
		`/api/translation/prompts/ai${q(workspaceId)}`,
		{
			body: { level },
			signal
		}
	);
	return list(v?.drafts, parseDraft);
}

/** GET /api/translation/exercises: the workspace's translation exercises, read leniently. */
export async function listExercises(workspaceId: number): Promise<Exercise[]> {
	return list(await api<unknown>(`/api/translation/exercises${q(workspaceId)}`), parseExercise);
}

/** One exercise; null when it is gone. */
export async function getExercise(workspaceId: number, id: string): Promise<Exercise | null> {
	try {
		return exerciseOf(await api<unknown>(`/api/translation/exercises/${encodeURIComponent(id)}${q(workspaceId)}`));
	} catch (err) {
		if (err instanceof ApiError && err.status === 404 && err.code === 'not_found') return null;
		throw err;
	}
}

/** DELETE /api/translation/exercises/{id}: deletes an exercise; one already gone counts as done. */
export async function deleteExercise(workspaceId: number, id: string): Promise<void> {
	try {
		await api<unknown>(`/api/translation/exercises/${encodeURIComponent(id)}${q(workspaceId)}`, {
			method: 'DELETE'
		});
	} catch (err) {
		if (!(err instanceof ApiError && err.status === 404)) throw err;
	}
}

export interface ExerciseBody {
	id: string;
	promptKey: string;
	answer: string;
	hideRomanisation: boolean;
}

/** One AI call; a stored id answers the stored exercise. */
export async function createExercise(workspaceId: number, body: ExerciseBody, signal?: AbortSignal): Promise<Exercise> {
	return exerciseOf(await api<unknown>(`/api/translation/exercises${q(workspaceId)}`, { body, signal }));
}

/**
 * runExercise sends one exercise: `in_flight` sends it again after a bounded backoff; an answer lost on the way is
 * looked for by its id until it is stored. `onWaiting` is called once when the polling starts.
 */
export async function runExercise(
	io: { send(): Promise<Exercise>; reload(): Promise<Exercise | null> },
	opts: PollOptions & { onWaiting?: () => void } = {}
): Promise<{ exercise: Exercise | null; error: unknown }> {
	try {
		return { exercise: await sendRetryingInFlight(io.send, opts), error: null };
	} catch (err) {
		const inFlight = err instanceof ApiError && err.code === 'in_flight';
		if (inFlight || !aiErrorView(err, 'review').poll) return { exercise: null, error: err };
		opts.onWaiting?.();
		const late = await pollUntil(io.reload, () => true, opts);
		return late ? { exercise: late, error: null } : { exercise: null, error: err };
	}
}
