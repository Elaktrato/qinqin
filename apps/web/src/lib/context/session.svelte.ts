// The per-session context (record 0009): one object per signed-in session,
// created by the app context when a token appears and disposed when the session
// ends. It owns every per-user cache and state object; disposing it stops their
// timers and listeners. An answer that arrives after the dispose lands in the
// disposed objects, which nothing reads any more: the next session is a new set
// of objects, so nothing of one account is reachable from the next.

import type { Auth } from '#lib/auth/auth.svelte.ts';
import { EventLog } from '#lib/events/index.ts';
import { LookupsState } from '../lookups/state';
import { FeatureSwitches } from '../features/switches.svelte';
import { aiOn } from '../features/index.ts';
import { AiAvailability } from '../features/aiReady.svelte.ts';
import { getAiStatus } from '../api/ai.ts';
import { Permissions } from '../groups/permissions.svelte';
import { loadWorkspaceOrder, saveWorkspaceOrder } from '../workspace/order';
import { StudyDays } from '../time/studyDays';
import { Notices } from '#lib/frame/notices.svelte.ts';
import { Announcements } from '#lib/announcements/state.svelte.ts';
import { InboxState } from '#lib/notifications/inbox.svelte.ts';
import { Warnings } from '#lib/safety/warnings.svelte.ts';
import type { Connectivity } from '../pwa/offlineState.svelte';
import { createStudyState, type StudyState } from '#lib/studycore/data.ts';
import { ReviewOutbox } from '#lib/studycore/events.ts';
import { reportOutbox } from '#lib/native/index.ts';
import { createOutboxStore, reportingStore } from '#lib/studycore/outboxStore.ts';
import { flushQueuedRows } from '#lib/studycore/rowFlush.ts';
import { sendPush } from '#lib/sync/push.ts';
import { clearRecentSent, rememberSent } from '#lib/studycore/recentSent.ts';
import { forgetHomeCopies } from '#lib/widgets/homeData.ts';
import { forgetCourseCopies } from '#lib/features/courses/courseData.ts';
import { forgetRunningExams } from '#lib/features/practice/exam/running.ts';
import { StudySetups } from '#lib/features/flashcards/setup/setupStore.svelte.ts';
import { StudyModalState } from '#lib/features/flashcards/setup/studyModal.svelte.ts';
import {
	EligibilityIndex,
	forgetKeptEligibility,
	keptEligibility
} from '#lib/features/flashcards/session/eligibility.svelte.ts';
import { fetchEligibility } from '#lib/api/eligibility.ts';
import { STUDY_SETUP_KEY } from '#lib/features/flashcards/setup/setup.ts';
import { keyedData } from '../sync/keyed';
import { KeptRecordings } from '#lib/speaking/kept.svelte.ts';
import { forgetBookPhotos } from '#lib/features/reader/bookPhotos.ts';
import { forgetBookPdfs } from '#lib/features/reader/pdf/bookPdfs.ts';
import { forgetSecondSubtitles } from '#lib/features/reader/video/secondSubtitle.ts';
import { forgetLineClips } from '#lib/features/reader/video/lineClips.ts';
import { SpeakingStrictness } from '#lib/speaking/strictness.svelte.ts';
import { WorkspaceRecovery } from '#lib/workspace/workspaceGone.ts';
import { Workspaces } from '#lib/workspace/workspaces.svelte.ts';
import { InstalledDictionaries } from '#lib/workspace/installedDictionaries.svelte.ts';
import { createPlayer, type Player } from '../audio/player';
import { AiVoice } from '../audio/aiVoice.svelte';
import { NaturalVoice } from '../audio/naturalVoice.svelte';
import { getLanguage, t } from '../i18n';
import { clipObjectUrl, readyClipUrl } from '../audio/source';
import { SessionCaches } from './caches';
import { OfflineDictionaries, browserOfflineDeps } from '#lib/offline/offline.svelte.ts';
import type { Api, AppDeps } from './deps';

/** Why the session ended: only `signOut` also forgets the device's workspace choice. */
export type SessionEndReason = 'signOut' | 'expired' | 'switched';

export interface SessionDeps extends AppDeps {
	/** The tab's auth: the token the session's requests carry. */
	auth: Pick<Auth, 'token' | 'user'>;
	/** The tab's connectivity: the outbox reports its queue there; the natural voice reads whether it is online. */
	offline: Pick<Connectivity, 'setQueued' | 'notifyAllSent' | 'online'>;
}

