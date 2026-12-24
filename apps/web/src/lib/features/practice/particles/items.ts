// The items of the particle drill (drill id `particles`, Korean plan K19; docs/contracts/drills/README.md, "Grammar
// drills"): every frame of the Korean drill data with each of its nouns, in passes (each frame's first noun, then each
// frame's second …). A question shows the frame with the noun and a blank and asks its particle among four: the right
// one, the same function's other form (책가, 사과를 → 사과을: the final consonant decides), and the forms of the two other
// functions that fit the noun's ending (책은, 책을: the frame decides), in an order fixed by the item. A frame that
// allows another function too (오늘은 시간은 없어요, a contrast; its `notOffered`) offers 에 in its place (시간에), which
// is wrong there. The item is `<frame id>:<noun>`.

import { stableOrder } from '../grammarData/drillData';
import { PARTICLE_ROLES, PARTICLES, particleFor, type KoreanDrillData, type ParticleRole } from '../grammarData/korean';
import type { DrillItem } from '../types';

export const PARTICLES_DRILL = 'particles';

/** The particle offered in place of a function the frame allows too: 에 (place, time), wrong in every frame that does. */
export const STAND_IN = '에';

export interface ParticleItemData {
	noun: string;
	role: ParticleRole;
	before: string;
	after: string;
	/** The right particle. */
	answer: string;
	/** The four particles, in the order shown. */
	choices: string[];
}

/**
 * particleChoices: the right particle, its other form and the other functions' forms after the noun; a function the
 * frame allows too (`notOffered`) is replaced by 에.
 */
export function particleChoices(role: ParticleRole, noun: string, notOffered: readonly ParticleRole[] = []): string[] {
	const right = particleFor(role, noun);
	const twin = right === PARTICLES[role].batchim ? PARTICLES[role].vowel : PARTICLES[role].batchim;
	const others = PARTICLE_ROLES.filter((r) => r !== role).map((r) =>
		notOffered.includes(r) ? STAND_IN : particleFor(r, noun)
	);
	return [...new Set([right, twin, ...others])];
}

/** particleItems: the frames' items, noun by noun in passes. */
export function particleItems(data: Pick<KoreanDrillData, 'particles'>): DrillItem<ParticleItemData>[] {
	const out: DrillItem<ParticleItemData>[] = [];
	const longest = Math.max(0, ...data.particles.map((f) => f.nouns.length));
	for (let i = 0; i < longest; i++) {
		for (const frame of data.particles) {
			const noun = frame.nouns[i];
			if (noun === undefined) continue;
			const key = `${frame.id}:${noun}`;
			out.push({
				key,
				data: {
					noun,
					role: frame.role,
					before: frame.before,
					after: frame.after,
					answer: particleFor(frame.role, noun),
					choices: stableOrder(particleChoices(frame.role, noun, frame.notOffered), key)
				}
			});
		}
	}
	return out;
}

/** isRight: the pick is the frame's particle for the noun. */
export const isRight = (data: ParticleItemData, picked: string): boolean => picked === data.answer;
