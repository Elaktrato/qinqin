<script lang="ts">
	// Settings → About: the Android app's own updates (#731). Only in the app with an updater (a release signed with
	// the project's key; not in a browser, an older app or a store build): where it stands (up to date, a new version,
	// the download, what failed), Update, the release notes, and the switch "Check for app updates". The notice
	// (lib/banners) says the same once; Later hides the notice, not this line.
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Row, Section, SwitchRow } from '#lib/ui/index.ts';
	import { appUpdateAbout, type AppUpdateRun } from './appUpdateView';

	const app = useApp();
	const view = $derived(appUpdateAbout(app.appUpdate.status));

	function run(what: AppUpdateRun): void {
		void (what === 'allow' ? app.appUpdate.allowInstalls() : app.appUpdate.update());
	}
</script>

{#if view}
	{@const action = view.action}
	<Section title={t('pwa.appUpdate.title')}>
		<Row label={view.label} sub={view.sub} />
		{#if action}
			<Row label={action.label} onclick={() => run(action.run)} />
		{/if}
		{#if view.page}
			<Row label={t('pwa.appUpdate.notes')} href={view.page} />
		{/if}
		<SwitchRow
			label={t('pwa.appUpdate.switch')}
			sub={t('pwa.appUpdate.switchSub')}
			checked={view.enabled}
			onchange={(on) => void app.appUpdate.setEnabled(on)}
		/>
	</Section>
{/if}
