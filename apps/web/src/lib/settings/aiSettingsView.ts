// What the Settings → AI tab says, derived from the server's status and the
// provider registry.
import type { AiStatus, ModelInfo, ProviderInfo, ProvidersResponse, Structured } from '#lib/api/ai.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';
import { formatNumber } from '#lib/i18n/format.ts';
import {
	BUDGET_KEYS,
	budgetNotice,
	meterLevel,
	meterShare,
	meterText,
	resetsText,
	type BudgetKey,
	type BudgetNotice,
	type MeterLevel
} from '#lib/admin/aiBudgetView.ts';

export interface ProviderRow {
	id: string;
	name: string;
	hint: string;
	model: string;
	modelLabel: string;
	active: boolean;
	vision: boolean;
	structuredLabel: string;
	custom: boolean;
	/** "Added by your admin · host" for a custom endpoint. */
	adminLine: string | null;
	state: 'ok' | 'undecryptable' | 'disabled';
	/** Words for a state that is not ok. */
	stateText: string | null;
}

/** One budget meter of the server's key. */
export interface ServerMeter {
	key: BudgetKey;
	text: string;
	level: MeterLevel;
	/** 0..1, 0 without a limit. */
	share: number;
}

/** The AI the administrator provides (#342), when AI calls use it. */
export interface ServerPanel {
	name: string;
	model: string;
	vision: boolean;
	/** The meters that have a limit, or every meter when none has (the use so far). */
	meters: ServerMeter[];
	resets: string;
	notice: BudgetNotice | null;
	privacy: string;
}

export interface AiSettingsView {
	banner: string | null;
	canAddKey: boolean;
	server: ServerPanel | null;
	rows: ProviderRow[];
	addable: { builtin: ProviderInfo[]; custom: ProviderInfo[] };
	usageLine: string;
	testProvider: boolean;
	canManageCustom: boolean;
}

const BANNERS: Record<string, MessageKey> = {
	no_secret: 'settings.ai.banner.noSecret',
	invalid_secret: 'settings.ai.banner.invalidSecret',
	key_undecryptable: 'settings.ai.banner.keyUndecryptable',
	no_provider: 'settings.ai.banner.noProvider',
	no_selection: 'settings.ai.banner.noSelection',
	provider_disabled: 'settings.ai.banner.providerDisabled',
	// #342: the server's AI budget is used up (the person's or everyone's).
	budget_exhausted: 'settings.ai.banner.budgetExhausted',
	// #319: the caller's groups do not allow AI with their own key.
	permission_denied: 'groups.permissions.off.aiOwnKey'
};

const NO_KEY_STORE = new Set(['no_secret', 'invalid_secret', 'no_provider', 'permission_denied']);

const STRUCTURED_LABELS: Record<Structured, MessageKey> = {
	json_schema: 'settings.ai.structured.jsonSchema',
	json_object: 'settings.ai.structured.jsonObject',
	prompt: 'settings.ai.structured.prompt'
};

// Names for the built-in ids, used when a provider the server turned off no
// longer appears in the registry listing.
const BUILTIN_NAMES: Record<string, string> = {
	anthropic: 'Anthropic',
	openai: 'OpenAI',
	gemini: 'Google Gemini',
	deepseek: 'DeepSeek',
	mistral: 'Mistral',
	xai: 'xAI',
	groq: 'Groq',
	openrouter: 'OpenRouter'
};

/** The sentence shown wherever a key for the provider is typed. */
export function privacyNote(name: string): string {
	return t('settings.ai.privacy', { name });
}

/** Suggested model ids of a provider (any other id may be typed). */
export function modelSuggestions(provider: ProviderInfo | undefined): ModelInfo[] {
	return provider ? provider.models : [];
}

/** The banner for a status, for pages that have no provider registry. */
export function aiBanner(status: AiStatus): string | null {
	return Object.hasOwn(BANNERS, status.reason) ? t(BANNERS[status.reason]) : null;
}

/** The server panel of a status whose AI calls use the administrator's key; null otherwise. */
export function serverPanel(status: AiStatus): ServerPanel | null {
	const server = status.server;
	if (status.source !== 'server' || !server) return null;
	const budget = status.budget ?? null;
	const all: ServerMeter[] = budget
		? BUDGET_KEYS.map((key) => ({
				key,
				text: meterText(key, budget[key]),
				level: meterLevel(budget[key]),
				share: meterShare(budget[key])
			}))
		: [];
	const limited = all.filter((m) => m.level !== 'none');
	return {
		name: server.name,
		model: server.model,
		vision: server.vision,
		meters: limited.length > 0 ? limited : all,
		resets: budget ? resetsText(budget) : '',
		notice: budget ? budgetNotice(budget) : null,
		privacy: t('settings.ai.server.privacy', { name: server.name })
	};
}

/**
 * The Settings → AI tab. `ownKeyAllowed` is the caller's aiOwnKey permission (#319): without it no key of their own
 * can be added, also while the server's key serves them (#342).
 */
export function aiSettingsView(status: AiStatus, providers: ProvidersResponse, ownKeyAllowed = true): AiSettingsView {
	const byId = new Map(providers.providers.map((p) => [p.id, p]));
	const disabled = new Set(status.disabledProviders ?? []);
	// With the server's key, active names the server's provider, not a key of the person's.
	const activeId = status.source === 'server' ? null : (status.active?.provider ?? null);
	const server = serverPanel(status);

	const rows: ProviderRow[] = status.keys.map((k) => {
		const p = byId.get(k.provider);
		const off = disabled.has(k.provider) || p === undefined;
		const model = p?.models.find((m) => m.id === k.model);
		let state: ProviderRow['state'] = 'ok';
		let stateText: string | null = null;
		if (off) {
			state = 'disabled';
			stateText = t('settings.ai.state.disabled');
		} else if (k.state === 'undecryptable') {
			state = 'undecryptable';
			stateText = t('settings.ai.state.undecryptable');
		}
		return {
			id: k.provider,
			name: p?.name ?? BUILTIN_NAMES[k.provider] ?? k.provider,
			hint: k.hint,
			model: k.model,
			modelLabel: model?.label ?? k.model,
			active: k.provider === activeId && !off,
			vision: p ? (model?.vision ?? p.vision) : false,
			structuredLabel: p ? t(STRUCTURED_LABELS[p.structured]) : '',
			custom: p?.custom ?? k.provider.startsWith('custom-'),
			adminLine: p?.custom && p.host ? t('settings.ai.adminLine', { host: p.host }) : null,
			state,
			stateText
		};
	});
	// Active first; the stored order (oldest first) otherwise.
	rows.sort((a, b) => Number(b.active) - Number(a.active));

	const configured = new Set(status.keys.map((k) => k.provider));
	const free = providers.providers.filter((p) => !configured.has(p.id));
	const { callsLastHour, limitPerHour, inputTokens, outputTokens } = status.usage;
	return {
		// The server panel words a used-up budget itself.
		banner: server ? null : aiBanner(status),
		canAddKey: ownKeyAllowed && !NO_KEY_STORE.has(status.reason),
		server,
		rows,
		addable: { builtin: free.filter((p) => !p.custom), custom: free.filter((p) => p.custom) },
		usageLine: t('settings.ai.usage', {
			calls: formatNumber(callsLastHour),
			limit: formatNumber(limitPerHour),
			tokensIn: formatNumber(inputTokens),
			tokensOut: formatNumber(outputTokens)
		}),
		testProvider: status.fake,
		canManageCustom: providers.canManageCustom
	};
}