type Disposer = (reason: SessionEndReason) => void;

/**
 * One signed-in session (record 0009): owns every per-user cache and state object; disposing it stops their timers
 * and listeners.
 */
export class Session {
	readonly deps: SessionDeps;
	#user = $state<number | null>(null);
	#alive = $state(true);
	#reason: SessionEndReason | null = null;
	readonly #disposers: Disposer[] = [];

	/** The one-line notice of the shell. */
	readonly notices = new Notices();
	/** The announcements the user sees (#320): the banner and the list. */
	readonly announcements: Announcements;
	/** The bell's unread count of the notification inbox (#365). */
	readonly inbox: InboxState;
	/** The moderators' warnings to the user (#329), each shown once. */
	readonly warnings: Warnings;
	/** The caller's feature switches. */
	readonly features: FeatureSwitches;
	/** What the caller's groups allow (#319): pages hide the rest; the server enforces it. */
	readonly permissions: Permissions;
	/** Whether the person has an AI key (their own or the server's): AI-powered controls show only then (aiReady). */
	readonly ai: AiAvailability;
	/** Event posting and the short-lived log cache of the widgets. */
	readonly events: EventLog;
	/** The learner's zone history and the StudyDay of now. */
	readonly zone: StudyDays;
	/** The user's workspaces and the one in use. */
	readonly workspaces: Workspaces;
	/** The reload after a workspace was deleted elsewhere. */
	readonly recovery: WorkspaceRecovery;
	/** The review outbox: the user's queued reviews, sent with this session's token. */
	readonly outbox: ReviewOutbox;
	/** The study data: the study cache of #193 and what derives from it. */
	readonly study: StudyState;
	/** The caches of server answers (audio, characters, entry bases, schemes, clips, ...). */
	readonly caches = new SessionCaches();
	#player: Player | null = null;
	/** The AI voice of the current workspace (#301): off unless the learner switched it on. */
	readonly aiVoice: AiVoice;
	/** The server's natural voice (docs/contracts/speech/): offered by the server, chosen in the workspace's settings. */
	readonly naturalVoice: NaturalVoice;
	/** The lookup history recorder (#72). */
	readonly lookups = new LookupsState();
	/** The saved study setup of each workspace (the keyed row `study-setup`). */
	readonly setups: StudySetups;
	/** The study modal's opener. */
	readonly studyModal = new StudyModalState();
	/** Which companion cards each entry can make (#288): what planning leaves out. */
	readonly eligibility: EligibilityIndex;
	/** Keep my recordings (#136): this person's speaking takes kept on this device, if they chose to. */
	readonly recordings: KeptRecordings;
	/** How strict the speaking feedback is, for this person on this device (#136). */
	readonly speakingStrictness: SpeakingStrictness;
	/** The offline dictionaries of this device (#455): what is kept, the catalogue, the downloads. */
	readonly offlineDictionaries: OfflineDictionaries;
	/** The installed dictionaries and their meaning languages: the default dictionary order and a gloss's `lang`. */
	readonly dictionaries: InstalledDictionaries;

