<script lang="ts">
	// The notices at the top of the page (#365 Banners board; #320 announcements, #340 maintenance, the app update,
	// the Android app's own update (#731), #316 the email address, #329 a moderator's warning, #236 a friend's nudge, #334 a challenge's notice, #59 journal
	// shares): ONE banner at a time under the top bar, the most important first (order.ts), with its place in words
	// ("1 of 4") and Next while there are more; dismissing one shows the next. Each still tells the server what it told
	// it before (seen, dismissed); the kinds the inbox has (announcements, nudges, challenges, journal shares) are also in
	// the bell. Maintenance and the two updates show signed out too. A polite status region is always mounted, so a
	// banner's arrival and its end are announced.
	//
	// API: <NoticeBanners session? />   (session: the signed-in session with full access, else null)
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { getAuthOptions, type AuthOptions } from '#lib/api/account.ts';
	import { loadChallenges, seeChallengeNotice, type Challenge } from '#lib/api/challenges.ts';
	import { myNudges, seeNudge, type Nudge } from '#lib/api/friends.ts';
	import { seeShareNotices, shareNotices, type ShareNotice } from '#lib/api/journalShare.ts';
	import { emailBannerText, emailSection } from '#lib/account/emailView.ts';
	import AnnouncementBody from '#lib/announcements/AnnouncementBody.svelte';
	import { pickText } from '#lib/announcements/rules.ts';
	import { noticeText } from '#lib/challenges/view.ts';
	import { useApp } from '#lib/context/context.ts';
	import type { Session } from '#lib/context/session.svelte.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { maintenanceEndText, maintenanceMessageText } from '#lib/maintenance/state.svelte.ts';
	import { appUpdateBanner } from '#lib/pwa/appUpdateView.ts';
	import { reasonLabel } from '#lib/safety/rules.ts';
	import { Banner } from '#lib/ui/index.ts';
	import { orderBanners, type BannerSource } from './order.ts';

	let { session = null }: { session?: Session | null } = $props();
	const app = useApp();
	const lang = getLanguage();

	interface Item {
		id: string;
		source: BannerSource;
		tone: 'info' | 'important';
		heading: string;
		text: string;
		lines?: string[];
		body?: { text: string; lang: string };
		action?: { label: string; href?: string; onclick?: () => void };
		dismiss?: { label: string; run: () => void };
		/** A quiet "Later" instead of the dismiss button (the Android app's update). */
		later?: { label: string; run: () => void };
	}

	let policy = $state<AuthOptions['emailPolicy'] | null>(null);
	let emailHidden = $state(false);
	let nudges = $state<Nudge[]>([]);
	let challenges = $state<Challenge[]>([]);
	let shares = $state<ShareNotice[]>([]);
	let index = $state(0);
	let error = $state('');

	onMount(() => {
		if (!session) return;
		getAuthOptions().then(
			(o) => (policy = o.emailPolicy),
			() => undefined
		);
		if (session.permissions.can('social')) {
			myNudges().then(
				(n) => (nudges = n),
				() => undefined
			);
			loadChallenges().then(
				(v) => (challenges = v.challenges.filter((c) => c.notice !== null)),
				() => undefined
			);
		}
		if (session.permissions.can('shareJournal'))
			shareNotices().then(
				(n) => (shares = n),
				() => undefined
			);
	});

	function keep<T>(list: T[], set: (v: T[]) => void, next: T[], undo: () => Promise<void>): void {
		set(next);
		undo().catch(() => set(list));
	}

	const onSharedJournal = $derived(page.url?.pathname?.startsWith('/shared-journal') ?? false);

	const items = $derived.by(() => {
		const out: Item[] = [];
		const m = app.maintenance;
		if (m.active) {
			const end = maintenanceEndText(m.until);
			out.push({
				id: 'maintenance',
				source: 'maintenance',
				tone: 'important',
				heading: t('app.maintenance.title'),
				text: maintenanceMessageText(m.message),
				lines: [end === null ? t('app.maintenance.reading') : t('app.maintenance.readingUntil', { time: end })]
			});
		}
		if (app.worker.updateAvailable)
			out.push({
				id: 'update',
				source: 'update',
				tone: 'info',
				heading: t('banners.update.heading'),
				text: t('pwa.update.available'),
				action: { label: t('pwa.update.reload'), onclick: () => app.worker.apply() }
			});
		const appUpdate = appUpdateBanner(app.appUpdate.status);
		if (appUpdate) {
			const a = appUpdate.action;
			out.push({
				id: 'appUpdate',
				source: 'appUpdate',
				tone: 'info',
				heading: appUpdate.heading,
				text: '',
				lines: appUpdate.lines,
				action:
					a === null
						? undefined
						: 'href' in a
							? { label: a.label, href: a.href }
							: {
									label: a.label,
									onclick: () =>
										void (a.run === 'allow'
											? app.appUpdate.allowInstalls()
											: app.appUpdate.update())
								},
				later:
					appUpdate.later === null
						? undefined
						: { label: appUpdate.later, run: () => void app.appUpdate.later() }
			});
		}
		if (!session) return out;
		for (const w of session.warnings.list)
			out.push({
				id: `warning:${w.id}`,
				source: 'warning',
				tone: 'important',
				heading: t('safety.warning.title'),
				text: t('safety.warning.reason', { reason: reasonLabel(w.reason) }),
				lines: [
					w.message,
					w.source === 'group' && w.group
						? t('safety.warning.fromGroup', { name: w.group.name })
						: w.source === 'group'
							? t('safety.warning.fromGroupGone')
							: t('safety.warning.fromServer')
				].filter(Boolean),
				dismiss: {
					label: t('safety.warning.close'),
					run: () => void session.warnings.seen(w.id).catch(() => (error = t('safety.warning.seenError')))
				}
			});
		for (const a of session.announcements.banner) {
			const text = pickText(a, lang);
			out.push({
				id: `announcement:${a.id}`,
				source: a.severity === 'important' ? 'importantAnnouncement' : 'announcement',
				tone: a.severity === 'important' ? 'important' : 'info',
				heading: text.title,
				text: '',
				body: { text: text.body, lang: text.lang },
				lines: a.group ? [t('announcements.from.group', { name: a.group.name })] : [],
				dismiss: {
					label: t('announcements.banner.dismiss', { title: text.title }),
					run: () =>
						void session.announcements.dismiss(a.id).catch(() => (error = t('announcements.error.dismiss')))
				}
			});
		}
		if (!emailHidden && emailSection(policy, app.auth.user?.email ?? null).banner)
			out.push({
				id: 'email',
				source: 'email',
				tone: 'info',
				heading: t('banners.email.heading'),
				text: emailBannerText(),
				action: { label: t('banners.email.add'), href: '/settings?tab=account' },
				dismiss: { label: t('banners.dismiss'), run: () => (emailHidden = true) }
			});
		for (const n of nudges)
			out.push({
				id: `nudge:${n.id}`,
				source: 'nudge',
				tone: 'info',
				heading: t('friends.nudges.heading'),
				text: t(n.kind === 'studyTogether' ? 'friends.nudges.studyTogether' : 'friends.nudges.keepGoing', {
					name: n.username
				}),
				action: { label: t('banners.nudge.study'), href: '/study' },
				dismiss: {
					label: t('friends.nudges.close'),
					run: () =>
						keep(
							nudges,
							(v) => (nudges = v),
							nudges.filter((x) => x.id !== n.id),
							() => seeNudge(n.id)
						)
				}
			});
		for (const c of challenges)
			out.push({
				id: `challenge:${c.id}`,
				source: 'challenge',
				tone: 'info',
				heading: t('challenges.notice.heading'),
				text: noticeText(c),
				action: { label: t('challenges.notice.open'), href: `/challenges/${c.id}` },
				dismiss: {
					label: t('challenges.notice.dismiss'),
					run: () =>
						keep(
							challenges,
							(v) => (challenges = v),
							challenges.filter((x) => x.id !== c.id),
							() => (c.notice ? seeChallengeNotice(c.id, c.notice) : Promise.resolve())
						)
				}
			});
		if (shares.length > 0 && !onSharedJournal)
			out.push({
				id: 'shares',
				source: 'share',
				tone: 'info',
				heading: t('journalShare.notices.heading'),
				text: t('journalShare.notices.count', { count: shares.length }),
				action: { label: t('journalShare.notices.open'), href: '/shared-journal' },
				dismiss: {
					label: t('journalShare.notices.close'),
					run: () =>
						keep(
							shares,
							(v) => (shares = v),
							[],
							() => seeShareNotices(shares.map((s) => s.id))
						)
				}
			});
		return orderBanners(out);
	});

	const shown = $derived(items.length === 0 ? null : items[index % items.length]);
	const queue = $derived(
		items.length > 1
			? {
					text: t('banners.place', { n: (index % items.length) + 1, total: items.length }),
					nextLabel: t('banners.next'),
					onnext: () => (index = (index + 1) % items.length)
				}
			: null
	);
