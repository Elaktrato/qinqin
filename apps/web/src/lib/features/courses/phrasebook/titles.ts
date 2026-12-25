// The titles of the phrasebook's situations (docs/contracts/phrasebooks/situations.json): the app names a situation
// in the interface language, so every language's phrasebook shares one set of titles.
import type { MessageKey } from '#lib/i18n/index.ts';
import type { SituationId } from './data';

export const SITUATION_TITLES: Readonly<Record<SituationId, MessageKey>> = {
	essentials: 'courses.phrasebook.situation.essentials',
	transport: 'courses.phrasebook.situation.transport',
	directions: 'courses.phrasebook.situation.directions',
	hotel: 'courses.phrasebook.situation.hotel',
	eating: 'courses.phrasebook.situation.eating',
	diet: 'courses.phrasebook.situation.diet',
	shopping: 'courses.phrasebook.situation.shopping',
	sightseeing: 'courses.phrasebook.situation.sightseeing',
	smalltalk: 'courses.phrasebook.situation.smalltalk',
	pharmacy: 'courses.phrasebook.situation.pharmacy',
	doctor: 'courses.phrasebook.situation.doctor',
	emergency: 'courses.phrasebook.situation.emergency',
	phone: 'courses.phrasebook.situation.phone',
	problems: 'courses.phrasebook.situation.problems'
};
