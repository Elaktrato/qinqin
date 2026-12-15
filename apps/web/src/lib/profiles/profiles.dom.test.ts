// The profile pages (#364, ProfileMe, Profile, ProfileEdit and ProfilePrivacy boards; docs/contracts/profiles/).
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/profiles/api.json';

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('#lib/api/friends.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/friends.ts')>();
	return {
		...real,
		nudgeFriend: vi.fn(),
		askFriend: vi.fn(),
		acceptRequest: vi.fn(),
		deleteRequest: vi.fn(),
		removeFriend: vi.fn()
	};
});
vi.mock('#lib/api/profiles.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/profiles.ts')>();
	return { ...real, saveProfile: vi.fn(), savePrivacy: vi.fn() };
});

import * as friends from '#lib/api/friends.ts';
import * as profiles from '#lib/api/profiles.ts';
import { goto } from '$app/navigation';
import PrivacyTable from './PrivacyTable.svelte';
import ProfileEditor from './ProfileEditor.svelte';
import ProfileView from './ProfileView.svelte';

let ctx: TestContext = testContext();
const mine = () => profiles.decodeMine(structuredClone(fx.mine.answer));
const mei = () => profiles.decodePerson(structuredClone(fx.person.answer));
const lena = () => profiles.decodePerson(structuredClone(fx.requester.answer));

