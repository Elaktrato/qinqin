// The course as this device shows it (#488): no part with nothing to practise. A listening lesson asks words to
// hear, so with no voice for the language (no device voice, the AI voice off or offline) it is left out, and so is a
// listening or speaking lesson of a unit without words (a fill held from before the server stopped serving them);
// then a unit with no lesson and no test, and a section with no unit. The path is derived from the shown course, so a
// unit without a test is done once its shown lessons are, and every count matches what shows.
// docs/contracts/courses/README.md "Nothing to practise is not served".

import type { Course, CourseUnit } from '#lib/api/courses.ts';
import { hasDeviceVoice } from '#lib/audio/player.ts';
import { readAudioSettings } from '#lib/audio/settings.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import { probeVoice } from '#lib/native/speech.ts';
import { workspaceCourse } from './courseData';

function shownLessons(unit: CourseUnit, voice: boolean): CourseUnit['lessons'] {
	return unit.lessons.filter((l) => {
		if (l.kind === 'listening' || l.kind === 'speaking') {
			if (unit.words.length === 0) return false;
			if (l.kind === 'listening' && !voice) return false;
		}
		return true;
	});
}

/** shownCourse: the course without the lessons, units and sections this device has nothing to practise in. */
export function shownCourse(course: Course, voice: boolean): Course {
	let changed = false;
	const sections: Course['sections'] = [];
	for (const section of course.sections) {
		const units: CourseUnit[] = [];
		for (const unit of section.units) {
			const lessons = shownLessons(unit, voice);
			if (lessons.length === unit.lessons.length) units.push(unit);
			else {
				changed = true;
				if (lessons.length > 0 || unit.test) units.push({ ...unit, lessons });
			}
		}
		if (units.length > 0)
			sections.push(
				units.every((u, i) => u === section.units[i]) && units.length === section.units.length
					? section
					: { ...section, units }
			);
	}
	return changed ? { ...course, sections } : course;
}

/** hidesListening: a listening lesson of the course is left out for want of a voice (the course page says so once). */
export function hidesListening(course: Course, voice: boolean): boolean {
	return (
		!voice &&
		course.sections.some((s) =>
			s.units.some((u) => u.words.length > 0 && u.lessons.some((l) => l.kind === 'listening'))
		)
	);
}

type VoiceSession = Pick<Session, 'aiVoice' | 'workspaces'> & {
	naturalVoice?: Pick<Session['naturalVoice'], 'usable'>;
};

/**
 * courseVoice: a voice can speak the course's language here: the AI voice (#301) while it is on and the device is
 * online, else the server's natural voice when the session knows it speaks the language now, else the device voice
 * when the learner has not switched it off (Settings → Sound and speaking) and the device has one for the language.
 */
export async function courseVoice(session: VoiceSession, language: string): Promise<boolean> {
	if (session.aiVoice.on && (typeof navigator === 'undefined' || navigator.onLine !== false)) return true;
	if (session.naturalVoice?.usable(language)) return true;
	if (!readAudioSettings(session.workspaces.current?.settings).deviceVoice) return false;
	await probeVoice(language).catch(() => undefined);
	return hasDeviceVoice(language);
}

/** shownWorkspaceCourse: workspaceCourse as this device shows it (Home's widget, the plan, the milestones). */
export async function shownWorkspaceCourse(
	session: Parameters<typeof workspaceCourse>[0] & VoiceSession,
	workspace: { id: number; language: string }
): Promise<Course | null> {
	const course = await workspaceCourse(session, workspace);
	return course === null ? null : shownCourse(course, await courseVoice(session, course.language));
}