</script>

<div class="notice-banners" role="status">
	{#if shown}
		{@const b = shown}
		<Banner
			tone={b.tone}
			heading={b.heading}
			label={b.heading}
			dismissLabel={b.dismiss?.label}
			ondismiss={b.dismiss ? () => b.dismiss!.run() : undefined}
			actionLabel={b.action?.label}
			actionHref={b.action?.href}
			onaction={b.action?.onclick}
			laterLabel={b.later?.label}
			onlater={b.later ? () => b.later!.run() : undefined}
			{queue}
		>
			{#if b.text}<p class="line">{b.text}</p>{/if}
			{#if b.body}<span lang={b.body.lang}><AnnouncementBody text={b.body.text} /></span>{/if}
			{#each b.lines ?? [] as line, i (i)}<p class="line">{line}</p>{/each}
		</Banner>
	{/if}
	{#if error}<p class="error">{error}</p>{/if}
</div>

<style>
	.notice-banners:empty {
		display: none;
	}
	.notice-banners {
		display: grid;
		gap: var(--space-2);
	}
	.line {
		margin: 0;
		white-space: pre-line;
		overflow-wrap: anywhere;
	}
	.error {
		margin: 0;
		padding: var(--space-2) var(--space-3);
		color: var(--readable-bad);
	}
</style>
