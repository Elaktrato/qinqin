<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import type { MessageKey } from '#lib/i18n/index.ts';
	import type { Workspace } from '#lib/api/types.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { Button, Field, InlineChoice, SectionHeading, SwitchRow } from '#lib/ui/index.ts';
	import AddonUpdateNotice from './AddonUpdateNotice.svelte';
	import type { AddonBrowser } from './browserApi';
	import { checkServer, pickWorkspace, type CheckProblem } from './options';
	import { ownOrigin } from './origin';
	import { normalizeServer, readSettings, serverProblem, TRIGGER_KEYS, type TriggerKey } from './settings';
	import type { UpdateModel } from './updateModel.svelte';

	// The add-on's options page (#58): the server, the personal access token (never the password), the lookup
	// workspace and the trigger key. "Check" lists the token's workspaces; "Save" stores the settings in the
	// extension's storage, where the content script and the frame read them.
	let { browser, fetchFn, update }: { browser: AddonBrowser; fetchFn: typeof fetch; update: UpdateModel } = $props();

	let server = $state('');
	let token = $state('');
	let workspaceId = $state('');
	let trigger = $state<TriggerKey>('shift');
	let workspaces = $state<Workspace[]>([]);
	let checking = $state(false);
	let problem = $state<CheckProblem | null>(null);
	let saved = $state(false);
	let loaded = $state(false);
	/** The token the add-on has stored: none yet is the first run (AddonSetup). */
	let storedToken = $state('');
	const setup = $derived(loaded && storedToken === '');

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

	// The update notice and its switch (#754), in a Chromium browser only.
	$effect(() => update.start());

	$effect(() => {
		void browser.loadSettings().then(async (raw) => {
			const s = readSettings(raw);
			server = s.server;
			token = s.token;
			storedToken = s.token;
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
		await browser.saveSettings({
			server: origin,
			token: token.trim(),
			workspaceId: workspaceId === '' ? null : Number(workspaceId),
			trigger
		});
		storedToken = token.trim();
		saved = true;
	}

	async function signOut(): Promise<void> {
		token = '';
		workspaces = [];
		workspaceId = '';
		await browser.saveSettings({ server, token: '', workspaceId: null, trigger });
		storedToken = '';
		saved = false;
	}
</script>

<!-- #362 part 2 (AddonSetup and AddonOptions boards): one page, two states. While no token is stored (the first
     run): "Connect to your server", the two fields, Check, then the workspace and Save, and what to do when it does
     not work. Once one is: the fields, the workspace and the hold key as underline choices, Save as the primary. -->
<div class="options">
	<h1>{t('reader.addon.options.title')}</h1>
	<AddonUpdateNotice model={update} />
	{#if setup}
		<h2 class="setup">{t('reader.addon.options.setup.title')}</h2>
		<p class="intro">{t('reader.addon.options.setup.text')}</p>
	{:else}
		<p class="intro">{t('reader.addon.options.intro')}</p>
	{/if}
	<form onsubmit={save}>
		<section aria-labelledby="server-heading">
			<SectionHeading id="server-heading" text={t('reader.addon.options.server.title')} />
			<div class="fields">
				<Field
					label={t('reader.addon.options.server.label')}
					bind:value={server}
					disabled={!loaded}
					autocomplete="url"
					inputmode="url"
					spellcheck={false}
				/>
				<Field
					label={t('reader.addon.options.token.label')}
					hint={t('reader.addon.options.token.hint')}
					type="password"
					bind:value={token}
					disabled={!loaded}
					autocomplete="off"
					spellcheck={false}
				/>
			</div>
			<div class="actions">
				<Button onclick={check} busy={checking} disabled={!loaded}>{t('reader.addon.options.check')}</Button>
				{#if token !== ''}<Button variant="plain" tone="danger" onclick={signOut}>
						{t('reader.addon.options.signOut')}
					</Button>{/if}
			</div>
			{#if problem}<p class="problem" role="alert">{t(PROBLEMS[problem])}</p>{/if}
			{#if workspaces.length > 0}<p class="ok" role="status">{t('reader.addon.options.connected')}</p>{/if}
		</section>
		<section aria-labelledby="lookup-heading">
			<SectionHeading id="lookup-heading" text={t('reader.addon.options.lookup.title')} />
			{#if workspaces.length > 0}
				<InlineChoice
					label={t('reader.addon.options.workspace.label')}
					bind:value={workspaceId}
					options={workspaceOptions}
				/>
				<p class="hint">{t('reader.addon.options.workspace.hint')}</p>
			{:else}
				<p class="hint">{t('reader.addon.options.workspace.none')}</p>
			{/if}
			<InlineChoice
				label={t('reader.addon.options.trigger.label')}
				bind:value={trigger}
				options={triggerOptions}
			/>
			<p class="hint">{t('reader.addon.options.trigger.hint')}</p>
		</section>
		<Button variant="primary" wide type="submit" disabled={!loaded || workspaceId === ''}>
			{t('reader.addon.options.save')}
		</Button>
		<p class="ok saved" role="status">{saved ? t('reader.addon.options.saved') : ''}</p>
	</form>
	{#if setup}
		<section aria-labelledby="trouble-heading">
			<SectionHeading id="trouble-heading" text={t('reader.addon.options.trouble.title')} />
			<ul class="trouble">
				<li>{t('reader.addon.options.trouble.insecure')}</li>
				<li>{t('reader.addon.options.trouble.token')}</li>
				<li>{t('reader.addon.options.trouble.workspace')}</li>
				<li>{t('reader.addon.options.trouble.unreachable')}</li>
			</ul>
		</section>
	{/if}
	{#if update.shown}
		<section aria-labelledby="update-heading">
			<SectionHeading id="update-heading" text={t('reader.addon.update.title')} />
			<SwitchRow
				label={t('reader.addon.update.switch')}
				checked={update.checking}
				onchange={(on) => void update.setChecking(on)}
			/>
			<p class="hint">{t('reader.addon.update.privacy')}</p>
		</section>
	{/if}
	{#if origin}
		<section aria-labelledby="origin-heading">
			<SectionHeading id="origin-heading" text={t('reader.addon.options.origin.title')} />
			<p class="hint">{t('reader.addon.options.origin.hint')}</p>
			<code class="origin">{origin}</code>
		</section>
	{/if}
	<p class="hint privacy">{t('reader.addon.options.privacy')}</p>
</div>

<style>
	.options {
		box-sizing: border-box;
		max-width: 36rem;
		margin: 0 auto;
		padding: var(--space-4) 16px var(--space-6);
		color: var(--text);
		/* Chromium gives an extension's options page a font of its own (Inter, Arial): the house font, as the panel. */
		font-family: var(--font-ui);
	}
	h1 {
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
		margin: 0 0 var(--space-2);
	}
	.setup {
		margin: var(--space-4) 0 var(--space-1);
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
	}
	section {
		margin-top: var(--space-5);
	}
	.fields {
		display: grid;
		gap: var(--space-3);
	}
	.intro,
	.hint {
		margin: var(--space-1) 0 var(--space-3);
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		margin: var(--space-3) 0;
	}
	form > :global(.button.primary) {
		margin-top: var(--space-5);
	}
	.problem {
		color: var(--readable-bad);
	}
	.ok {
		color: var(--good);
	}
	.saved:empty {
		display: none;
	}
	.trouble {
		margin: 0;
		padding-inline-start: var(--space-5);
		font-size: var(--font-size-s);
	}
	.trouble li + li {
		margin-top: var(--space-1);
	}
	.origin {
		display: block;
		overflow-wrap: anywhere;
		font-size: var(--font-size-s);
	}
	.privacy {
		margin-top: var(--space-5);
	}
</style>
