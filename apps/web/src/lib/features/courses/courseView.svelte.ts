// One open course for a page (#222): the workspace's installed courses, the chosen (or named) course and the
// learner's path state, shown from what is held at once and refreshed behind (#290, Rulings 6–8). The roadmap and the
// player create one for their lifetime (record 0009); an answer that lands after the session ended changes nothing.
// `course` is the course as this device shows it (shown.ts, #488): with no voice its listening lessons are left out,
// and so are the units for a reading notation the learner does not see.

import type { Course, CourseInfo, CourseLesson } from '#lib/api/courses.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import type { CourseState } from '#lib/studycore/courseProgress.ts';
import { readRomanisation } from '#lib/languages/romanisation.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { grammarLanguagesOf } from '#lib/features/grammar/review/review.ts';
import type { StudyHistory } from '#lib/studycore/types.ts';
import { chosenCourse, heldCourse, heldCourseList, refreshCourse, refreshCourseList } from './courseData';
import { courseState } from './progress';
import { courseVoice, hidesListening, shownCourse } from './shown';

export type CourseViewStatus = 'loading' | 'ready' | 'none' | 'missing' | 'error';

/**
 * One open course for a page (#222): the installed courses, the chosen one and the learner's path, refreshed behind
 * what is held.
 */
export class CourseView {
	readonly #session: Session;
	readonly #workspace: { id: number; language: string };
	readonly #courseId: string | null;
	status = $state<CourseViewStatus>('loading');
	list = $state.raw<CourseInfo[]>([]);
	course = $state.raw<Course | null>(null);
	history = $state.raw<StudyHistory | null>(null);
	state = $state.raw<CourseState | null>(null);
	/** A background refresh failed: what shows is the held copy. */
	stale = $state(false);
	/** A voice can speak the course's language here (null until known). */
	voice = $state<boolean | null>(null);
	/** Listening lessons are left out for want of a voice (the course page says so once). */
	listeningHidden = $state(false);
	/** The course as the server filled it, before shownCourse. */
	#filled: Course | null = null;

	constructor(session: Session, workspace: { id: number; language: string }, courseId: string | null) {
		this.#session = session;
		this.#workspace = workspace;
		this.#courseId = courseId;
	}

	get workspaceId(): number {
		return this.#workspace.id;
	}

	/** The languages its grammar lessons are wanted in, in order (#766; grammarLanguagesOf), else `fallback`. */
	grammarLanguages(fallback: string): string[] {
		return grammarLanguagesOf(this.#session, this.#workspace.id, fallback);
	}

	/** load shows the held course at once and refreshes the list and the course behind it. Never rejects. */
	async load(): Promise<void> {
		const session = this.#session;
		try {
			let list = heldCourseList(session, this.#workspace.language);
			// A list not held yet is read beside the course when the page names one (the player): only choosing a
			// course waits for it.
			let listing: Promise<CourseInfo[]> | null = null;
			if (list === null) {
				listing = refreshCourseList(session, this.#workspace.language);
				listing.catch(() => undefined); // awaited below; never an unhandled rejection meanwhile
			} else
				void refreshCourseList(session, this.#workspace.language).then(
					(l) => this.#alive() && (this.list = l),
					() => (this.stale = true)
				);
			if (list !== null) this.list = list;
			if (listing !== null && this.#courseId === null) {
				this.list = list = await listing;
				listing = null;
			}
			const id = this.#courseId ?? chosenCourse(session, this.#workspace.id, list ?? [])?.id ?? null;
			if (id === null) {
				this.status = 'none';
				return;
			}
			let course = heldCourse(session, id);
			if (course === null) [course] = await Promise.all([refreshCourse(session, id), listing]);
			else {
				const held = course;
				void refreshCourse(session, id).then(
					(fresh) => {
						if (fresh !== null && fresh.fill !== held.fill && this.#alive()) void this.#show(fresh);
					},
					() => (this.stale = true)
				);
			}
			if (listing !== null) this.list = await listing;
			if (course === null) {
				this.status = 'missing';
				return;
			}
			await this.#show(course);
		} catch {
			if (this.#alive()) this.status = 'error';
		}
	}

	/** reread replays the study history again (after this page wrote progress, marks or cards). */
	async reread(): Promise<void> {
		if (this.#filled !== null) await this.#show(this.#filled);
	}

	/** filledLesson: the unit's lesson as the server filled it, also one this device leaves out (null: none). */
	filledLesson(unit: string, lesson: string): CourseLesson | null {
		for (const s of this.#filled?.sections ?? [])
			for (const u of s.units) if (u.id === unit) return u.lessons.find((l) => l.id === lesson) ?? null;
		return null;
	}

	async #show(filled: Course): Promise<void> {
		// The history and the voice probe (the shell's speech engine can be slow to answer) run side by side.
		const [history, voice] = await Promise.all([
			loadStudyHistory(this.#session.study, this.#workspace.id),
			this.voice ?? courseVoice(this.#session, filled.language).catch(() => false)
		]);
		if (!this.#alive()) return;
		// The learner's reading notation as it is now (a choice lesson may just have set it).
		const current = this.#session.workspaces.current;
		const prefs = readRomanisation(current?.id === this.#workspace.id ? current.settings : null);
		const course = shownCourse(filled, voice, prefs);
		this.#filled = filled;
		this.voice = voice;
		this.listeningHidden = hidesListening(filled, voice);
		this.course = course;
		this.history = history;
		this.state = courseState(course, history);
		this.status = 'ready';
	}

	#alive(): boolean {
		return this.#session.alive;
	}
}