beforeEach(() => {
	ctx = testContext();
	for (const f of ['nudgeFriend', 'askFriend', 'acceptRequest', 'deleteRequest', 'removeFriend'] as const)
		vi.mocked(friends[f]).mockResolvedValue();
	vi.mocked(profiles.saveProfile).mockImplementation(async () => mine());
	vi.mocked(profiles.savePrivacy).mockImplementation(async (p) => p);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('ProfileView', () => {
	it('your own page: every part, Edit profile, What others see and the Settings gear', () => {
		render(ProfileView, { props: { profile: mine().profile, back: '/' }, context: ctx.context });
		expect(screen.getByRole('heading', { level: 1, name: 'Elak' })).toBeTruthy();
		expect(screen.getByText('@elak · joined June 2026')).toBeTruthy();
		expect(screen.getByText('Chinese and Japanese')).toBeTruthy();
		expect(screen.getByText('Learning for trips to Taipei and Osaka.')).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Edit profile' }).getAttribute('href')).toBe('/profile/edit');
		expect(screen.getByRole('link', { name: 'What others see' }).getAttribute('href')).toBe('/profile/privacy');
		expect(screen.getByRole('link', { name: 'Settings' }).getAttribute('href')).toBe('/settings');
		expect(screen.getByText('23')).toBeTruthy();
		expect(screen.getByText('6 of 7')).toBeTruthy();
		expect(screen.getByRole('heading', { name: 'Your groups' })).toBeTruthy();
	});

	it('a friend’s page shows only what they share, and cheers once', async () => {
		render(ProfileView, { props: { profile: mei(), back: '/community' }, context: ctx.context });
		expect(screen.getByRole('heading', { level: 1, name: 'mei' })).toBeTruthy();
		expect(screen.getByText('41')).toBeTruthy();
		expect(screen.queryByText('days this week')).toBeNull();
		// The Shared part (#364 part 2): the decks mei lets this viewer see, each opening its page.
		expect(screen.getByRole('heading', { name: 'Shared' })).toBeTruthy();
		expect(screen.getByRole('link', { name: /Kitchen and cooking/ }).getAttribute('href')).toBe(
			'/flashcards/shared/40'
		);
		expect(screen.getByRole('heading', { name: 'Groups you share' })).toBeTruthy();
		expect(
			screen.getByText('mei chooses what shows here. You never see their study history, journal or cards.')
		).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Cheer mei on' }));
		await waitFor(() => expect(friends.nudgeFriend).toHaveBeenCalledWith(7, 'keepGoing'));
		expect((await screen.findByRole('button', { name: 'Cheer mei on' })).hasAttribute('disabled')).toBe(true);
		expect(screen.getByRole('button', { name: 'More for mei' })).toBeTruthy();
	});

	it('someone who asked: accept in place, and the page reloads', async () => {
		const onchange = vi.fn();
		render(ProfileView, { props: { profile: lena(), back: '/community', onchange }, context: ctx.context });
		await fireEvent.click(screen.getByRole('button', { name: "Accept Lena's request" }));
		await waitFor(() => expect(friends.acceptRequest).toHaveBeenCalledWith(31));
		await waitFor(() => expect(onchange).toHaveBeenCalled());
	});

	it('a preview has no actions and no menu', () => {
		render(ProfileView, {
			props: { profile: mei(), back: '/profile/privacy', preview: true },
			context: ctx.context
		});
		expect(screen.queryByRole('button', { name: /Cheer/ })).toBeNull();
		expect(screen.queryByRole('button', { name: 'More for mei' })).toBeNull();
		expect(screen.getByText('A preview: nothing here can be changed.')).toBeTruthy();
	});
});

describe('ProfileEditor', () => {
	it('saves the name, about, colour and languages, then returns to the profile', async () => {
		render(ProfileEditor, { props: { mine: mine() }, context: ctx.context });
		const name = screen.getByLabelText('Name') as HTMLInputElement;
		expect(name.value).toBe('Elak');
		await fireEvent.input(name, { target: { value: '  Ela  ' } });
		await fireEvent.click(screen.getByRole('switch', { name: 'Japanese' }));
		await fireEvent.click(screen.getByRole('radio', { name: 'Jade' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await waitFor(() =>
			expect(profiles.saveProfile).toHaveBeenCalledWith({
				name: 'Ela',
				about: 'Learning for trips to Taipei and Osaka.',
				tint: 2,
				languages: ['zh']
			})
		);
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/profile'));
		expect(screen.getByRole('link', { name: /Who sees these/ }).getAttribute('href')).toBe('/profile/privacy');
	});

	it('an about text over 160 characters cannot be saved', async () => {
		render(ProfileEditor, { props: { mine: mine() }, context: ctx.context });
		await fireEvent.input(screen.getByLabelText('About you'), { target: { value: 'あ'.repeat(161) } });
		expect(screen.getByRole('button', { name: 'Save' }).hasAttribute('disabled')).toBe(true);
	});
});

describe('PrivacyTable', () => {
	it('each part opens the four audiences and saves at once', async () => {
		render(PrivacyTable, { props: { privacy: mine().privacy }, context: ctx.context });
		await fireEvent.click(screen.getByRole('button', { name: /Streak/ }));
		await fireEvent.click(await screen.findByRole('radio', { name: /Friends and groups/ }));
		await waitFor(() => expect(profiles.savePrivacy).toHaveBeenCalledWith({ ...mine().privacy, streak: 'groups' }));
		expect(await screen.findByText('Saved.')).toBeTruthy();
	});

	it('friend requests from group members switch off, and the previews are links', async () => {
		render(PrivacyTable, { props: { privacy: mine().privacy }, context: ctx.context });
		await fireEvent.click(screen.getByRole('switch', { name: /Friend requests from group members/ }));
		await waitFor(() =>
			expect(profiles.savePrivacy).toHaveBeenCalledWith({ ...mine().privacy, groupRequests: false })
		);
		expect(screen.getByRole('link', { name: 'A friend' }).getAttribute('href')).toBe('/profile/preview?as=friend');
	});

	it('a failed save puts the audience back', async () => {
		vi.mocked(profiles.savePrivacy).mockRejectedValueOnce(new Error('offline'));
		render(PrivacyTable, { props: { privacy: mine().privacy }, context: ctx.context });
		await fireEvent.click(screen.getByRole('button', { name: /Your course/ }));
		await fireEvent.click(await screen.findByRole('radio', { name: /Everyone/ }));
		expect(await screen.findByRole('alert')).toBeTruthy();
		await waitFor(() =>
			expect(screen.getByRole('button', { name: /Your course/ }).textContent).toContain('Only me')
		);
	});

	it('the Shared part stays away while its audience keeps it from the viewer', () => {
		render(ProfileView, {
			props: {
				profile: {
					...mei(),
					sharedItems: null,
					shared: { streak: null, goal: null, week: null, course: null }
				},
				back: '/community'
			},
			context: ctx.context
		});
		expect(screen.queryByRole('heading', { name: 'Shared' })).toBeNull();
	});
});
