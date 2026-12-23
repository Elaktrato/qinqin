// A WebExtension API in memory (#416), for the tests of browser.ts and background.ts: storage areas that fire
// `storage.onChanged` like the browser does, message listeners the test can call, and every outgoing call recorded.
import type { Sender } from '#lib/features/reader/addon/index.ts';
import type { Ext } from './browser';

type Listener<A extends unknown[], R = void> = (...args: A) => R;

function event<A extends unknown[], R = void>() {
	const listeners: Listener<A, R>[] = [];
	return {
		listeners,
		addListener: (fn: Listener<A, R>) => void listeners.push(fn),
		removeListener: (fn: unknown) => {
			const i = listeners.indexOf(fn as Listener<A, R>);
			if (i >= 0) listeners.splice(i, 1);
		}
	};
}

export type FakeExt = ReturnType<typeof fakeExt>;

export function fakeExt(id = 'keaehilnhkohflebpfgbkgehngcoecpg', manifest: object = { version: '0.14.0' }) {
	const changed = event<[Record<string, unknown>, string]>();
	const area = (name: string) => {
		const data: Record<string, unknown> = {};
		return {
			data,
			get: async (key: string | null) => (key === null ? { ...data } : key in data ? { [key]: data[key] } : {}),
			set: async (items: Record<string, unknown>) => {
				Object.assign(data, items);
				const changes = Object.fromEntries(Object.entries(items).map(([k, v]) => [k, { newValue: v }]));
				for (const fn of [...changed.listeners]) fn(changes, name);
			},
			remove: async (keys: string | string[]) => {
				for (const k of Array.isArray(keys) ? keys : [keys]) delete data[k];
			}
		};
	};
	const onMessage = event<[unknown, Sender, (answer: unknown) => void], boolean | undefined>();
	const sent: unknown[] = [];
	const tabMessages: { tab: number; message: unknown }[] = [];
	const icons: unknown[] = [];
	const badges: string[] = [];
	const opened: string[] = [];
	let answer: (message: unknown) => Promise<unknown> = async () => undefined;
	const api = {
		storage: { local: area('local'), session: area('session'), onChanged: changed },
		runtime: {
			id,
			getURL: (path: string) => `chrome-extension://${id}/${path}`,
			getManifest: () => manifest,
			sendMessage: (message: unknown) => {
				sent.push(message);
				return answer(message);
			},
			openOptionsPage: async () => void opened.push('options'),
			onMessage,
			onStartup: event<[]>(),
			onInstalled: event<[]>()
		},
		tabs: {
			query: async () => [{ id: 1 }, {}, { id: 2 }],
			sendMessage: async (tab: number, message: unknown) => void tabMessages.push({ tab, message }),
			create: async (props: { url: string }) => void opened.push(props.url)
		},
		action: {
			setIcon: async (details: unknown) => void icons.push(details),
			setBadgeText: async (details: { text: string }) => void badges.push(details.text),
			setBadgeBackgroundColor: async () => undefined
		}
	} satisfies Ext;
	return {
		api,
		sent,
		tabMessages,
		icons,
		badges,
		opened,
		/** answerWith sets what the background answers a `runtime.sendMessage`. */
		answerWith(fn: (message: unknown) => Promise<unknown>) {
			answer = fn;
		},
		/** deliver hands a message to every onMessage listener as the browser does; the answers they returned. */
		deliver(message: unknown, sender: Sender, sendResponse: (answer: unknown) => void = () => {}) {
			return [...onMessage.listeners].map((fn) => fn(message, sender, sendResponse));
		}
	};
}

/** settle lets every pending promise callback run. */
export async function settle(): Promise<void> {
	for (let i = 0; i < 10; i++) await Promise.resolve();
	await new Promise((r) => setTimeout(r, 0));
}
