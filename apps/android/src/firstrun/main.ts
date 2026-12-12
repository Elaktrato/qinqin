// The first-run screen (bundled in the APK, shown at https://localhost): ask for the server address, check it,
// save it natively and let the shell load the server's web app. It is also the error screen: when the saved
// server could not be reached the shell comes back here with ?error=<kind>&server=<address>.
// The decisions are in address.ts and verify.ts (tested); this file is the DOM and the plugin calls. The words are
// the web catalogue's (#405: messages.ts, inlined by build-first-run.mjs), the look the ServerEntry and ServerErrors
// boards (#368).
import { CapacitorHttp, registerPlugin } from '@capacitor/core';
import { App } from '@capacitor/app';
import { normalizeAddress, offlineNeedsHttps } from './address';
import { readMessages, translator } from './messages';
import { verifyServer, type HttpFn, type VerifyResult } from './verify';

interface ShellPlugin {
	getServer(): Promise<{ url: string | null; lastUrl: string | null }>;
	setServer(options: { url: string }): Promise<void>;
	clearServer(): Promise<void>;
	retry(): Promise<void>;
}
const Shell = registerPlugin<ShellPlugin>('QinqinShell');

const TIMEOUT_MS = 10_000;

// The native HTTP path: no CORS, and the error's `code` is the Java exception (verify.ts classifies it).
const http: HttpFn = async (url) => {
	const answer = await Promise.race([
		CapacitorHttp.get({
			url,
			connectTimeout: TIMEOUT_MS,
			readTimeout: TIMEOUT_MS,
			headers: { Accept: 'application/json' }
		}),
		new Promise<never>((_, reject) =>
			setTimeout(() => reject({ code: 'SocketTimeoutException', message: 'timeout' }), TIMEOUT_MS + 2000)
		)
	]);
	return { status: answer.status, url: answer.url, data: answer.data, headers: answer.headers };
};

const { lang, t } = translator(
	readMessages(document),
	typeof navigator === 'undefined' ? [] : (navigator.languages ?? [navigator.language])
);
document.documentElement.lang = lang;

const el = <T extends HTMLElement>(id: string): T => document.getElementById(id) as T;
const form = el<HTMLFormElement>('form');
const input = el<HTMLInputElement>('address');
const problem = el('problem');
const status = el('status');
const notes = el('notes');
const actions = el('actions');
const connect = el<HTMLButtonElement>('connect');
const what = el<HTMLDetailsElement>('what');

function note(kind: 'warn' | 'good' | 'bad', text: string): void {
	const p = document.createElement('p');
	p.className = `note ${kind}`;
	p.textContent = text;
	notes.append(p);
}

function button(label: string, onclick: () => void, primary = false): HTMLButtonElement {
	const b = document.createElement('button');
	b.type = 'button';
	b.textContent = label;
	if (primary) b.className = 'primary';
	b.addEventListener('click', onclick);
	return b;
}

function clear(): void {
	problem.hidden = true;
	problem.textContent = '';
	status.textContent = '';
	notes.replaceChildren();
	actions.replaceChildren();
	actions.classList.remove('pair');
	connect.hidden = false;
}

function showForm(visible: boolean): void {
	form.hidden = !visible;
	el('title').hidden = !visible;
	el('intro').hidden = !visible;
	el('head').hidden = !visible;
	connect.hidden = !visible;
	what.hidden = !visible;
}

function failureText(r: Extract<VerifyResult, { ok: false }>): string {
	switch (r.kind) {
		case 'redirect':
			return t('app.firstRun.failure.redirect', { target: r.target });
		case 'unreachable':
			return t('app.firstRun.failure.unreachable');
		case 'timeout':
			return t('app.firstRun.failure.timeout');
		case 'tls':
			return t('app.firstRun.failure.tls');
		case 'notQinqin':
			return t('app.firstRun.failure.notQinqin');
	}
}

const PROBLEM = {
	empty: 'app.firstRun.problem.empty',
	invalid: 'app.firstRun.problem.invalid',
	scheme: 'app.firstRun.problem.scheme',
	credentials: 'app.firstRun.problem.credentials',
	insecurePublic: 'app.firstRun.problem.insecurePublic'
} as const;

const SAVED = {
	unreachable: 'app.firstRun.saved.unreachable',
	timeout: 'app.firstRun.saved.timeout',
	tls: 'app.firstRun.saved.tls',
	notQinqin: 'app.firstRun.saved.notQinqin',
	webview: 'app.firstRun.saved.webview'
} as const;

