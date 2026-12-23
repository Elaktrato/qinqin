// Recording a trainer answer and reading the trainer's progress, shared by the trainer page and the course's script
// lessons (courses/ScriptsStep.svelte): each answer is a `script` event, kept on this device until the server has it
// (pending.ts), and the progress is derived from the workspace's events plus what still waits (progress.ts).
import type { StudyEventBody } from '#lib/api/types.ts';
import type { StudyEvent } from '#lib/events/index.ts';
import { newUlid } from '#lib/events/ulid.ts';
import { scriptPayload } from './events';
import { flushPending, mergeLog, readPending, withoutSent, writePending } from './pending';
import { deriveProgress, type ItemState } from './progress';
import type { Question } from './types';

/** What recording and loading need: the event log's post and load, and this device's storage. */
export interface ScriptLog {
	post(events: StudyEventBody[]): Promise<unknown>;
	load(workspaceId: number, opts: { force: boolean }): Promise<readonly StudyEvent[]>;
	storage(): Storage | null;
}

/**
 * recordScriptAnswer keeps the answer on this device and sends it; it returns how many waiting answers had to be
 * dropped to make room (pending.ts writePending).
 */
export function recordScriptAnswer(log: ScriptLog, workspaceId: number, q: Question, ok: boolean, now: number): number {
	const event: StudyEventBody = {
		id: newUlid(now),
		workspaceId,
		device: 'web',
		ts: new Date(now).toISOString(),
		type: 'script',
		payload: scriptPayload(q.system, q.itemId, q.mode, ok)
	};
	const storage = log.storage();
	const dropped = writePending(storage, workspaceId, [...readPending(storage, workspaceId), event]);
	void log.post([event]).then(
		() => writePending(storage, workspaceId, withoutSent(readPending(storage, workspaceId), new Set([event.id]))),
		() => undefined
	);
	return dropped;
}

/**
 * loadScriptProgress sends what waited, then derives the progress from the workspace's events and what still waits;
 * offline (`offline: true`) only from what waits on this device.
 */
export async function loadScriptProgress(
	log: ScriptLog,
	workspaceId: number
): Promise<{ progress: Map<string, ItemState>; offline: boolean }> {
	const storage = log.storage();
	await flushPending(storage, workspaceId, (events) => log.post(events));
	try {
		const events = await log.load(workspaceId, { force: true });
		return {
			progress: deriveProgress(
				mergeLog(
					events.filter((e) => e.workspaceId === workspaceId),
					readPending(storage, workspaceId)
				)
			),
			offline: false
		};
	} catch {
		return { progress: deriveProgress(readPending(storage, workspaceId)), offline: true };
	}
}
