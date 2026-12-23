// The English catalogue, the source of every key (#477): one file per key area, keys fully qualified, merged into
// the flat catalogue the app and `MessageKey` see. English is a lazy chunk like the others (../../index.ts, #592). A new area's file is
// imported here; catalogue.test.ts fails on an area file this list misses.
import account from './account.json';
import activity from './activity.json';
import admin from './admin.json';
import announcements from './announcements.json';
import apiError from './apiError.json';
import app from './app.json';
import auth from './auth.json';
import banners from './banners.json';
import challenges from './challenges.json';
import common from './common.json';
import community from './community.json';
import courses from './courses.json';
import entry from './entry.json';
import features from './features.json';
import flashcards from './flashcards.json';
import format from './format.json';
import friends from './friends.json';
import goals from './goals.json';
import grammar from './grammar.json';
import groups from './groups.json';
import inbox from './inbox.json';
import journal from './journal.json';
import journalShare from './journalShare.json';
import lookups from './lookups.json';
import milestones from './milestones.json';
import nav from './nav.json';
import notes from './notes.json';
import packs from './packs.json';
import practice from './practice.json';
import problems from './problems.json';
import profile from './profile.json';
import pwa from './pwa.json';
import reader from './reader.json';
import safety from './safety.json';
import scripts from './scripts.json';
import search from './search.json';
import settings from './settings.json';
import sources from './sources.json';
import stats from './stats.json';
import study from './study.json';
import topics from './topics.json';
import weekly from './weekly.json';
import widgets from './widgets.json';

export default {
	...account,
	...activity,
	...admin,
	...announcements,
	...apiError,
	...app,
	...auth,
	...banners,
	...challenges,
	...common,
	...community,
	...courses,
	...entry,
	...features,
	...flashcards,
	...format,
	...friends,
	...goals,
	...grammar,
	...groups,
	...inbox,
	...journal,
	...journalShare,
	...lookups,
	...milestones,
	...nav,
	...notes,
	...packs,
	...practice,
	...problems,
	...profile,
	...pwa,
	...reader,
	...safety,
	...scripts,
	...search,
	...settings,
	...sources,
	...stats,
	...study,
	...topics,
	...weekly,
	...widgets
};