async function submit(): Promise<void> {
	clear();
	const a = normalizeAddress(input.value);
	if (!a.ok) {
		problem.textContent = t(PROBLEM[a.reason]);
		problem.hidden = false;
		input.setAttribute('aria-invalid', 'true');
		input.focus();
		return;
	}
	input.removeAttribute('aria-invalid');
	input.value = a.url;
	if (a.cleartext) note('warn', t('app.firstRun.cleartext'));
	if (offlineNeedsHttps(a.url)) note('warn', t('app.firstRun.httpOffline'));
	if (a.droppedPath) note('warn', t('app.firstRun.droppedPath', { address: a.url }));
	connect.disabled = true;
	status.textContent = t('app.firstRun.checking');
	const r = await verifyServer(a.url, http);
	connect.disabled = false;
	status.textContent = '';
	if (!r.ok) {
		note('bad', failureText(r));
		if (r.kind === 'redirect') {
			const target = normalizeAddress(r.target);
			if (target.ok) {
				actions.append(
					button(t('app.firstRun.useAddress', { address: target.url }), () => {
						input.value = target.url;
						void submit();
					})
				);
			}
		}
		input.focus();
		return;
	}
	note(
		'good',
		a.cleartext
			? t('app.firstRun.found', { version: r.version })
			: `${t('app.firstRun.found', { version: r.version })} ${t('app.firstRun.secure')}`
	);
	if (r.compat.status === 'shellOutdated') {
		note('warn', t('app.firstRun.compat.shellOutdated'));
		if (r.compat.missing.length > 0)
			note('warn', t('app.firstRun.compat.missing', { features: r.compat.missing.join(', ') }));
	} else if (r.compat.status === 'serverOutdated') {
		note('warn', t('app.firstRun.compat.serverOutdated'));
	}
	const open = button(
		t('app.firstRun.open'),
		() => {
			// The shell refuses what it does not allow (a different, native check): say so instead of doing nothing.
			Shell.setServer({ url: a.url }).catch(() => {
				actions.replaceChildren();
				connect.hidden = false;
				problem.textContent = t('app.firstRun.problem.invalid');
				problem.hidden = false;
				input.setAttribute('aria-invalid', 'true');
				input.focus();
			});
		},
		true
	);
	// One primary per view: Open takes Continue's place until the address changes.
	connect.hidden = true;
	actions.append(open);
	open.focus();
}

function labels(): void {
	el('title').textContent = t('app.firstRun.title');
	el('intro').textContent = t('app.firstRun.intro');
	el('address-label').textContent = t('app.firstRun.address');
	input.placeholder = t('app.firstRun.placeholder');
	connect.textContent = t('app.firstRun.connect');
	el('what-summary').textContent = t('app.firstRun.whatServer');
	el('what-text').textContent = t('app.firstRun.whatServerText');
}

async function start(): Promise<void> {
	labels();
	const params = new URLSearchParams(location.search);
	const server = params.get('server');
	const error = params.get('error');
	if (server) input.value = server;
	else {
		try {
			const saved = await Shell.getServer();
			if (saved.lastUrl) input.value = saved.lastUrl;
			if (offlineNeedsHttps(saved.lastUrl)) note('warn', t('app.firstRun.httpOffline'));
		} catch {
			// No plugin (the page opened in a browser): the form still works for a look.
		}
	}
	form.addEventListener('submit', (e) => {
		e.preventDefault();
		void submit();
	});
	// A changed address needs a new check: Continue comes back in place of Open.
	input.addEventListener('input', () => {
		if (connect.hidden && !form.hidden) clear();
	});
	// Back from the first-run screen leaves the app (there is nothing behind it).
	void App.addListener('backButton', () => void App.minimizeApp());
	if (
		server &&
		(error === 'unreachable' ||
			error === 'timeout' ||
			error === 'tls' ||
			error === 'notQinqin' ||
			error === 'webview')
	) {
		showForm(false);
		const h = document.createElement('h1');
		h.className = 'error-title';
		h.textContent = t('app.firstRun.errorTitle');
		notes.append(h);
		note('bad', t(SAVED[error], { address: server }));
		if (offlineNeedsHttps(server)) note('warn', t('app.firstRun.httpOffline'));
		const retry = button(t('app.firstRun.retry'), () => void Shell.retry(), true);
		actions.classList.add('pair');
		actions.append(
			retry,
			button(t('app.firstRun.changeServer'), () => {
				clear();
				showForm(true);
				input.focus();
			})
		);
		retry.focus();
	}
}

void start();
