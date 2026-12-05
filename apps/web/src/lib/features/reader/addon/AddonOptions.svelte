<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import type { MessageKey } from '#lib/i18n/index.ts';
	import type { Workspace } from '#lib/api/types.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { Button, Field, Panel, Section, Select } from '#lib/ui/index.ts';
	import type { AddonBrowser } from './browserApi';
	import { checkServer, pickWorkspace, type CheckProblem } from './options';
	import { ownOrigin } from './origin';
	import { normalizeServer, readSettings, serverProblem, TRIGGER_KEYS, type TriggerKey } from './settings';

	// The add-on's options page (#58): the server, the personal access token (never the password), the lookup
	// workspace and the trigger key. "Check" lists the token's workspaces; "Save" stores the settings in the
	// extension's storage, where the content script and the frame read them.
	let { browser, fetchFn }: { browser: AddonBrowser; fetchFn: typeof fetch } = $props();

	let server = $state('');
	let token = $state('');
	let workspaceId = $state('');
	let trigger = $state<TriggerKey>('shift');
	let workspaces = $state<Workspace[]>([]);
	let checking = $state(false);
	let problem = $state<CheckProblem | null>(null);
	let saved = $state(false);
	let loaded = $state(false);

	const origin = $derived(ownOrigin(browser.url('')) ?? '');
	const PROBLEMS: Record<CheckProblem, MessageKey> = {
		server: 'reader.addon.options.problem.server',
		insecure: 'reader.addon.options.problem.insecure',
		unreachable: 'reader.addon.options.problem.unreachable',
		token: 'reader.addon.options.problem.token',
		tokenWorkspace: 'reader.addon.options.problem.tokenWorkspace',
		other: 'reader.addon.options.problem.other'
	};
	const TRIGGERS: Record<TriggerKey, MessageKey> = {
		shift: 'reader.addon.options.trigger.shift',
		alt: 'reader.addon.options.trigger.alt',
		ctrl: 'reader.addon.options.trigger.ctrl',
		none: 'reader.addon.options.trigger.none'
	};
	const triggerOptions = $derived(TRIGGER_KEYS.map((k) => ({ value: k, label: t(TRIGGERS[k]) })));
	const workspaceOptions = $derived(
		workspaces.map((w) => ({
			value: String(w.id),
			label: w.name ? `${w.name} (${languageLabel(w.language)})` : languageLabel(w.language)
		}))
	);

	$effect(() => {
		void browser.loadSettings().then(async (raw) => {
			const s = readSettings(raw);
			server = s.server;
			token = s.token;
			trigger = s.trigger;
			workspaceId = s.workspaceId === null ? '' : String(s.workspaceId);
			loaded = true;
			if (s.server !== '' && s.token !== '') await check();
		});
	});

	async function check(): Promise<void> {
		checking = true;
		problem = null;
		saved = false;
		const out = await checkServer(fetchFn, server, token);
		checking = false;
		if (!out.ok) {
			problem = out.problem;
			workspaces = [];
			return;
		}
		workspaces = out.workspaces;
		const picked = pickWorkspace(out.workspaces, workspaceId === '' ? null : Number(workspaceId));
		workspaceId = picked === null ? '' : String(picked);
	}

	async function save(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const origin = normalizeServer(server);
		if (origin === null) {
			problem = serverProblem(server) ?? 'server';
			return;
		}
		server = origin;
		await browser.saveSettings({ server: origin, token: token.trim(), workspaceId: workspaceId === '' ? null : Number(workspaceId), trigger });
		saved = true;
	}

	async function signOut(): Promise<void> {
		token = '';
		workspaces = [];
		workspaceId = '';
		await browser.saveSettings({ server, token: '', workspaceId: null, trigger });
		saved = false;
	}
</script>

<div class="options">
	<h1>{t('reader.addon.options.title')}</h1>
	<p class="intro">{t('reader.addon.options.intro')}</p>
	<form onsubmit={save}>
		<Section title={t('reader.addon.options.server.title')}>
			<Field label={t('reader.addon.options.server.label')} bind:value={server} disabled={!loaded} autocomplete="url" inputmode="url" spellcheck={false} />
			<Field
				label={t('reader.addon.options.token.label')}
				hint={t('reader.addon.options.token.hint')}
				type="password"
				bind:value={token}
				disabled={!loaded}
				autocomplete="off"
				spellcheck={false}
			/>
			<div class="actions">
				<Button onclick={check} busy={checking} disabled={!loaded}>{t('reader.addon.options.check')}</Button>
				{#if token !== ''}<Button variant="plain" onclick={signOut}>{t('reader.addon.options.signOut')}</Button>{/if}
			</div>
			{#if problem}<p class="problem" role="alert">{t(PROBLEMS[problem])}</p>{/if}
			{#if workspaces.length > 0}<p class="ok" role="status">{t('reader.addon.options.connected')}</p>{/if}
		</Section>
		<Section title={t('reader.addon.options.lookup.title')}>
			{#if workspaces.length > 0}
				<Select label={t('reader.addon.options.workspace.label')} hint={t('reader.addon.options.workspace.hint')} bind:value={workspaceId} options={workspaceOptions} />
			{:else}
				<p class="hint">{t('reader.addon.options.workspace.none')}</p>
			{/if}
			<Select label={t('reader.addon.options.trigger.label')} hint={t('reader.addon.options.trigger.hint')} bind:value={trigger} options={triggerOptions} />
		</Section>
		<div class="actions">
			<Button variant="primary" type="submit" disabled={!loaded || workspaceId === ''}>{t('reader.addon.options.save')}</Button>
			{#if saved}<span class="ok" role="status">{t('reader.addon.options.saved')}</span>{/if}
		</div>
	</form>
	{#if origin}
		<Section title={t('reader.addon.options.origin.title')}>
			<p class="hint">{t('reader.addon.options.origin.hint')}</p>
			<Panel raised><code class="origin">{origin}</code></Panel>
		</Section>
	{/if}
	<p class="hint">{t('reader.addon.options.privacy')}</p>
</div>

<style>
	.options {
		box-sizing: border-box;
		max-width: 36rem;
		margin: 0 auto;
		padding: var(--space-4) 16px var(--space-6);
		color: var(--text);
	}
	h1 {
		font-size: var(--font-size-xl);
		margin: 0 0 var(--space-2);
	}
	.intro,
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		margin: var(--space-3) 0;
	}
	.problem {
		color: var(--readable-bad);
	}
	.ok {
		color: var(--good);
	}
	.origin {
		overflow-wrap: anywhere;
		font-size: var(--font-size-s);
	}
</style>