	constructor(deps: SessionDeps, user: number | null) {
		this.deps = deps;
		this.#user = user;
		const { api, local, session, now } = deps;
		// The worker's saved copies of this session (#485): the first reads show them, the answers replace them.
		const saved = deps.saved ?? null;
		// The study rows and the log are shown from the saved copies on Home only, whose widgets hear the refresh
		// behind them; a page that reads them once (the card browser, an entry) waits for the server instead.
		const savedFirst = (): boolean => (deps.path?.() ?? '/') === '/';
		this.features = new FeatureSwitches({
			api,
			alive: () => this.alive,
			saved,
			// The workspace's own switches (the settings key `features`); workspaces is set further down.
			workspaceSettings: () => (this.workspaces as Workspaces | undefined)?.current?.settings
		});
		this.offlineDictionaries = new OfflineDictionaries({
			...browserOfflineDeps(deps.indexedDB ?? null),
			language: getLanguage
		});
		this.onDispose(() => this.offlineDictionaries.dispose());
		this.announcements = new Announcements({ api, now, alive: () => this.alive, document: deps.document });
		this.onDispose(() => this.announcements.dispose());
		this.inbox = new InboxState({ api, alive: () => this.alive, document: deps.document });
		this.onDispose(() => this.inbox.dispose());
		this.warnings = new Warnings({ api, alive: () => this.alive });
		this.permissions = new Permissions({ api, alive: () => this.alive });
		this.ai = new AiAvailability({
			status: (signal) => getAiStatus(signal),
			timers: deps.timers,
			alive: () => this.alive,
			now
		});
		this.onDispose(this.ai.watch(deps.window, deps.document));
		// The interface language is the page catalogue's (a change of language reloads the page, record 0009).
		this.dictionaries = new InstalledDictionaries({ api, alive: () => this.alive, language: getLanguage });
		this.zone = new StudyDays({ local });
		this.onDispose(() => this.zone.dispose());
		this.events = new EventLog({
			api,
			now,
			timers: deps.timers,
			local,
			studyDay: () => this.zone.day(),
			whenStudyDaySettled: () => this.zone.settled(),
			onRefresh: (workspaceId, ok) => {
				if (this.#alive) this.study.refresh.record('log', workspaceId, ok);
			},
			saved,
			savedFirst
		});
		this.onDispose(() => this.events.dispose());
		this.workspaces = new Workspaces({
			api,
			local,
			session,
			alive: () => this.alive,
			dropReviews: (id) => void this.outbox.dropWorkspace(id),
			order: {
				load: () => loadWorkspaceOrder(api),
				save: (order) => saveWorkspaceOrder(api, order),
				...(saved ? { saved: () => loadWorkspaceOrder(((path: string) => saved.get(path)) as Api) } : {})
			},
			saved
		});
		this.onDispose((reason) => this.workspaces.dispose(reason));
		this.recovery = new WorkspaceRecovery({
			workspaces: this.workspaces,
			notices: this.notices,
			now,
			local,
			session,
			dropReviews: (id) => void this.outbox.dropWorkspace(id)
		});
		this.outbox = new ReviewOutbox({
			post: (events) => this.events.post(events),
			local,
			// The Android shell hears the device's outbox size after every change (#456, lib/native/handover.ts).
			store: reportingStore(
				createOutboxStore({ indexedDB: deps.indexedDB ?? null, local }),
				local,
				(n) => void reportOutbox(n)
			),
			now,
			timers: deps.timers,
			window: deps.window,
			document: deps.document,
			user: () => this.#user,
			token: () => deps.auth.token,
			notify: (text) => this.notices.show(text),
			setQueued: (count, kinds) => deps.offline.setQueued(count, kinds),
			// Queued card writes (#455): sent before the events, shown over the study rows while they wait.
			flushRows: (_user, rows) =>
				flushQueuedRows(
					{
						study: this.study,
						drop: (keys) => this.outbox.dropRows(keys),
						send: sendPush,
						now,
						wait: (ms) => new Promise((resolve) => void deps.timers.set(resolve, ms)),
						notify: (text) => this.notices.show(text)
					},
					rows
				),
			rowsChanged: (workspaceIds) => {
				for (const id of workspaceIds) this.study?.cache.touch(id);
			},
			allSent: () => deps.offline.notifyAllSent(),
			rememberSent: (userId, events) => rememberSent(userId, events, now(), local())
		});
		this.onDispose(() => this.outbox.dispose());
		this.study = createStudyState({
			api,
			now,
			timers: deps.timers,
			local,
			user: () => this.#user,
			alive: () => this.alive,
			outbox: this.outbox,
			events: this.events,
			saved,
			savedFirst
		});
		this.setups = new StudySetups({
			load: (ws) => keyedData(ws, api).find(STUDY_SETUP_KEY),
			save: async (ws, data) => void (await keyedData(ws, api).put(STUDY_SETUP_KEY, data)),
			local,
			user: () => this.#user,
			alive: () => this.alive,
			// A deleted workspace leaves the list; before the list loads every id counts.
			exists: (ws) => !this.workspaces.loaded || this.workspaces.list.some((w) => w.id === ws)
		});
		// The answers are kept on the device for the user (#485): a start plans Study all without asking first.
		this.eligibility = new EligibilityIndex({
			fetch: (ids) => fetchEligibility(api, ids),
			now,
			kept: keptEligibility(local, () => this.#user)
		});
		this.recordings = new KeptRecordings({ indexedDB: deps.indexedDB ?? null, local, user: () => this.#user });
		this.speakingStrictness = new SpeakingStrictness({ local, user: () => this.#user });
		this.aiVoice = new AiVoice({
			settings: () => this.workspaces.current?.settings,
			// A key known to be missing keeps the AI voice silent; before the status is in, or when it could not be
			// had (offline), it may try, so saved clips still play.
			allowed: () => aiOn(this.features.list) && !this.ai.knownNoKey,
			clips: this.caches.clips,
			notify: (device) =>
				this.notices.show(
					t(device ? 'common.audio.aiVoiceUnavailableDevice' : 'common.audio.aiVoiceUnavailable')
				)
		});
		this.naturalVoice = new NaturalVoice({
			settings: () => this.workspaces.current?.settings,
			clips: this.caches.clips,
			online: () => deps.offline.online,
			now,
			api
		});
		this.onDispose(this.naturalVoice.watch(deps.window));
		if (deps.document !== null) this.onDispose(this.lookups.recorder.attach(deps.document));
		this.onDispose((reason) => {
			this.#player?.stop();
			this.lookups.dispose();
			this.study.dispose();
			this.caches.clear();
			this.eligibility.clear();
			// Reviews sent lately are kept per user id; an explicit sign-out still drops them.
			if (reason === 'signOut') {
				// Queued card writes are personal (owner ruling 1, #455): they go with an explicit sign-out.
				if (this.#user !== null) void this.outbox.clearRows(this.#user);
				clearRecentSent(local());
				forgetHomeCopies(local());
				forgetKeptEligibility(local());
				forgetCourseCopies(local());
				// A running exam holds the learner's answers and maybe an unsent hand-in.
				forgetRunningExams(local());
				this.setups.forget();
				// Kept speaking takes never outlive an explicit sign-out on this device (#136).
				void this.recordings.forget();
				// Nor do the photos of Reader texts sent from a photo lookup (#467).
				if (this.#user !== null) void forgetBookPhotos(deps.indexedDB ?? null, this.#user);
				// Nor the PDFs Reader books were read from (#469).
				if (this.#user !== null) void forgetBookPdfs(deps.indexedDB ?? null, this.#user);
				// Nor the second subtitles of video texts (#554).
				if (this.#user !== null) void forgetSecondSubtitles(deps.indexedDB ?? null, this.#user);
				// Nor the clips of video lines kept for cards (#554).
				if (this.#user !== null) void forgetLineClips(deps.indexedDB ?? null, this.#user);
			}
		});
	}

	/**
	 * The one audio player of the session, created on first use (browser
	 * only): it plays clips through the session's clip cache, and the end of
	 * the session stops it.
	 */
	get player(): Player {
		this.#player ??= createPlayer(
			undefined,
			undefined,
			(url) => clipObjectUrl(this.caches.clips, url),
			(url) => readyClipUrl(this.caches.clips, url),
			undefined,
			this.aiVoice,
			this.naturalVoice
		);
		return this.#player;
	}

	/** The signed-in user's id; null until `me` answered (a boot offline). */
	get user(): number | null {
		return this.#user;
	}

	/** False once the session ended. */
	get alive(): boolean {
		return this.#alive;
	}

	/** adopt: `me` named the user of a session that did not know it yet. */
	adopt(user: number): void {
		if (this.#user !== null || !this.#alive) return;
		this.#user = user;
		this.outbox.userKnown();
	}

	/**
	 * onDispose registers `fn` to run when the session ends (with the reason);
	 * returns the unregister. Registered after the end, it runs at once.
	 */
	onDispose(fn: Disposer): () => void {
		if (this.#reason !== null) {
			fn(this.#reason);
			return () => undefined;
		}
		this.#disposers.push(fn);
		return () => {
			const at = this.#disposers.indexOf(fn);
			if (at >= 0) this.#disposers.splice(at, 1);
		};
	}

	/** dispose ends the session once: every disposer runs in order; a throwing one is logged, the rest still run. */
	dispose(reason: SessionEndReason): void {
		if (this.#reason !== null) return;
		this.#reason = reason;
		this.#alive = false;
		for (const fn of this.#disposers.splice(0)) {
			try {
				fn(reason);
			} catch (err) {
				console.error('session end: a cache could not be cleared', err);
			}
		}
	}
}

/** createSession builds the session for `user` (null: not known yet). */
export function createSession(deps: SessionDeps, user: number | null): Session {
	return new Session(deps, user);
}
