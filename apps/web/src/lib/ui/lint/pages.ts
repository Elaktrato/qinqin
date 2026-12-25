// The page manifest (#106): every route under src/routes, the files that make
// it up and the issue that owns its restyle. pages.test.ts fails when a route
// exists that is not listed, when a listed route is gone, or when a listed file
// is missing. #106 may change how a page looks, never what it is.
export type PageOwner = '#99' | '#100' | '#101' | '#102' | '#103' | '#104' | '#105' | '#106' | 'none';

export interface PageEntry {
	/** The route path, as SvelteKit writes it (`/journal/[...rest]`); `/` for the root page. */
	route: string;
	/** The files that make up the page, relative to `apps/web/src` (the page, its layout and its main components). */
	files: string[];
	/** The visual-rework issue that restyles it. */
	owner: PageOwner;
	/** The views the page renders, for the primary-action and per-view checks. */
	views: string[];
}

export const PAGES: PageEntry[] = [
	{
		route: '/',
		files: [
			'routes/+page.svelte',
			'lib/widgets/edit/HomeWidgets.svelte',
			'lib/frame/NavLayoutEditor.svelte',
			'lib/widgets/ActivityHome.svelte',
			'lib/widgets/WidgetCard.svelte',
			'lib/home/HomeHead.svelte',
			'lib/starter/StartOffer.svelte',
			'lib/starter/FirstWorkspace.svelte'
		],
		owner: '#100',
		views: ['home', 'empty home', 'edit home']
	},
	{
		route: '/login',
		files: ['routes/login/+page.svelte', 'lib/account/AuthScreen.svelte'],
		owner: '#106',
		views: ['password', 'two-step code', 'email start', 'email code']
	},
	{ route: '/register', files: ['routes/register/+page.svelte'], owner: '#106', views: ['register'] },
	{ route: '/reset', files: ['routes/reset/+page.svelte'], owner: '#106', views: ['request link', 'set password'] },
	{ route: '/email-change', files: ['routes/email-change/+page.svelte'], owner: '#106', views: ['agree or cancel'] },
	{
		route: '/account/password',
		files: ['routes/account/password/+page.svelte'],
		owner: '#106',
		views: ['forced password']
	},
	{
		route: '/account/two-factor-setup',
		files: [
			'routes/account/two-factor-setup/+page.svelte',
			'lib/account/TwoFactorSetup.svelte',
			'lib/account/QrCode.svelte',
			'lib/account/RecoveryCodes.svelte'
		],
		owner: '#106',
		views: ['two-step setup']
	},
	{
		route: '/settings/themes',
		files: [
			'routes/settings/themes/+page.svelte',
			'lib/settings/themeEditor/ThemeEditor.svelte',
			'lib/settings/themeEditor/ThemePreview.svelte'
		],
		owner: 'none',
		views: ['editor']
	},
	{
		route: '/settings',
		files: [
			'routes/settings/+page.svelte',
			'routes/settings/+page.ts',
			'lib/settings/tabs.ts',
			'lib/settings/SettingsList.svelte',
			'lib/settings/WorkspaceManage.svelte',
			'lib/settings/DictionarySettings.svelte',
			'lib/settings/DictionaryDetail.svelte',
			'lib/settings/DictionaryAdd.svelte',
			'lib/settings/SettingsAbout.svelte'
		],
		owner: '#106',
		views: [
			'list',
			'account',
			'privacy',
			'study',
			'studymore',
			'display',
			'aids',
			'sound',
			'features',
			'ai',
			'appearance',
			'notifications',
			'keyboard',
			'workspaces',
			'data',
			'dictionary',
			'dictionary-add',
			'admin',
			'about',
			'report'
		]
	},
	{
		route: '/flashcards/[...rest]',
		files: ['routes/flashcards/[...rest]/+page.svelte', 'lib/features/flashcards/FlashcardsPage.svelte'],
		owner: '#106',
		views: ['decks view']
	},
	{
		route: '/setup',
		files: ['routes/setup/+page.svelte', 'lib/starter/SetupScreen.svelte'],
		owner: 'none',
		views: ['languages', 'start', 'daily goal', 'features']
	},
	{ route: '/study', files: ['routes/study/+page.svelte'], owner: 'none', views: ['study place'] },
	{
		route: '/study/advanced',
		files: ['routes/study/advanced/+page.svelte'],
		owner: '#106',
		views: ['advanced study setup']
	},
	{ route: '/study/map', files: ['routes/study/map/+page.ts'], owner: 'none', views: ['redirect'] },
	{
		route: '/study/scheduling',
		files: ['routes/study/scheduling/+page.svelte'],
		owner: '#106',
		views: ['scheduling']
	},
	{
		route: '/study/session',
		files: [
			'routes/study/session/+page.svelte',
			'lib/features/flashcards/session/SessionFace.svelte',
			'lib/features/flashcards/session/SessionCard.svelte',
			'lib/features/flashcards/session/SessionDoneView.svelte',
			'lib/features/flashcards/session/SessionMenus.svelte'
		],
		owner: '#101',
		views: ['session']
	},
	{
		route: '/reader/[...rest]',
		files: [
			'routes/reader/[...rest]/+page.svelte',
			'lib/features/reader/Library.svelte',
			'lib/features/reader/BookView.svelte',
			'lib/features/reader/BookTopRow.svelte',
			'lib/features/reader/BookChapter.svelte',
			'lib/features/reader/BookCredits.svelte',
			'lib/features/reader/BookRailPanel.svelte'
		],
		owner: '#102',
		views: ['library', 'book']
	},
	{
		route: '/journal/[...rest]',
		files: [
			'routes/journal/[...rest]/+page.svelte',
			'lib/features/FeaturePage.svelte',
			'lib/features/journal/JournalPage.svelte'
		],
		owner: '#106',
		views: ['journal', 'switched off']
	},
	{
		route: '/grammar/[...rest]',
		files: [
			'routes/grammar/[...rest]/+page.svelte',
			'lib/features/FeaturePage.svelte',
			'lib/features/grammar/GrammarPage.svelte'
		],
		owner: '#106',
		views: ['grammar', 'switched off']
	},
	{
		route: '/practice/[...rest]',
		files: [
			'routes/practice/[...rest]/+page.svelte',
			'lib/features/FeaturePage.svelte',
			'lib/features/practice/PracticePage.svelte',
			'lib/features/practice/PracticeList.svelte',
			'lib/features/practice/RoundView.svelte'
		],
		owner: 'none',
		views: ['list', 'no drill', 'round', 'result', 'switched off']
	},
	{
		route: '/scripts/[...rest]',
		files: [
			'routes/scripts/[...rest]/+page.svelte',
			'lib/features/FeaturePage.svelte',
			'lib/features/scripts/ScriptsPage.svelte'
		],
		owner: '#106',
		views: ['scripts', 'switched off']
	},
	{
		route: '/courses/[...rest]',
		files: [
			'routes/courses/[...rest]/+page.svelte',
			'lib/features/FeaturePage.svelte',
			'lib/features/courses/CoursesPage.svelte',
			'lib/features/courses/CoursesOverview.svelte',
			'lib/features/courses/Roadmap.svelte',
			'lib/features/courses/LessonPlayer.svelte'
		],
		owner: 'none',
		views: ['overview', 'roadmap', 'lesson', 'switched off']
	},
	{
		route: '/p/[plugin]/[...rest]',
		files: ['routes/p/[plugin]/[...rest]/+page.ts'],
		owner: 'none',
		views: ['redirect']
	},
	{ route: '/search', files: ['routes/search/+page.svelte'], owner: '#104', views: ['results', 'selected entry'] },
	{
		route: '/search/parts',
		files: ['routes/search/parts/+page.svelte'],
		owner: '#106',
		views: ['radical and parts']
	},
	{
		route: '/search/photo',
		files: [
			'routes/search/photo/+page.svelte',
			'lib/search/photo/PhotoLookup.svelte',
			'lib/search/photo/PhotoBox.svelte',
			'lib/search/photo/PhotoWords.svelte'
		],
		owner: 'none',
		views: ['choose a photo', 'box and read', 'reading', 'words', 'no text', 'offline']
	},
	{
		route: '/search/draw',
		files: ['routes/search/draw/+page.svelte'],
		owner: '#104',
		views: ['handwriting pad and matches']
	},
	{ route: '/entry/[id]', files: ['routes/entry/[id]/+page.svelte'], owner: '#104', views: ['entry'] },
	{
		route: '/entry/[id]/stats',
		files: ['routes/entry/[id]/stats/+page.svelte'],
		owner: '#104',
		views: ['stats', 'not studied', 'not found']
	},
	{
		route: '/stats',
		files: ['routes/stats/+page.svelte', 'routes/stats/+layout.svelte'],
		owner: '#105',
		views: ['overview']
	},
	{
		route: '/stats/characters',
		files: ['routes/stats/characters/+page.svelte', 'lib/stats/map/GradingSheet.svelte'],
		owner: '#105',
		views: ['characters']
	},
	{ route: '/stats/forecast', files: ['routes/stats/forecast/+page.svelte'], owner: '#105', views: ['forecast'] },
	{
		route: '/stats/goals',
		files: ['routes/stats/goals/+page.svelte', 'lib/goals/GoalSheet.svelte'],
		owner: '#105',
		views: ['goals', 'no goal']
	},
	{
		route: '/stats/milestones',
		files: ['routes/stats/milestones/+page.svelte'],
		owner: '#105',
		views: ['milestones', 'no milestones']
	},
	{ route: '/stats/week', files: ['routes/stats/week/+page.svelte'], owner: '#105', views: ['week'] },
	{
		route: '/stats/year',
		files: [
			'routes/stats/year/+page.svelte',
			'lib/stats/year/YearOverTime.svelte',
			'lib/stats/year/YearHabits.svelte',
			'lib/stats/year/YearWords.svelte',
			'lib/stats/year/YearRecords.svelte',
			'lib/stats/year/YearCalendar.svelte'
		],
		owner: 'none',
		views: ['year', 'empty year']
	},
	{
		route: '/plan',
		files: ['routes/plan/+page.svelte', 'lib/studyplan/PlanPage.svelte'],
		owner: 'none',
		views: ['no target', 'plan', 'target unavailable']
	},
	{
		route: '/community',
		files: [
			'routes/community/+page.svelte',
			'lib/community/CommunityPlace.svelte',
			'lib/community/ActivityTab.svelte',
			'lib/community/SharedTab.svelte',
			'lib/friends/FriendsTab.svelte',
			'lib/groups/MyGroups.svelte'
		],
		owner: 'none',
		views: ['activity', 'groups', 'friends', 'shared']
	},
	{
		route: '/community/add-friend',
		files: ['routes/community/add-friend/+page.svelte', 'lib/friends/FriendAdd.svelte'],
		owner: 'none',
		views: ['add a friend']
	},
	{
		route: '/notifications',
		files: ['routes/notifications/+page.svelte', 'lib/notifications/InboxPage.svelte'],
		owner: 'none',
		views: ['inbox', 'empty']
	},
	{
		route: '/profile',
		files: ['routes/profile/+page.svelte', 'lib/profiles/ProfileView.svelte'],
		owner: 'none',
		views: ['your profile']
	},
	{
		route: '/profile/edit',
		files: ['routes/profile/edit/+page.svelte', 'lib/profiles/ProfileEditor.svelte'],
		owner: 'none',
		views: ['edit profile']
	},
	{
		route: '/profile/privacy',
		files: ['routes/profile/privacy/+page.svelte', 'lib/profiles/PrivacyTable.svelte'],
		owner: 'none',
		views: ['audiences', 'audience sheet']
	},
	{
		route: '/profile/preview',
		files: ['routes/profile/preview/+page.svelte', 'lib/profiles/ProfileView.svelte'],
		owner: 'none',
		views: ['preview']
	},
	{
		route: '/people/[id]',
		files: ['routes/people/[id]/+page.svelte', 'lib/profiles/ProfileView.svelte', 'lib/friends/FriendTools.svelte'],
		owner: 'none',
		views: ['friend', 'group', 'requester', 'not available']
	},
	{
		route: '/announcements',
		files: ['routes/announcements/+page.svelte', 'lib/announcements/AnnouncementsPage.svelte'],
		owner: 'none',
		views: ['announcements', 'none']
	},
	{
		route: '/corrections',
		files: ['routes/corrections/+page.svelte', 'lib/corrections/MyCorrections.svelte'],
		owner: 'none',
		views: ['suggestions', 'none']
	},
	{
		route: '/challenges',
		files: ['routes/challenges/+page.svelte', 'lib/challenges/ChallengesPage.svelte'],
		owner: 'none',
		views: ['challenges', 'create', 'group switch']
	},
	{
		route: '/challenges/[id]',
		files: ['routes/challenges/[id]/+page.svelte', 'lib/challenges/ChallengePage.svelte'],
		owner: 'none',
		views: ['total', 'people', 'own target']
	},
	{
		route: '/friends',
		files: ['routes/friends/+page.svelte', 'lib/community/CommunityPlace.svelte', 'lib/friends/FriendsTab.svelte'],
		owner: 'none',
		views: ['friends tab']
	},
	{
		route: '/shared-journal',
		files: ['routes/shared-journal/+page.svelte', 'lib/journalshare/SharedJournalPage.svelte'],
		owner: 'none',
		views: ['notices', 'shared with you', 'you share']
	},
	{
		route: '/shared-journal/[id]',
		files: ['routes/shared-journal/[id]/+page.svelte', 'lib/journalshare/SharedEntryPage.svelte'],
		owner: 'none',
		views: ['entry', 'corrections', 'comments']
	},
	{
		route: '/assignments',
		files: ['routes/assignments/+page.svelte', 'lib/classes/AssignedToMe.svelte'],
		owner: 'none',
		views: ['assigned', 'none']
	},
	{
		route: '/groups',
		files: ['routes/groups/+page.svelte', 'lib/community/CommunityPlace.svelte', 'lib/groups/MyGroups.svelte'],
		owner: 'none',
		views: ['groups tab', 'join']
	},
	{
		route: '/groups/[id]',
		files: [
			'routes/groups/[id]/+page.svelte',
			'lib/groups/GroupPage.svelte',
			'lib/classes/GroupAssignments.svelte',
			'lib/classes/AssignmentRow.svelte',
			'lib/activityfeed/GroupFeed.svelte',
			'lib/challenges/ChallengeCard.svelte',
			'lib/safety/PersonMenu.svelte'
		],
		owner: 'none',
		views: ['now', 'shared', 'members', 'invitation', 'not found']
	},
	{
		route: '/groups/[id]/admin',
		files: [
			'routes/groups/[id]/admin/+page.svelte',
			'lib/groups/GroupSubpage.svelte',
			'lib/groups/GroupAdmin.svelte'
		],
		owner: 'none',
		views: ['admin tools']
	},
	{
		route: '/groups/[id]/admin/[tool]',
		files: [
			'routes/groups/[id]/admin/[tool]/+page.svelte',
			'lib/groups/GroupSubpage.svelte',
			'lib/announcements/AnnouncementsManager.svelte',
			'lib/announcements/AnnouncementEditor.svelte',
			'lib/safety/ReportsQueue.svelte',
			'lib/corrections/CorrectionQueue.svelte'
		],
		owner: 'none',
		views: ['announcements', 'permissions', 'defaults', 'dictionaries', 'reports', 'corrections']
	},
	{
		route: '/groups/[id]/manage',
		files: [
			'routes/groups/[id]/manage/+page.svelte',
			'lib/groups/GroupSubpage.svelte',
			'lib/groups/GroupManage.svelte'
		],
		owner: 'none',
		views: ['manage']
	},
	{
		route: '/groups/[id]/invites',
		files: [
			'routes/groups/[id]/invites/+page.svelte',
			'lib/groups/GroupSubpage.svelte',
			'lib/groups/GroupInvites.svelte'
		],
		owner: 'none',
		views: ['invite links']
	},
	{
		route: '/groups/[id]/activity',
		files: [
			'routes/groups/[id]/activity/+page.svelte',
			'lib/groups/GroupSubpage.svelte',
			'lib/groups/GroupActivity.svelte'
		],
		owner: 'none',
		views: ['member activity']
	},
	{
		route: '/groups/[id]/feed',
		files: [
			'routes/groups/[id]/feed/+page.svelte',
			'lib/groups/GroupSubpage.svelte',
			'lib/activityfeed/GroupFeed.svelte',
			'lib/activityfeed/FeedRow.svelte'
		],
		owner: 'none',
		views: ['feed', 'your sharing', 'switched off']
	},
	{
		route: '/groups/[id]/class',
		files: [
			'routes/groups/[id]/class/+page.svelte',
			'lib/classes/ClassProgress.svelte',
			'lib/classes/AssignForm.svelte'
		],
		owner: 'none',
		views: ['progress', 'assign sheet']
	},
	{
		route: '/community/sharing',
		files: [
			'routes/community/sharing/+page.svelte',
			'lib/friends/FriendSharing.svelte',
			'lib/friends/SharedGoalSheet.svelte'
		],
		owner: 'none',
		views: ['sharing', 'shared goal sheet', 'switched off']
	},
	{
		route: '/notebook/[...rest]',
		files: ['routes/notebook/[...rest]/+page.svelte', 'lib/notebook/NotebookPage.svelte'],
		owner: 'none',
		views: ['notebook', 'empty notebook', 'practise round']
	},
	{ route: '/lookups', files: ['routes/lookups/+page.svelte'], owner: '#106', views: ['history', 'add to deck'] },
	{
		route: '/sayings',
		files: ['routes/sayings/+page.svelte', 'lib/sayings/SayingsPage.svelte', 'lib/sayings/SayingCard.svelte'],
		owner: 'none',
		views: ['sayings', 'no sayings', 'no match']
	},
	{
		route: '/sources',
		files: ['routes/sources/+page.svelte', 'lib/sources/sections.ts'],
		owner: '#106',
		views: ['sources']
	},
	{
		route: '/account/terms',
		files: ['routes/account/terms/+page.svelte', 'lib/branding/TermsAcceptScreen.svelte'],
		owner: 'none',
		views: ['terms acceptance']
	},
	{
		route: '/legal/[kind]',
		files: ['routes/legal/[kind]/+page.svelte', 'lib/branding/LegalPageView.svelte'],
		owner: 'none',
		views: ['legal page']
	}
];
