<script lang="ts">
	// The bell of the top bar (v0.11.0 design §8, TopBar board; #356): opens what is new for the person, with an
	// accent dot while something is unread — said in its name too ("Notifications, 2 new"). Until the inbox and its
	// item contract exist (#365), what is new is the announcements still in the banner (active, not dismissed), and
	// the bell opens the announcements page.
	import { t } from '#lib/i18n/index.ts';
	import IconButton from '#lib/ui/IconButton.svelte';
	import { useSession } from '#lib/context/context.ts';

	let { placement = 'below' }: { placement?: 'below' | 'below-end' } = $props();

	const session = useSession();
	const unread = $derived(session.announcements.banner.length);
	const label = $derived(unread > 0 ? t('nav.bell.new', { count: unread }) : t('nav.bell'));
</script>

<IconButton href="/announcements" icon="bell" {label} dot={unread > 0} {placement} />
